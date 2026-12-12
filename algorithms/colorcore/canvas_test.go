package colorcore

import (
	"image"
	"math"
	"testing"
)

func TestCanvasGeometryMatchesDart(t *testing.T) {
	for _, tc := range []struct {
		opts         CanvasOptions
		page, canvas image.Point
		aligned      int
		rotate       bool
		printable    image.Rectangle
		slots        []image.Rectangle
	}{
		{CanvasOptions{210, 297, 600, 600, image.Pt(1200, 900), 1, false, false}, image.Pt(4960, 7015), image.Pt(4960, 7015), 4960, true,
			image.Rect(118, 118, 4841, 6896), []image.Rectangle{image.Rect(118, 358, 4841, 6655)}},
		{CanvasOptions{210, 297, 300, 600, image.Pt(900, 1200), 2, false, false}, image.Pt(2480, 7015), image.Pt(2480, 7015), 2480, true,
			image.Rect(59, 118, 2420, 6896), []image.Rectangle{image.Rect(110, 118, 2368, 3506), image.Rect(110, 3507, 2368, 6895)}},
		{CanvasOptions{101.6, 152.4, 600, 1200, image.Pt(100, 300), 4, true, true}, image.Pt(2400, 7200), image.Pt(2494, 7388), 2496, false,
			image.Rect(0, 0, 2494, 7388), []image.Rectangle{image.Rect(0, -1894, 1247, 5588), image.Rect(1247, -1894, 2494, 5588), image.Rect(0, 1800, 1247, 9282), image.Rect(1247, 1800, 2494, 9282)}},
		{CanvasOptions{54, 86, 600, 300, image.Pt(600, 200), 9, true, false}, image.Pt(1275, 1015), image.Pt(1370, 1062), 1376, true,
			image.Rect(0, 0, 1370, 1062), []image.Rectangle{image.Rect(0, -165, 456, 519), image.Rect(456, -165, 912, 519), image.Rect(912, -165, 1368, 519),
				image.Rect(0, 189, 456, 873), image.Rect(456, 189, 912, 873), image.Rect(912, 189, 1368, 873), image.Rect(0, 543, 456, 1227), image.Rect(456, 543, 912, 1227), image.Rect(912, 543, 1368, 1227)}},
	} {
		g, err := ComputeCanvasGeometry(tc.opts)
		if err != nil || g.PageSize != tc.page || g.CanvasSize != tc.canvas || g.AlignedWidth != tc.aligned || g.RotateSource != tc.rotate || g.Printable != tc.printable || g.Columns*g.Rows != len(tc.slots) {
			t.Fatalf("N-up %d: bad geometry %+v: %v", tc.opts.NUp, g, err)
		}
		for i, want := range tc.slots {
			if g.Slots[i] != want {
				t.Fatalf("N-up %d slot %d: got %v, want %v", tc.opts.NUp, i, g.Slots[i], want)
			}
		}
	}
}

func TestCanvasRejectsInvalidArguments(t *testing.T) {
	o := CanvasOptions{210, 297, 600, 600, image.Pt(100, 200), 1, false, false}
	for _, bad := range []func(*CanvasOptions){
		func(o *CanvasOptions) { o.PaperWidthMM = math.NaN() },
		func(o *CanvasOptions) { o.PaperHeightMM = 1e30 },
		func(o *CanvasOptions) { o.PaperWidthMM = 10 },
		func(o *CanvasOptions) { o.DPIX = 0 },
		func(o *CanvasOptions) { o.SourceSize.X = 0 },
		func(o *CanvasOptions) { o.NUp = 3 },
	} {
		copy := o
		bad(&copy)
		if _, err := ComputeCanvasGeometry(copy); err == nil {
			t.Fatalf("accepted %+v", copy)
		}
	}
}
