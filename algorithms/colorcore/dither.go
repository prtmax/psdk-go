package colorcore

import (
	"errors"
	"math"
	"slices"
)

type DitherAlgorithm byte

const (
	Threshold DitherAlgorithm = iota
	FloydSteinberg
	VendorRGBLUT
	VendorMonoSerpentine
	BayerInkjet
	BayerSublimation
	TextLineEnhance
)

var vendorED = [256]byte{
	23, 31, 46, 108, 1, 9, 99, 53, 0, 119, 64, 1, 16, 113, 78, 56,
	28, 118, 69, 81, 78, 33, 61, 53, 18, 97, 99, 90, 62, 30, 88, 33,
	121, 2, 5, 118, 74, 41, 78, 78, 122, 12, 125, 22, 51, 40, 115, 119,
	88, 73, 122, 30, 25, 55, 2, 117, 11, 81, 109, 43, 23, 79, 107, 84,
	47, 56, 31, 87, 99, 5, 109, 104, 103, 112, 26, 71, 26, 72, 51, 11,
	67, 110, 59, 66, 24, 6, 70, 38, 16, 107, 89, 27, 117, 18, 48, 115,
	10, 7, 119, 81, 40, 73, 0, 121, 42, 86, 17, 88, 99, 61, 50, 106,
	57, 114, 116, 125, 106, 114, 109, 44, 105, 27, 98, 118, 51, 53, 71, 85,
	91, 30, 116, 69, 33, 92, 121, 31, 16, 115, 2, 100, 13, 94, 70, 95,
	110, 1, 2, 83, 114, 29, 23, 117, 127, 114, 0, 100, 63, 54, 120, 119,
	7, 99, 74, 50, 93, 12, 98, 23, 106, 14, 53, 75, 118, 91, 79, 42,
	126, 108, 6, 41, 54, 2, 12, 105, 85, 64, 20, 62, 19, 9, 23, 120,
	95, 115, 110, 51, 34, 33, 43, 85, 93, 44, 111, 102, 36, 5, 110, 65,
	63, 15, 92, 4, 96, 16, 99, 1, 110, 34, 46, 125, 15, 51, 10, 72,
	47, 75, 16, 97, 70, 121, 123, 29, 115, 104, 113, 46, 67, 100, 35, 109,
	90, 115, 56, 7, 48, 52, 38, 107, 14, 97, 35, 33, 90, 127, 93, 116,
}

var bayer = [8][8]byte{
	{0, 48, 12, 60, 3, 51, 15, 63}, {32, 16, 44, 28, 35, 19, 47, 31},
	{8, 56, 4, 52, 11, 59, 7, 55}, {40, 24, 36, 20, 43, 27, 39, 23},
	{2, 50, 14, 62, 1, 49, 13, 61}, {34, 18, 46, 30, 33, 17, 45, 29},
	{10, 58, 6, 54, 9, 57, 5, 53}, {42, 26, 38, 22, 41, 25, 37, 21},
}

type DitherOptions struct {
	Algorithm DitherAlgorithm
	Threshold byte
	RowOffset int
}

// DitherStrip transforms buffer in place. FloydSteinberg and VendorRGBLUT
// update the optional extra lookahead row; keep it as the first row of the
// next strip. VendorMonoSerpentine instead carries errors in monoCarry.
// An RGBA alpha channel is always left untouched.
func DitherStrip(buffer []byte, width, rows, channels int, lookahead bool, monoCarry []int32, opts DitherOptions) error {
	if width < 1 || rows < 1 || opts.RowOffset < 0 || rows == math.MaxInt ||
		(channels != 1 && channels != 3 && channels != 4) || opts.Algorithm >= TextLineEnhance {
		return errors.New("invalid dithering strip settings")
	}
	total := rows
	if lookahead {
		total++
	}
	if !validRaster(buffer, width, total, channels) || monoCarry != nil && len(monoCarry) != width ||
		opts.Algorithm == VendorRGBLUT && channels != 3 || opts.Algorithm == VendorMonoSerpentine && channels != 1 {
		return errors.New("invalid dithering strip dimensions or channel count")
	}
	colors := min(channels, 3)
	stride := width * channels
	switch opts.Algorithm {
	case Threshold:
		for start := 0; start < rows*stride; start += channels {
			for c := 0; c < colors; c++ {
				buffer[start+c] = whiteIf(buffer[start+c] >= opts.Threshold)
			}
		}
	case FloydSteinberg, VendorRGBLUT:
		diffuse(buffer, nil, width, rows, total, channels, opts)
	case VendorMonoSerpentine:
		monoSerpentine(buffer, width, rows, monoCarry, opts.RowOffset)
	case BayerInkjet, BayerSublimation:
		for y := 0; y < rows; y++ {
			for x := 0; x < width; x++ {
				thresh := bayer[(opts.RowOffset%8+y%8)%8][x%8] * 4
				i := y*stride + x*channels
				if opts.Algorithm == BayerSublimation && colors == 3 {
					// Keep the reference's truncated float luma (no rounding).
					luma := byte(0.30*float64(buffer[i]) + 0.59*float64(buffer[i+1]) + 0.11*float64(buffer[i+2]))
					v := whiteIf(luma > thresh)
					buffer[i], buffer[i+1], buffer[i+2] = v, v, v
				} else {
					for c := 0; c < colors; c++ {
						buffer[i+c] = whiteIf(buffer[i+c] > thresh)
					}
				}
			}
		}
	}
	return nil
}

