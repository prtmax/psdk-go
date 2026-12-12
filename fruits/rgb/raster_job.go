package rgb

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"sync"

	"golang.org/x/image/bmp"
)

type RasterJobOptions struct {
	PrintJobOptions
	JPEGQuality int // Required for JPEG; ignored for PNG or BMP.
}

type pngBufferPool struct{ sync.Pool }

func (p *pngBufferPool) Get() *png.EncoderBuffer {
	if v := p.Pool.Get(); v != nil {
		return v.(*png.EncoderBuffer)
	}
	return nil
}

func (p *pngBufferPool) Put(b *png.EncoderBuffer) { p.Pool.Put(b) }

var rasterPNG = png.Encoder{CompressionLevel: png.BestSpeed, BufferPool: new(pngBufferPool)}

// AppendRasterJob encodes an already decoded color image once and wraps it
// in an offline RGB print job. Only standalone JPEG, PNG, and BMP are valid.
func AppendRasterJob(ctx context.Context, dst []byte, src image.Image, opts RasterJobOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return dst, err
	}
	if src == nil {
		return dst, errors.New("RGB print image is required")
	}
	if err := opts.PrintJobOptions.validate(); err != nil {
		return dst, err
	}
	size := src.Bounds().Size()
	if size.X <= 0 || size.Y <= 0 || size.X > maxImagePixels/size.Y {
		return dst, errors.New("invalid RGB print image dimensions")
	}
	data := rasterBuffer{ctx: ctx}
	var err error
	switch opts.Bitmap.Mode {
	case JPEG:
		if opts.JPEGQuality < 1 || opts.JPEGQuality > 100 {
			return dst, errors.New("RGB JPEG quality must be 1 to 100")
		}
		err = jpeg.Encode(&data, overWhite(src), &jpeg.Options{Quality: opts.JPEGQuality})
	case PNG:
		err = rasterPNG.Encode(&data, src)
	case BMP:
		err = bmp.Encode(&data, overWhite(src))
	default:
		return dst, errors.New("RGB raster job requires JPEG, PNG, or BMP mode")
	}
	if err != nil {
		return dst, err
	}
	if err := ctx.Err(); err != nil {
		return dst, err
	}
	return appendPrintJob(dst, data.Bytes(), size, opts.PrintJobOptions), nil
}

type rasterBuffer struct {
	ctx context.Context
	bytes.Buffer
}

func (w *rasterBuffer) Write(p []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	return w.Buffer.Write(p)
}

type whiteRaster struct{ image.Image }

func overWhite(src image.Image) image.Image {
	if op, ok := src.(interface{ Opaque() bool }); ok && op.Opaque() {
		return src
	}
	return whiteRaster{src}
}

func (whiteRaster) ColorModel() color.Model { return color.RGBAModel }
func (whiteRaster) Opaque() bool            { return true }

func (r whiteRaster) At(x, y int) color.Color {
	r0, g, b, a := r.Image.At(x, y).RGBA()
	white := uint32(0xffff) - a
	return color.RGBA{R: byte((r0 + white) >> 8), G: byte((g + white) >> 8), B: byte((b + white) >> 8), A: 255}
}
