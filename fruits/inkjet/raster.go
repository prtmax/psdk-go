package inkjet

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

// CoveragePage contains already composited, color-separated ink coverage.
// Planes are row-major, one byte per pixel, and keyed by the XPL channel ID.
// Only the mode's exact channel set is accepted.
type CoveragePage struct {
	PaperCode, MediaCode      byte
	PageWidth, PageHeight     uint16
	CanvasWidth, CanvasHeight uint16
	Planes                    [4][]byte
}

// EncodePage packs and compresses coverage by band. The packed working
// buffer is reused across all stripes and density channels in a page.
func (p CoveragePage) EncodePage(ctx context.Context, mode ColorMode, threshold byte) (XPLPage, error) {
	width, height := int(p.CanvasWidth), int(p.CanvasHeight)
	if width < 1 || height < 1 || width > 65528 || width > math.MaxInt/height || p.PageWidth == 0 || p.PageHeight == 0 {
		return XPLPage{}, errors.New("invalid XPL coverage dimension")
	}
	channels, _, _ := mode.mode()
	if len(channels) == 0 {
		return XPLPage{}, errors.New("invalid XPL coverage color mode")
	}
	var active [4]bool
	for i := 0; i < len(channels); i++ {
		active[channels[i]] = true
	}
	for k, plane := range p.Planes {
		if active[k] && len(plane) != width*height || !active[k] && len(plane) != 0 {
			return XPLPage{}, fmt.Errorf("unexpected XPL coverage for channel %d", k)
		}
	}
	aligned := (width + 7) &^ 7
	out := XPLPage{
		PaperCode: p.PaperCode, MediaCode: p.MediaCode, Width: p.PageWidth, Height: p.PageHeight,
		AlignedWidth: uint16(aligned), CanvasHeight: p.CanvasHeight,
		Bands: make([]XPLBand, 0, ((height+XPLMaxBandRows-1)/XPLMaxBandRows)*len(channels)),
	}
	packed := make([]byte, 0, (aligned/8)*min(height, XPLMaxBandRows))
	for top := 0; top < height; top += XPLMaxBandRows {
		rows := min(height-top, XPLMaxBandRows)
		for i := 0; i < len(channels); i++ {
			if err := ctx.Err(); err != nil {
				return XPLPage{}, err
			}
			channel := channels[i]
			band, dots, err := colorcore.AppendPackedPlane(packed[:0], p.Planes[channel][top*width:(top+rows)*width], width, rows, threshold)
			if err != nil {
				return XPLPage{}, err
			}
			compressed, err := colorcore.AppendT82Band(nil, band, aligned, rows, colorcore.T82DefaultOptions)
			if err != nil {
				return XPLPage{}, err
			}
			out.Bands = append(out.Bands, XPLBand{TopRow: uint16(top), AlignedWidth: uint16(aligned), Rows: uint16(rows), Channel: channel, DotCount: uint32(dots), JBIG: compressed})
		}
	}
	return out, nil
}

type RasterOptions struct {
	// Physical paper size, in device dots, can differ from the canvas size.
	PageWidth, PageHeight uint16
	PaperCode, MediaCode  byte
	ColorMode             ColorMode
	Dither                colorcore.DitherOptions
	BitThreshold          byte
	// ICC applies after alpha compositing and before color separation. It is
	// not used in monochrome mode. Nil explicitly leaves color unchanged.
	ICC *colorcore.ICCTransform
}

// EncodeRasterPage converts straight RGBA to the printer's channel order and
// encodes T.82 stripes. The input may be a subimage. Slot layout, when needed,
// must be composed before this routine.
func EncodeRasterPage(ctx context.Context, rgba *image.NRGBA, opts RasterOptions) (XPLPage, error) {
	if rgba == nil || opts.PageWidth == 0 || opts.PageHeight == 0 || opts.Dither.RowOffset < 0 {
		return XPLPage{}, errors.New("invalid XPL raster page settings")
	}
	w, h := rgba.Rect.Dx(), rgba.Rect.Dy()
	channels, _, _ := opts.ColorMode.mode()
	if w < 1 || w > 65528 || h < 1 || h > math.MaxUint16 || len(channels) == 0 {
		return XPLPage{}, errors.New("invalid XPL raster geometry or color mode")
	}
	if rgba.Stride < w*4 || len(rgba.Pix) < w*4 || (h-1) > (len(rgba.Pix)-w*4)/rgba.Stride {
		return XPLPage{}, errors.New("invalid XPL raster stride")
	}
	return encodeRasterRows(ctx, w, h, opts, func(y int) []byte { return rgba.Pix[y*rgba.Stride:][:w*4] })
}

