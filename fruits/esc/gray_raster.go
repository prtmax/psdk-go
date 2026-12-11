package esc

import (
	"errors"
	"image"
	"image/color"
	"math"
	"slices"

	escargs "github.com/prtmax/psdk-go/fruits/esc/args"
	"github.com/prtmax/psdk-go/internal/thermalzlib"
)

const maxGrayRasterBytes = 32 << 20

type GrayRasterOptions struct {
	Compress bool
	Reverse  bool
}

// AppendGrayRaster encodes a 16-level raster instruction. The printer must
// already be in grayscale image mode. Transparent pixels are placed on white.
func AppendGrayRaster(dst []byte, src image.Image, opts GrayRasterOptions) ([]byte, error) {
	if src == nil {
		return dst, errors.New("ESC grayscale image is required")
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < 1 || h < 1 || w > math.MaxUint16 || h > math.MaxUint16 {
		return dst, errors.New("invalid ESC grayscale raster dimensions")
	}
	stride := (w + 1) / 2
	if h > maxGrayRasterBytes/stride {
		return dst, errors.New("ESC grayscale raster exceeds byte limit")
	}
	if opts.Compress {
		packed := make([]byte, stride*h)
		packGrayRaster(packed, src, bounds, stride, opts.Reverse)
		data := thermalzlib.Append(nil, packed)
		return (&escargs.EImageGray{Width: w, Height: h, ImageData: data}).AppendTo(dst), nil
	}
	dst = slices.Grow(dst, 8+stride*h)
	dst = (&escargs.EImageGray{Width: w, Height: h}).AppendTo(dst)
	start := len(dst)
	dst = dst[:start+stride*h]
	packGrayRaster(dst[start:], src, bounds, stride, opts.Reverse)
	return dst, nil
}

func packGrayRaster(dst []byte, src image.Image, bounds image.Rectangle, stride int, reverse bool) {
	switch src := src.(type) {
	case *image.Gray:
		ditherGray(dst, bounds, stride, reverse, src.GrayAt)
	case *image.NRGBA:
		ditherGray(dst, bounds, stride, reverse, src.NRGBAAt)
	case *image.RGBA:
		ditherGray(dst, bounds, stride, reverse, src.RGBAAt)
	case *image.NRGBA64:
		ditherGray(dst, bounds, stride, reverse, src.NRGBA64At)
	case *image.RGBA64:
		ditherGray(dst, bounds, stride, reverse, src.RGBA64At)
	default:
		ditherGray(dst, bounds, stride, reverse, src.At)
	}
}

func ditherGray[C color.Color](dst []byte, bounds image.Rectangle, stride int, reverse bool, at func(int, int) C) {
	w, h := bounds.Dx(), bounds.Dy()
	diffusion := make([]int16, 2*(w+2))
	current, next := diffusion[:w+2], diffusion[w+2:]
	for y := 0; y < h; y++ {
		row := dst[y*stride:][:stride]
		for x := 0; x < w; x++ {
			r, g, b, a := at(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			// Convert 16-bit premultiplied channels to 8-bit luma, over white.
			y8 := int((299*r + 587*g + 114*b + 1000*(0xffff-a) + 128500) / 257000)
			i := x + 1
			corrected := min(255, max(0, y8+int(current[i])))
			level := (corrected + 8) / 17
			ink := byte(15 - level)
			if reverse {
				ink = byte(level)
			}
			if x&1 == 0 {
				row[x/2] = ink << 4
			} else {
				row[x/2] |= ink
			}
			e := int16(corrected - level*17)
			current[i+1] += e * 7 / 16
			next[i-1] += e * 3 / 16
			next[i] += e * 5 / 16
			next[i+1] += e / 16
		}
		current, next = next, current
		clear(next)
	}
}
