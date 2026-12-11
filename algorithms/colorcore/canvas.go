package colorcore

import (
	"errors"
	"image"
	"math"
)

// CanvasOptions describes the physical paper and the source image.
type CanvasOptions struct {
	PaperWidthMM, PaperHeightMM float64
	DPIX, DPIY                  int
	SourceSize                  image.Point
	NUp                         int // One of 1, 2, 4, or 9.
	Borderless, RoundPage       bool
}

// CanvasGeometry describes the printer canvas and fitted image slots. Slot
// rectangles may extend beyond their cells in borderless mode.
type CanvasGeometry struct {
	PageSize, CanvasSize image.Point
	AlignedWidth         int
	Printable            image.Rectangle
	Columns, Rows        int
	Slots                [9]image.Rectangle
	RotateSource         bool // Clockwise 90 degrees.
}

// ComputeCanvasGeometry follows the PSDK canvas rules for printable margins,
// borderless bleed, page orientation, and asymmetric resolution.
func ComputeCanvasGeometry(o CanvasOptions) (CanvasGeometry, error) {
	var g CanvasGeometry
	invalid := errors.New("invalid printer canvas geometry")
	sw, sh := o.SourceSize.X, o.SourceSize.Y
	if o.PaperWidthMM <= 0 || o.PaperHeightMM <= 0 || o.DPIX <= 0 || o.DPIY <= 0 || o.DPIX > math.MaxInt32 || o.DPIY > math.MaxInt32 || sw <= 0 || sh <= 0 || sw > math.MaxInt32 || sh > math.MaxInt32 {
		return g, invalid
	}
	switch o.NUp {
	case 1:
		g.Columns, g.Rows = 1, 1
	case 2:
		g.Columns, g.Rows = 1, 2
	case 4:
		g.Columns, g.Rows = 2, 2
	case 9:
		g.Columns, g.Rows = 3, 3
	default:
		return g, errors.New("canvas N-up mode must be 1, 2, 4, or 9")
	}
	g.RotateSource = o.NUp == 2 && sw <= sh || o.NUp != 2 && sw > sh
	if g.RotateSource {
		sw, sh = sh, sw
	}
	px := func(mm float64, dpi int) float64 { return mm / 25.4 * float64(dpi) }
	pixelCount := func(v float64) bool { return v >= 1 && v < math.MaxInt32+1 }
	pw, ph := px(o.PaperWidthMM, o.DPIX), px(o.PaperHeightMM, o.DPIY)
	if o.RoundPage {
		pw, ph = math.Round(pw), math.Round(ph)
	}
	if !pixelCount(pw) || !pixelCount(ph) {
		return CanvasGeometry{}, invalid
	}
	g.PageSize = image.Pt(int(pw), int(ph))
	bleed := 0.
	mx, my := float64(o.DPIX)*(5./25.4), float64(o.DPIY)*(5./25.4)
	if o.Borderless {
		bleed, mx, my = 4, 0, 0
	} else if o.PaperWidthMM <= 10 || o.PaperHeightMM <= 10 {
		return CanvasGeometry{}, invalid
	}
	cw, ch := px(o.PaperWidthMM+bleed, o.DPIX), px(o.PaperHeightMM+bleed, o.DPIY)
	if !pixelCount(cw) || !pixelCount(ch) || cw >= math.MaxInt32-6 {
		return CanvasGeometry{}, invalid
	}
	g.CanvasSize = image.Pt(int(cw), int(ch))
	g.AlignedWidth = (g.CanvasSize.X + 7) &^ 7
	x, y := int(mx), int(my)
	wp, hp := float64(g.CanvasSize.X)-2*mx, float64(g.CanvasSize.Y)-2*my
	if !pixelCount(wp) || !pixelCount(hp) {
		return CanvasGeometry{}, invalid
	}
	g.Printable = image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+int(wp), y+int(hp))}
	cellW, cellH := int(wp)/g.Columns, int(hp)/g.Rows
	boxW, boxH := cellW, cellH
	ratio := float64(o.DPIX) / float64(o.DPIY)
	switch {
	case o.Borderless:
		dpi := min(o.DPIX, o.DPIY)
		boxW = int(px(o.PaperWidthMM+bleed, dpi)) / g.Columns
		boxH = int(px(o.PaperHeightMM+bleed, dpi)) / g.Rows
	case ratio > 1:
		boxW = int(float64(cellW) / ratio)
	case ratio < 1:
		boxH = int(float64(cellH) * ratio)
	}
	if boxW <= 0 || boxH <= 0 {
		return CanvasGeometry{}, invalid
	}
	fitW, fitH := float64(boxW), float64(boxH)
	aspect := float64(sw) / float64(sh)
	scaledH := fitW / aspect
	if o.Borderless && scaledH < fitH || !o.Borderless && scaledH > fitH {
		fitW = math.Trunc(fitH * aspect)
	} else {
		fitH = math.Trunc(scaledH)
	}
	if !pixelCount(fitW) || !pixelCount(fitH) {
		return CanvasGeometry{}, invalid
	}
	if ratio > 1 {
		fitW = math.Trunc(fitW * ratio)
	} else if ratio < 1 {
		fitH = math.Trunc(fitH / ratio)
	}
	if !pixelCount(fitW) || !pixelCount(fitH) {
		return CanvasGeometry{}, invalid
	}
	if !o.Borderless {
		fitW, fitH = min(fitW, float64(cellW)), min(fitH, float64(cellH))
	}
	for k := 0; k < g.Columns*g.Rows; k++ {
		sx := x + k%g.Columns*cellW + (cellW-int(fitW))/2
		sy := y + k/g.Columns*cellH + (cellH-int(fitH))/2
		if int64(sx)+int64(fitW) > math.MaxInt || int64(sy)+int64(fitH) > math.MaxInt {
			return CanvasGeometry{}, invalid
		}
		g.Slots[k] = image.Rect(sx, sy, sx+int(fitW), sy+int(fitH))
	}
	return g, nil
}