// EncodeRasterImage accepts any Go image. Non-NRGBA images are converted a
// row at a time so the encoder does not need an additional full-size canvas.
func EncodeRasterImage(ctx context.Context, src image.Image, opts RasterOptions) (XPLPage, error) {
	if src == nil || opts.PageWidth == 0 || opts.PageHeight == 0 {
		return XPLPage{}, errors.New("invalid XPL raster image settings")
	}
	if nrgba, ok := src.(*image.NRGBA); ok {
		return EncodeRasterPage(ctx, nrgba, opts)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || w > 65528 || h < 1 || h > math.MaxUint16 {
		return XPLPage{}, errors.New("invalid XPL raster geometry")
	}
	row := image.NewNRGBA(image.Rect(0, 0, w, 1))
	return encodeRasterRows(ctx, w, h, opts, func(y int) []byte {
		draw.Draw(row, row.Bounds(), src, image.Pt(b.Min.X, b.Min.Y+y), draw.Src)
		return row.Pix
	})
}

func encodeRasterRows(ctx context.Context, w, h int, opts RasterOptions, readRow func(y int) []byte) (XPLPage, error) {
	channels, _, _ := opts.ColorMode.mode()
	if opts.Dither.RowOffset < 0 || opts.Dither.RowOffset > math.MaxInt-h || len(channels) == 0 {
		return XPLPage{}, errors.New("invalid XPL raster row offset or color mode")
	}
	if opts.Dither.Algorithm >= colorcore.TextLineEnhance {
		return XPLPage{}, errors.New("XPL raster requires a strip-compatible dithering algorithm")
	}
	aligned := (w + 7) &^ 7
	out := XPLPage{PaperCode: opts.PaperCode, MediaCode: opts.MediaCode, Width: opts.PageWidth, Height: opts.PageHeight, AlignedWidth: uint16(aligned), CanvasHeight: uint16(h), Bands: make([]XPLBand, 0, ((h+XPLMaxBandRows-1)/XPLMaxBandRows)*len(channels))}
	mono := opts.ColorMode == Monochrome
	components := 3
	if mono {
		components = 1
	}
	lookahead := opts.Dither.Algorithm == colorcore.FloydSteinberg || opts.Dither.Algorithm == colorcore.VendorRGBLUT
	rowBytes := w * components
	strip := make([]byte, rowBytes*min(h, XPLMaxBandRows+1))
	packed := make([]byte, 0, aligned/8*min(h, XPLMaxBandRows))
	var carry []int32
	if mono && opts.Dither.Algorithm == colorcore.VendorMonoSerpentine {
		carry = make([]int32, w)
	}
	var backing [4][]byte
	if !mono {
		pixels := w * min(h, XPLMaxBandRows)
		all := make([]byte, pixels*len(channels))
		for i := 0; i < len(channels); i++ {
			backing[channels[i]] = all[i*pixels : (i+1)*pixels]
		}
	}
	for top := 0; top < h; top += XPLMaxBandRows {
		if err := ctx.Err(); err != nil {
			return XPLPage{}, err
		}
		rows := min(XPLMaxBandRows, h-top)
		withNext := lookahead && top+rows < h
		n := rows
		if withNext {
			n++
		}
		start := 0
		if lookahead && top != 0 {
			start = 1
		}
		for y := start; y < n; y++ {
			rgbaRow := readRow(top + y)
			dst := strip[y*rowBytes : (y+1)*rowBytes]
			for x := 0; x < w; x++ {
				i := 4 * x
				r, g, b := colorcore.CompositeWhite(rgbaRow[i], rgbaRow[i+1], rgbaRow[i+2], rgbaRow[i+3])
				if mono {
					dst[x] = colorcore.MonoDarkness(r, g, b)
				} else {
					if opts.ICC != nil {
						r, g, b = opts.ICC.RGB8(r, g, b)
					}
					dst[3*x], dst[3*x+1], dst[3*x+2] = r, g, b
				}
			}
		}
		local := opts.Dither
		local.RowOffset += top
		if err := colorcore.DitherStrip(strip[:n*rowBytes], w, rows, components, withNext, carry, local); err != nil {
			return XPLPage{}, err
		}
		var planes [4][]byte
		pixels := w * rows
		if mono {
			planes[0] = strip[:pixels]
		} else {
			for i := 0; i < len(channels); i++ {
				k := channels[i]
				planes[k] = backing[k][:pixels]
			}
			mode := colorcore.SeparateCMYK
			if opts.ColorMode == ColorMixedBlack {
				mode = colorcore.SeparateCMY
			}
			if err := colorcore.SeparateRGB(strip[:rows*rowBytes], planes, mode); err != nil {
				return XPLPage{}, err
			}
		}
		for i := 0; i < len(channels); i++ {
			if err := ctx.Err(); err != nil {
				return XPLPage{}, err
			}
			k := channels[i]
			p, dots, err := colorcore.AppendPackedPlane(packed[:0], planes[k], w, rows, opts.BitThreshold)
			if err != nil {
				return XPLPage{}, err
			}
			wire, err := colorcore.AppendT82Band(nil, p, aligned, rows, colorcore.T82DefaultOptions)
			if err != nil {
				return XPLPage{}, err
			}
			out.Bands = append(out.Bands, XPLBand{TopRow: uint16(top), AlignedWidth: uint16(aligned), Rows: uint16(rows), Channel: k, DotCount: uint32(dots), JBIG: wire})
		}
		if withNext {
			copy(strip[:rowBytes], strip[rows*rowBytes:])
		}
	}
	return out, nil
}
