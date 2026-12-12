package printjob

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/prtmax/psdk-go/algorithms/thermalraster"
	cpclargs "github.com/prtmax/psdk-go/fruits/cpcl/args"
	"github.com/prtmax/psdk-go/fruits/esc"
	escargs "github.com/prtmax/psdk-go/fruits/esc/args"
	posargs "github.com/prtmax/psdk-go/fruits/pos/args"
	tsplargs "github.com/prtmax/psdk-go/fruits/tspl/args"
	"github.com/prtmax/psdk-go/internal/thermalzlib"
)

const maxRasterBytes = 32 << 20

// RasterLayout applies to CPCL and TSPL. X and Y are dot offsets; omitting them
// places the image at the origin. Receipt protocols instead use the full image.
type RasterLayout struct {
	Paper
	X, Y int
}

type RasterCompression uint8

const (
	RasterUncompressed RasterCompression = iota
	RasterCompressed
	RasterCompressedESCModelA
)

type RasterOptions struct {
	Threshold   uint8
	Layout      RasterLayout
	Compression RasterCompression
	// Processing selects vendor RGB-mean conversion and optional smoothing,
	// edge dithering and reverse printing. Nil preserves the basic raster path.
	Processing *thermalraster.Processing
}

// EncodeRaster thresholds an image over white paper and returns a complete
// uncompressed print job. An opaque pixel strictly darker than threshold is ink.
func EncodeRaster(protocol Protocol, img image.Image, threshold uint8, layout RasterLayout) ([]byte, error) {
	return EncodeRasterWithOptions(protocol, img, RasterOptions{Threshold: threshold, Layout: layout})
}

// EncodeRasterWithOptions encodes a complete thermal print job. Compression
// is explicit because some printers only accept the uncompressed dialect.
func EncodeRasterWithOptions(protocol Protocol, img image.Image, options RasterOptions) ([]byte, error) {
	layout := options.Layout
	if cmp := options.Compression; cmp > RasterCompressedESCModelA || cmp == RasterCompressedESCModelA && protocol != ESC {
		return nil, fmt.Errorf("unsupported raster compression %d for %s", cmp, protocol)
	}
	if img == nil {
		return nil, fmt.Errorf("print image is nil")
	}
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width < 1 || height < 1 || width > math.MaxUint16 || height > math.MaxUint16 {
		return nil, fmt.Errorf("invalid raster dimensions: %dx%d", width, height)
	}
	byteWidth := (width + 7) / 8
	if byteWidth*height > maxRasterBytes {
		return nil, fmt.Errorf("packed print raster exceeds %d bytes", maxRasterBytes)
	}
	switch protocol {
	case ESC, POS:
	case CPCL, TSPL:
		if err := layout.Paper.validate(protocol); err != nil {
			return nil, err
		}
		if layout.X < 0 || layout.Y < 0 || layout.X > layout.WidthDots-width || layout.Y > layout.HeightDots-height {
			return nil, fmt.Errorf("%dx%d raster at (%d,%d) exceeds paper bounds", width, height, layout.X, layout.Y)
		}
	default:
		return nil, fmt.Errorf("unsupported print protocol %q", protocol)
	}

	compressed := options.Compression != RasterUncompressed
	whiteBit := protocol == TSPL && !compressed
	var raster []byte
	if options.Processing == nil {
		raster = packRaster(img, options.Threshold, whiteBit)
	} else {
		var err error
		raster, err = thermalraster.AppendBitmap(nil, img, thermalraster.Options{Threshold: int(options.Threshold), Processing: *options.Processing, WhiteBit: whiteBit})
		if err != nil {
			return nil, err
		}
	}
	if compressed {
		raster = thermalzlib.Append(nil, raster)
	}
	job := make([]byte, 0, len(raster)+128)
	switch protocol {
	case ESC:
		return esc.AppendRasterCommandJob(job, escargs.EImage{Width: width, Height: height, ImageData: raster, Compress: compressed, ModelA: options.Compression == RasterCompressedESCModelA}), nil
	case POS:
		return posargs.NewPImageAdvanced().SetSize(width, height).SetImageData(raster).SetCompress(compressed).AppendTo(job), nil
	case CPCL:
		job = cpclargs.NewCPage().SetSize(layout.WidthDots, layout.HeightDots).Clause().AppendTo(job)
		job = append(job, '\r', '\n')
		job = cpclargs.NewCImage().SetPosition(layout.X, layout.Y).SetImage(raster, width, height).SetCompress(compressed).AppendTo(job)
		return append(job, "\r\nPRINT\r\n"...), nil
	default: // TSPL
		mmPerDot := 25.4 / float64(layout.DPI)
		job = tsplargs.NewTSize().SetSizeMM(float64(layout.WidthDots)*mmPerDot, float64(layout.HeightDots)*mmPerDot).Clause().AppendTo(job)
		job = append(job, "\r\nCLS\r\n"...)
		job = tsplargs.NewTImage().SetPosition(layout.X, layout.Y).SetSize(width, height).SetImageData(raster).SetCompress(compressed).AppendTo(job)
		return append(job, "PRINT 1,1\r\n"...), nil
	}
}

func packRaster(img image.Image, threshold uint8, whiteBit bool) []byte {
	b := img.Bounds()
	stride := (b.Dx() + 7) / 8
	raster := make([]byte, stride*b.Dy())
	if whiteBit {
		for i := range raster {
			raster[i] = 0xff
		}
	}
	switch img := img.(type) {
	case *image.Gray:
		for y := 0; y < b.Dy(); y++ {
			row := img.Pix[y*img.Stride : y*img.Stride+b.Dx()]
			dst := raster[y*stride : (y+1)*stride]
			for x, v := range row {
				if v < threshold {
					dst[x/8] ^= 0x80 >> uint(x%8)
				}
			}
		}
	case *image.NRGBA:
		packColorRaster(raster, b, stride, threshold, img.NRGBAAt)
	case *image.RGBA:
		packColorRaster(raster, b, stride, threshold, img.RGBAAt)
	case *image.NRGBA64:
		packColorRaster(raster, b, stride, threshold, img.NRGBA64At)
	case *image.RGBA64:
		packColorRaster(raster, b, stride, threshold, img.RGBA64At)
	default:
		packColorRaster(raster, b, stride, threshold, img.At)
	}
	return raster
}

func packColorRaster[C color.Color](raster []byte, b image.Rectangle, stride int, threshold uint8, at func(int, int) C) {
	const white = uint32(math.MaxUint16)
	limit := uint32(threshold) << 8
	for y := 0; y < b.Dy(); y++ {
		dst := raster[y*stride : (y+1)*stride]
		for x := 0; x < b.Dx(); x++ {
			r, g, blue, a := at(b.Min.X+x, b.Min.Y+y).RGBA()
			gray := (299*r+587*g+114*blue)/1000 + white - a
			if gray < limit {
				dst[x/8] ^= 0x80 >> uint(x%8)
			}
		}
	}
}
