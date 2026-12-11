package sublimation

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"image"
	"testing"
)

var referenceDye = []byte{
	255, 0, 0, 255, 0, 255, 0, 128, 0, 0, 255, 0,
	123, 87, 22, 255, 255, 255, 255, 255, 0, 0, 0, 255,
}

var referenceResin = []byte{
	89, 79, 69, 0, 0, 0, 0, 255, 255, 255, 255, 0,
	255, 255, 255, 255, 191, 66, 89, 191, 199, 0, 22, 192,
}

type planeVector struct {
	name          Plane
	setting, data string
}

func assertPlanes(t *testing.T, got EncodedCardPage, want []planeVector) {
	t.Helper()
	if len(got.Planes) != len(want) {
		t.Fatalf("got %d planes, want %d", len(got.Planes), len(want))
	}
	var n int
	for i, vec := range want {
		p := got.Planes[i]
		if p.Name != vec.name || hex.EncodeToString(p.Setting) != vec.setting || hex.EncodeToString(p.Data) != vec.data {
			t.Fatalf("plane %d: %s %x %x, want %s %s %s", i, p.Name, p.Setting, p.Data, vec.name, vec.setting, vec.data)
		}
		n += (len(vec.setting) + len(vec.data)) / 2
	}
	if got.TotalBytes() != n {
		t.Fatalf("byte count %d, want %d", got.TotalBytes(), n)
	}
}

func TestHalfYMCPageMatchesDart(t *testing.T) {
	page := CardPage{
		Width: 3, Height: 2, YMC: CardLayer{referenceDye, DPI300x600}, K: CardLayer{referenceResin, DPI300x1200},
		OffsetX: 15, OffsetY: 2, HalfOffset: 97, Overcoat: true, Resin: ResinOptions{FontBeautify: true},
	}
	opts := CardPageOptions{Ribbon: RibbonHalfYMC, Side: 2, DyeCanvasHeight: 5, OvercoatSize: image.Pt(4, 2)}
	got, err := EncodeCardPage(context.Background(), page, opts)
	if err != nil {
		t.Fatal(err)
	}
	assertPlanes(t, got, []planeVector{
		{Yellow, "1b430000180000000f0002000500060000020000000000000000000000000000", "1b4402001e00000059656c6c6f770000ff020003000d00970300000000000000ffe9800000ff"},
		{Magenta, "", "1b4402001e0000004d6167656e746100ff020003000d00970300000000000000ffa8000000ff"},
		{Cyan, "", "1b4402001e0000004379616e00000000ff020003000d009703000000000000000084800000ff"},
		{Black, "1b4d000018000000000000009002e00f00040000000000000000000000000000", "1b44020022000000426c61636b000000ff020003000d0000000000000000000017fa00ff00faff110000"},
		{Overlay, "1b4b000018000000000000000200040000010000000000000000000000000000", "1b440200200000004f766572436f7274ff020004000d00000000000000000000ffffffffffffffff"},
	})
	opts.RequireOpaqueDye = true
	if p, err := EncodeCardPage(context.Background(), page, opts); err == nil || len(p.Planes) != 0 {
		t.Fatal("strict YMC accepted transparent input")
	}
}

func TestMetallicResinPagesMatchDart(t *testing.T) {
	for _, tc := range []struct {
		ribbon Ribbon
		name   Plane
		data   string
	}{
		{RibbonSilver, Silver, "1b4402002200000053696c7665720000ff02000300280000000000000000000017fa00ff00faff110000"},
		{RibbonWhite, White, "1b440200220000005768697465000000ff020003002a0000000000000000000017fa00ff00faff110000"},
	} {
		page := CardPage{Width: 3, Height: 2, Resin: ResinOptions{FontBeautify: true}}
		if tc.name == Silver {
			page.S.RGBA = referenceResin
		} else {
			page.W.RGBA = referenceResin
		}
		got, err := EncodeCardPage(context.Background(), page, CardPageOptions{Ribbon: tc.ribbon, Side: 2})
		if err != nil {
			t.Fatal(err)
		}
		assertPlanes(t, got, []planeVector{{tc.name, "1b4d000018000000000000009002f80300010000000000000000000000000000", tc.data}})
	}
}

func TestPrepareResinGrayKeepsInputAndMatchesDart(t *testing.T) {
	input := bytes.Clone(referenceResin)
	for _, mode := range []ResinDither{ResinNoDither, ResinThreshold, ResinFloydSteinberg, ResinBayer} {
		want := "7f007fffff00"
		if mode == ResinNoDither {
			want = "7f007fff8f6d"
		}
		out := make([]byte, 6)
		if err := prepareResinGray(out, input, 3, 2, ResinOptions{Dither: mode, FontBeautify: true}); err != nil || hex.EncodeToString(out) != want {
			t.Fatalf("mode %d: %x, %v, want %s", mode, out, err, want)
		}
	}
	if !bytes.Equal(input, referenceResin) {
		t.Fatal("converted resin mutated source")
	}
}

func TestCardPageRejectsInvalidInputs(t *testing.T) {
	valid := CardPage{Width: 3, Height: 2, YMC: CardLayer{RGBA: referenceDye}}
	for _, tc := range []struct {
		page CardPage
		opts CardPageOptions
	}{
		{valid, CardPageOptions{Ribbon: RibbonBlack}},
		{valid, CardPageOptions{Ribbon: 255}},
		{valid, CardPageOptions{Ribbon: RibbonYMCKO, Side: 3}},
		{CardPage{Width: 3, Height: 2}, CardPageOptions{Ribbon: RibbonYMCKO}},
		{CardPage{Width: 3, Height: 2, YMC: CardLayer{RGBA: referenceDye}, HalfOffset: 509}, CardPageOptions{Ribbon: RibbonHalfYMC}},
		{CardPage{Width: 3, Height: 2, YMC: CardLayer{RGBA: []byte{0}}}, CardPageOptions{Ribbon: RibbonYMCKO}},
	} {
		if p, err := EncodeCardPage(context.Background(), tc.page, tc.opts); err == nil || len(p.Planes) > 0 {
			t.Fatalf("invalid page was encoded: %+v, %v", tc.opts, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := EncodeCardPage(ctx, valid, CardPageOptions{Ribbon: RibbonYMCKO}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled page: %v", err)
	}
}