// Dither transforms a full raster in place, including TextLineEnhance.
func Dither(buffer []byte, width, height, channels int, opts DitherOptions) error {
	if opts.Algorithm != TextLineEnhance {
		return DitherStrip(buffer, width, height, channels, false, nil, opts)
	}
	if !validRaster(buffer, width, height, channels) || (channels != 1 && channels != 3 && channels != 4) {
		return errors.New("invalid text-enhancement raster")
	}
	diffuse(buffer, slices.Clone(buffer), width, height, height, channels, opts)
	return nil
}

func validRaster(b []byte, w, h, c int) bool {
	return w > 0 && h > 0 && c > 0 && w <= math.MaxInt/c && w*c <= math.MaxInt/h && len(b) == w*h*c
}

func whiteIf(v bool) byte {
	if v {
		return 255
	}
	return 0
}

func addError(b []byte, i, err, weight int) { b[i] = byte(min(255, max(0, int(b[i])+err*weight/16))) }

func diffuse(buf, original []byte, w, rows, total, channels int, opts DitherOptions) {
	stride, colors := w*channels, min(channels, 3)
	for y := 0; y < rows; y++ {
		for x := 0; x < w; x++ {
			for c := 0; c < colors; c++ {
				i := y*stride + x*channels + c
				if original != nil {
					lo, hi := original[i], original[i]
					for ny := max(0, y-1); ny <= min(rows-1, y+1); ny++ {
						for nx := max(0, x-1); nx <= min(w-1, x+1); nx++ {
							v := original[ny*stride+nx*channels+c]
							lo, hi = min(lo, v), max(hi, v)
						}
					}
					if hi-lo >= 96 {
						buf[i] = whiteIf(original[i] > opts.Threshold)
						continue
					}
				}
				old := buf[i]
				ink := old > opts.Threshold
				if opts.Algorithm == VendorRGBLUT {
					ink = old >= vendorED[old]
				}
				val := whiteIf(ink)
				err := int(old) - int(val)
				buf[i] = val
				if x+1 < w {
					addError(buf, i+channels, err, 7)
				}
				if y+1 < total {
					// The H100 vendor LUT intentionally wraps the lower-left
					// error into the current row at x=0, except at width one.
					if x > 0 || opts.Algorithm == VendorRGBLUT && w > 1 {
						addError(buf, i+stride-channels, err, 3)
					}
					addError(buf, i+stride, err, 5)
					if x+1 < w {
						addError(buf, i+stride+channels, err, 1)
					}
				}
			}
		}
	}
}

func monoSerpentine(buf []byte, w, h int, carry []int32, offset int) {
	cur := carry
	if cur == nil {
		cur = make([]int32, w)
	}
	next := make([]int32, w)
	for y := 0; y < h; y++ {
		start, stop, step := 0, w, 1
		if (offset^y)&1 != 0 {
			start, stop, step = w-1, -1, -1
		}
		for x := start; x != stop; x += step {
			i := y*w + x
			v := int32(buf[i]) + cur[x]
			buf[i] = whiteIf(v >= 129)
			err := v - int32(buf[i])
			down := err / 2
			next[x] += down
			if tx := x + step; tx >= 0 && tx < w {
				cur[tx] += err - down
			}
		}
		cur, next = next, cur
		clear(next)
	}
	copy(carry, cur)
}
