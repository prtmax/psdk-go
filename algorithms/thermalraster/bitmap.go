// Package thermalraster prepares monochrome bitmap data for thermal printers.
package thermalraster

import (
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
)

type EdgeMode uint8

const (
	EdgeNone EdgeMode = iota
	EdgeFloyd
	EdgeAtkinson
	EdgeBurkes
	EdgeSierraLite
	EdgeStucki
)

type EdgeDepth uint8

const (
	EdgeShallow EdgeDepth = iota
	EdgeNormal
	EdgeDeep
)

type Processing struct {
	// SmoothWeight is the center weight in a 3x3 kernel. Nonpositive values
	// disable smoothing, as in the Dart and Rust SDKs.
	SmoothWeight int
	EdgeMode     EdgeMode
	EdgeDepth    EdgeDepth
	// Reverse inverts real pixels after processing; row padding stays white.
	Reverse bool
}

type Options struct {
	Threshold int // Values strictly below Threshold become ink, before reversal.
	Processing
	WhiteBit bool // Use the polarity of uncompressed TSPL BITMAP.
}

// AppendBitmap appends row-aligned, MSB-first raster data. It uses the vendor
// RGB mean and composites transparency over white. Image origins are ignored.
func AppendBitmap(dst []byte, src image.Image, opts Options) ([]byte, error) {
	if src == nil || opts.EdgeMode > EdgeStucki || opts.EdgeDepth > EdgeDeep {
		return dst, errors.New("invalid thermal bitmap options")
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || w > math.MaxUint16 || h > math.MaxUint16 {
		return dst, errors.New("invalid thermal bitmap size")
	}
	stride := (w + 7) / 8
	if h > (32<<20)/stride {
		return dst, errors.New("thermal bitmap exceeds 32 MiB of packed pixels")
	}
	if opts.EdgeMode != EdgeNone && h > (32<<20)/w {
		return dst, errors.New("thermal edge dithering exceeds 32 million pixels")
	}
	var sample func(int, int) sourcePixel
	switch img := src.(type) {
	case *image.NRGBA:
		sample = func(x, y int) sourcePixel {
			p := img.NRGBAAt(x, y)
			return sourcePixel{float64(uint16(p.R) + uint16(p.G) + uint16(p.B)), float64(p.A) / 255}
		}
	case *image.Gray:
		sample = func(x, y int) sourcePixel { return sourcePixel{3 * float64(img.GrayAt(x, y).Y), 1} }
	case *image.NRGBA64:
		sample = func(x, y int) sourcePixel { return sourceFromNRGBA64(img.NRGBA64At(x, y)) }
	default:
		sample = func(x, y int) sourcePixel {
			return sourceFromNRGBA64(color.NRGBA64Model.Convert(src.At(x, y)).(color.NRGBA64))
		}
	}
	size := stride * h
	dst = slices.Grow(dst, size)
	out := dst[len(dst) : len(dst)+size]
	fill := byte(0)
	if opts.WhiteBit {
		fill = 0xff
	}
	for i := range out {
		out[i] = fill
	}
	rows := newLuminanceRows(b, sample, opts.SmoothWeight)
	if opts.EdgeMode == EdgeNone {
		for y := 0; y < h; y++ {
			row := out[y*stride:][:stride]
			for x, luma := range rows.next() {
				writeInk(row, x, (luma < float64(opts.Threshold)) != opts.Reverse)
			}
		}
	} else {
		applyEdgeDither(out, rows, opts, stride)
	}
	return dst[:len(dst)+size], nil
}

func writeInk(row []byte, x int, dark bool) {
	if dark {
		row[x/8] ^= 1 << (7 - uint(x&7))
	}
}

type sourcePixel struct{ sumRGB, alpha float64 }

func sourceFromNRGBA64(p color.NRGBA64) sourcePixel {
	return sourcePixel{float64(uint32(p.R)+uint32(p.G)+uint32(p.B)) / 257, float64(p.A) / 65535}
}

type luminanceRows struct {
	bounds image.Rectangle
	sample func(int, int) sourcePixel
	weight float64
	y      int
	row    []float64
	src    [3][]sourcePixel
}

func newLuminanceRows(b image.Rectangle, sample func(int, int) sourcePixel, weight int) *luminanceRows {
	r := &luminanceRows{bounds: b, sample: sample, weight: float64(weight), row: make([]float64, b.Dx())}
	if weight > 0 {
		buf := make([]sourcePixel, 3*b.Dx())
		for i := range r.src {
			r.src[i] = buf[i*b.Dx():][:b.Dx()]
		}
	}
	return r
}

func (r *luminanceRows) next() []float64 {
	paper := func(mean, alpha float64) float64 { return mean/3*alpha + 255*(1-alpha) }
	if r.weight <= 0 {
		for x := range r.row {
			p := r.sample(r.bounds.Min.X+x, r.bounds.Min.Y+r.y)
			r.row[x] = paper(p.sumRGB, p.alpha)
		}
	} else {
		read := func(dst []sourcePixel, y int) {
			for x := range dst {
				dst[x] = r.sample(r.bounds.Min.X+x, r.bounds.Min.Y+y)
			}
		}
		if r.y == 0 {
			read(r.src[1], 0)
			copy(r.src[0], r.src[1])
		} else {
			r.src = [3][]sourcePixel{r.src[1], r.src[2], r.src[0]}
		}
		if r.y+1 == r.bounds.Dy() {
			copy(r.src[2], r.src[1])
		} else {
			read(r.src[2], r.y+1)
		}
		col := func(x int) float64 { return r.src[0][x].sumRGB + r.src[1][x].sumRGB + r.src[2][x].sumRGB }
		left := col(0)
		center := left
		divisor := r.weight + 8
		for x := range r.row {
			right := col(min(x+1, len(r.row)-1))
			p := r.src[1][x]
			r.row[x] = paper((left+center+right+(r.weight-1)*p.sumRGB)/divisor, p.alpha)
			left, center = center, right
		}
	}
	r.y++
	return r.row
}
