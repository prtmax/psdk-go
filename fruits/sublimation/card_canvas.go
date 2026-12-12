package sublimation

import (
	"context"
	"errors"
	"fmt"
	"math"
)

const (
	StandardCardWidth  = 1800
	StandardCardHeight = 1280
	HalfYMCWidth       = 900
)

type CanvasPanel uint8

const (
	CanvasYMC CanvasPanel = iota
	CanvasWhite
	CanvasSilver
	CanvasBlack
)

type CanvasElement struct {
	Panel         CanvasPanel
	Width, Height uint16
	X, Y          int32
	RGBA          []byte
}

type CardCanvasOptions struct {
	Width, Height    uint16 // Zero selects the standard/half-YMC dimensions.
	HalfYMC          bool
	Vertical         bool // Rotate each element and its placement clockwise.
	YMC, K, S, W     DPIScale
	OffsetX, OffsetY uint16
	HalfOffset       uint16
	Overcoat         bool
	Resin            ResinOptions
}

// ComposeCardCanvas renders only the panels present in elements. Elements in
// a panel preserve input order. Higher-priority panels (K, S, W, then YMC)
// mask lower ones regardless of insertion order.
func ComposeCardCanvas(ctx context.Context, elements []CanvasElement, opts CardCanvasOptions) (CardPage, error) {
	if err := ctx.Err(); err != nil {
		return CardPage{}, err
	}
	w, h := opts.Width, opts.Height
	if w == 0 {
		w = StandardCardWidth
		if opts.HalfYMC {
			w = HalfYMCWidth
		}
	}
	if h == 0 {
		h = StandardCardHeight
	}
	if uint64(w)*uint64(h) > maxCardPixels {
		return CardPage{}, errors.New("sublimation card canvas exceeds pixel limit")
	}
	if !opts.HalfYMC && opts.HalfOffset != 0 || opts.Resin.Dither > ResinBayer {
		return CardPage{}, errors.New("invalid sublimation card canvas options")
	}
	var enabled [4]bool
	for i, e := range elements {
		if e.Panel > CanvasBlack || e.Width == 0 || e.Height == 0 || uint64(len(e.RGBA)) != uint64(e.Width)*uint64(e.Height)*4 {
			return CardPage{}, fmt.Errorf("invalid sublimation canvas element %d", i)
		}
		enabled[e.Panel] = true
	}
	if len(elements) == 0 && !opts.Overcoat {
		return CardPage{}, errors.New("sublimation card canvas has no layers")
	}
	page := CardPage{Width: w, Height: h, OffsetX: opts.OffsetX, OffsetY: opts.OffsetY,
		HalfOffset: opts.HalfOffset, Overcoat: opts.Overcoat, Resin: opts.Resin}
	planes := [...]*CardLayer{&page.YMC, &page.W, &page.S, &page.K}
	dpis := [...]DPIScale{opts.YMC, opts.W, opts.S, opts.K}
	for panel, active := range enabled {
		if !active {
			continue
		}
		if _, err := dpis[panel].resolved(); err != nil {
			return CardPage{}, err
		}
		planes[panel].DPI = dpis[panel]
		planes[panel].RGBA = make([]byte, int(w)*int(h)*4)
		if CanvasPanel(panel) == CanvasYMC {
			for i := range planes[panel].RGBA {
				planes[panel].RGBA[i] = 255
			}
		}
	}
	// Compose each source once, then walk the alpha masks only when a lower
	// panel actually exists. No rotated copies of the input elements are needed.
	for _, cut := range []bool{false, true} {
		for _, e := range elements {
			if err := ctx.Err(); err != nil {
				return CardPage{}, err
			}
			if !cut {
				applyCanvasElement(planes[e.Panel].RGBA, int(w), int(h), e, opts.Vertical, false, false)
				continue
			}
			for panel := CanvasYMC; panel < e.Panel; panel++ {
				if enabled[panel] {
					applyCanvasElement(planes[panel].RGBA, int(w), int(h), e, opts.Vertical, true, panel == CanvasYMC)
				}
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return CardPage{}, err
	}
	return page, nil
}

func applyCanvasElement(dst []byte, w, h int, e CanvasElement, vertical, cut, opaque bool) {
	srcW, srcH := int(e.Width), int(e.Height)
	x, y := int64(e.X), int64(e.Y)
	drawW, drawH := srcW, srcH
	if vertical {
		x, y = int64(w)-(y+int64(srcH)), x
		drawW, drawH = srcH, srcW
	}
	left, right := max(0, x), min(int64(w), x+int64(drawW))
	top, bottom := max(0, y), min(int64(h), y+int64(drawH))
	if left >= right || top >= bottom {
		return
	}
	step := 4
	if vertical {
		step = -srcW * 4
	}
	for dy := int(top); dy < int(bottom); dy++ {
		sx, sy := int(left-x), dy-int(y)
		if vertical {
			sx, sy = sy, srcH-1-sx
		}
		from, to := (sy*srcW+sx)*4, (dy*w+int(left))*4
		for dx := int(left); dx < int(right); dx++ {
			a := e.RGBA[from+3]
			if a != 0 {
				if cut {
					maskPixel(dst[to:to+4], a, opaque)
				} else {
					blendPixel(dst[to:to+4], e.RGBA[from:from+4])
				}
			}
			from, to = from+step, to+4
		}
	}
}

func blendPixel(dst, src []byte) {
	a, d := int(src[3]), int(dst[3])
	if a == math.MaxUint8 || d == 0 {
		copy(dst, src)
		return
	}
	inv := 255 - a
	if d == 255 {
		for i := 0; i < 3; i++ {
			dst[i] = byte((int(dst[i])*inv + int(src[i])*a + 127) / 255)
		}
		return
	}
	srcWeight, dstWeight := a*255, d*inv
	denom := srcWeight + dstWeight
	for i := 0; i < 3; i++ {
		dst[i] = byte((int(src[i])*srcWeight + int(dst[i])*dstWeight + denom/2) / denom)
	}
	dst[3] = byte(a + (dstWeight+127)/255)
}

func maskPixel(dst []byte, alpha byte, opaque bool) {
	a := int(alpha)
	if opaque {
		for i := 0; i < 3; i++ {
			dst[i] = byte((int(dst[i])*(255-a) + 255*a + 127) / 255)
		}
		return
	}
	dst[3] = byte((int(dst[3])*(255-a) + 127) / 255)
	if dst[3] == 0 {
		clear(dst[:3])
	}
}
