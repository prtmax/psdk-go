package sublimation

import "github.com/prtmax/psdk-go/algorithms/colorcore"

func prepareResinGray(dst, rgba []byte, w, h int, opts ResinOptions) error {
	var row []byte
	var edges []byte
	if opts.FontBeautify && w >= 3 {
		row = make([]byte, w*4)
		if opts.Dither != ResinNoDither {
			edges = make([]byte, (w*h+7)/8)
		}
	}
	for y := 0; y < h; y++ {
		src := rgba[y*w*4:][:w*4]
		if row != nil {
			copy(row, src)
			beautifyResinRow(row)
			src = row
		}
		for x := 0; x < w; x++ {
			p, i := x*4, y*w+x
			r, g, b, a := src[p], src[p+1], src[p+2], src[p+3]
			if edges != nil && r|g|b == 0 && a == 128 {
				edges[i>>3] |= 1 << (i & 7)
			}
			r, g, b = colorcore.CompositeWhite(r, g, b, a)
			// Preserve the reference's truncation and evaluation order.
			dst[i] = byte(0.30*float64(r) + 0.59*float64(g) + 0.11*float64(b))
		}
	}
	if opts.Dither == ResinNoDither {
		return nil
	}
	threshold := byte(128)
	if opts.Threshold != nil {
		threshold = *opts.Threshold
	}
	alg := colorcore.Threshold
	switch opts.Dither {
	case ResinFloydSteinberg:
		alg = colorcore.FloydSteinberg
	case ResinBayer:
		alg = colorcore.BayerSublimation
	}
	if err := colorcore.Dither(dst, w, h, 1, colorcore.DitherOptions{Algorithm: alg, Threshold: threshold}); err != nil {
		return err
	}
	if edges != nil {
		for i := range dst {
			if edges[i>>3]&(1<<(i&7)) != 0 {
				dst[i] = 127
			}
		}
	}
	return nil
}

func beautifyResinRow(row []byte) {
	for i := 4; i < len(row)-4; i += 4 {
		if row[i+3] == 255 && row[i]|row[i+1]|row[i+2] == 0 && (row[i-1] == 0 || row[i-1] == 128) && row[i+7] == 0 {
			copy(row[i-4:i], "\x00\x00\x00\x80")
			copy(row[i+4:i+8], "\x00\x00\x00\x80")
		}
	}
}
