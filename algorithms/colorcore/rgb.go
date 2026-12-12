package colorcore

import "errors"

// CompositeWhite converts straight (non-premultiplied) RGBA over white.
func CompositeWhite(r, g, b, a byte) (byte, byte, byte) {
	switch a {
	case 255:
		return r, g, b
	case 0:
		return 255, 255, 255
	}
	background := (255-int(a))*255 + 127
	alpha := int(a)
	return byte((background + alpha*int(r)) / 255), byte((background + alpha*int(g)) / 255), byte((background + alpha*int(b)) / 255)
}

func MonoDarkness(r, g, b byte) byte {
	return 255 - byte((299*int(r)+587*int(g)+114*int(b)+500)/1000)
}

type Separation byte

const (
	SeparateCMYK Separation = iota
	SeparateCMY
)

// SeparateRGB writes one byte of ink coverage per channel and pixel. The
// planes are K, C, M, Y; in CMY mode the K plane must be nil.
func SeparateRGB(rgb []byte, planes [4][]byte, mode Separation) error {
	if len(rgb)%3 != 0 || mode > SeparateCMY {
		return errors.New("invalid RGB separation input")
	}
	n := len(rgb) / 3
	for i, p := range planes {
		if mode == SeparateCMY && i == 0 {
			if len(p) != 0 {
				return errors.New("mixed-black mode does not use a K plane")
			}
		} else if len(p) != n {
			return errors.New("inconsistent RGB separation plane dimensions")
		}
	}
	for i := 0; i < n; i++ {
		r, g, b := int(rgb[3*i]), int(rgb[3*i+1]), int(rgb[3*i+2])
		c, m, y := 255-r, 255-g, 255-b
		k := min(c, m, y)
		if mode == SeparateCMYK {
			if hi := max(c, m, y); hi > k {
				k = k * k * k / (hi * hi)
			}
			planes[0][i] = byte(k)
			planes[1][i], planes[2][i], planes[3][i] = byte(c-k), byte(m-k), byte(y-k)
		} else {
			// Same truncation as the reference formula, with denominator 255*4.
			planes[1][i] = byte(k + (1020-g)*(c-k)/1020)
			planes[2][i] = byte(k + (1020-b)*(m-k)/1020)
			planes[3][i] = byte(k + (1020-r)*(y-k)/1020)
		}
	}
	return nil
}
