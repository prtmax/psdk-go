package sublimation

import (
	"bytes"
	"context"
	"encoding/hex"
	"slices"
	"testing"
)

func TestCardCanvasMatchesDart(t *testing.T) {
	elements := []CanvasElement{
		{CanvasYMC, 3, 2, 0, 0, []byte{255, 0, 0, 255, 0, 255, 0, 128, 0, 0, 255, 255, 0, 0, 0, 0, 10, 30, 50, 255, 20, 40, 60, 255}},
		{CanvasWhite, 2, 1, 1, 0, []byte{30, 0, 60, 192, 0, 0, 0, 255}},
		{CanvasSilver, 2, 1, 1, 0, []byte{0, 0, 0, 128, 20, 30, 40, 64}},
		{CanvasBlack, 2, 2, 2, -1, []byte{0, 0, 0, 255, 0, 0, 0, 0, 1, 2, 3, 128, 0, 0, 0, 255}},
	}
	for _, c := range []struct {
		vertical bool
		want     [4]string
	}{
		{false, [4]string{
			"ff0000ffefffefffffffffffffffffffffffffff0a1e32ff14283cffffffffffffffffffffffffffffffffffffffffff",
			"000000001e003c600000005f000000000000000000000000000000000000000000000000000000000000000000000000",
			"0000000000000080141e2820000000000000000000000000000000000000000000000000000000000000000000000000",
			"000000000000000001020380000000ff0000000000000000000000000000000000000000000000000000000000000000",
		}},
		{true, [4]string{
			"ffffffffffffffffffffffffff0000ffffffffffffffffff0a1e32ffefffefffffffffffffffffff14283cffffffffff",
			"000000000000000000000000000000000000000000000000000000001e003c600000000000000000000000000000005f",
			"0000000000000000000000000000000000000000000000000000000000000080000000000000000000000000141e2820",
			"000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001020380",
		}},
	} {
		opts := CardCanvasOptions{Width: 4, Height: 3, Vertical: c.vertical, YMC: DPI300x600}
		p, err := ComposeCardCanvas(context.Background(), elements, opts)
		if err != nil || p.Width != 4 || p.Height != 3 || p.YMC.DPI != DPI300x600 {
			t.Fatalf("card geometry: %+v, %v", p, err)
		}
		for i, layer := range []CardLayer{p.YMC, p.W, p.S, p.K} {
			if got := hex.EncodeToString(layer.RGBA); got != c.want[i] {
				t.Errorf("vertical=%v panel=%d: %s, want %s", c.vertical, i, got, c.want[i])
			}
		}
		backwards := slices.Clone(elements)
		slices.Reverse(backwards)
		q, err := ComposeCardCanvas(context.Background(), backwards, opts)
		if err != nil || !bytes.Equal(q.YMC.RGBA, p.YMC.RGBA) || !bytes.Equal(q.W.RGBA, p.W.RGBA) || !bytes.Equal(q.S.RGBA, p.S.RGBA) || !bytes.Equal(q.K.RGBA, p.K.RGBA) {
			t.Fatal("lower layers could overwrite higher-priority masks")
		}
	}
}

func TestCanvasAllocationAndPageEncoding(t *testing.T) {
	black := CanvasElement{CanvasBlack, 1, 1, 0, 0, []byte{0, 0, 0, 255}}
	for _, half := range []bool{false, true} {
		p, err := ComposeCardCanvas(context.Background(), nil, CardCanvasOptions{HalfYMC: half, Overcoat: true})
		width := uint16(StandardCardWidth)
		if half {
			width = HalfYMCWidth
		}
		if err != nil || p.Width != width || p.Height != StandardCardHeight || !p.Overcoat || len(p.YMC.RGBA) != 0 {
			t.Fatalf("canvas defaults: %+v, %v", p, err)
		}
	}
	p, err := ComposeCardCanvas(context.Background(), []CanvasElement{black}, CardCanvasOptions{Width: 2, Height: 1})
	if err != nil || len(p.YMC.RGBA) != 0 || len(p.K.RGBA) != 8 {
		t.Fatalf("canvas layer selection: %+v, %v", p, err)
	}
	encoded, err := EncodeCardPage(context.Background(), p, CardPageOptions{Ribbon: RibbonBlack})
	if err != nil || len(encoded.Planes) != 1 || encoded.Planes[0].Name != Black {
		t.Fatalf("canvas-to-card encoding: %+v, %v", encoded, err)
	}
	black.RGBA = black.RGBA[:3]
	if _, err := ComposeCardCanvas(context.Background(), []CanvasElement{black}, CardCanvasOptions{}); err == nil {
		t.Fatal("invalid element accepted")
	}
}
