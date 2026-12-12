package colorcore

import (
	"errors"
	"math"
	"slices"
)

// AppendPackedPlane packs row-major 8-bit ink coverage into a byte-aligned,
// MSB-first raster. Padding beyond width never adds ink, even at threshold 0.
// dst must not overlap coverage.
func AppendPackedPlane(dst, coverage []byte, width, rows int, threshold byte) ([]byte, int, error) {
	if width < 1 || rows < 1 || width > math.MaxInt-7 || width > math.MaxInt/rows || width*rows != len(coverage) {
		return dst, 0, errors.New("invalid packed plane dimensions")
	}
	stride := (width + 7) / 8
	n := stride * rows
	if n > math.MaxInt-len(dst) {
		return dst, 0, errors.New("packed plane exceeds Go slice bounds")
	}
	start := len(dst)
	dst = slices.Grow(dst, n)[:start+n]
	out := dst[start:]
	dots := 0
	for row := 0; row < rows; row++ {
		line := coverage[row*width : (row+1)*width]
		for i := 0; i < stride; i++ {
			x := i * 8
			var packed byte
			for j, v := range line[x:min(x+8, width)] {
				if v >= threshold {
					packed |= 0x80 >> j
					dots++
				}
			}
			out[row*stride+i] = packed
		}
	}
	return dst, dots, nil
}
