package inkjet

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"reflect"
	"testing"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

func TestRasterSheetMixedOrientationWireParity(t *testing.T) {
	red, green := color.NRGBA{R: 255, A: 255}, color.NRGBA{G: 255, A: 128}
	blue, black := color.NRGBA{B: 255, A: 255}, color.NRGBA{A: 255}
	root := image.NewNRGBA(image.Rect(0, 0, 6, 6))
	landscape := root.SubImage(image.Rect(1, 1, 3, 2)).(*image.NRGBA)
	landscape.SetNRGBA(1, 1, red)
	landscape.SetNRGBA(2, 1, green)
	portrait := root.SubImage(image.Rect(4, 1, 5, 3)).(*image.NRGBA)
	portrait.SetNRGBA(4, 1, black)
	portrait.SetNRGBA(4, 2, blue)
	o := colorcore.CanvasOptions{PaperWidthMM: 25.4, PaperHeightMM: 25.4, DPIX: 4, DPIY: 4, NUp: 2, Borderless: true}
	sheet, err := PrepareRasterSheet([]*image.NRGBA{landscape, portrait}, o)
	if err != nil {
		t.Fatal(err)
	}
	if sheet.CanvasSize() != image.Pt(4, 4) || sheet.PageSize() != image.Pt(4, 4) {
		t.Fatalf("unexpected sheet sizes: %v %v", sheet.PageSize(), sheet.CanvasSize())
	}
	flat := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		left, right := red, green
		if y >= 2 {
			left, right = blue, black
		}
		for x := 0; x < 4; x++ {
			if x < 2 {
				flat.SetNRGBA(x, y, left)
			} else {
				flat.SetNRGBA(x, y, right)
			}
		}
		var row [16]byte
		sheet.renderRow(row[:], y)
		if !bytes.Equal(row[:], flat.Pix[y*16:][:16]) {
			t.Fatalf("row %d: got %x, want %x", y, row, flat.Pix[y*16:][:16])
		}
	}
	opts := RasterOptions{PageWidth: 4, PageHeight: 4, ColorMode: ColorCMYK, BitThreshold: 64}
	expected, err := EncodeRasterPage(context.Background(), flat, opts)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := sheet.Encode(context.Background(), opts)
	if err != nil || !reflect.DeepEqual(actual, expected) {
		t.Fatalf("XPL sheet differed from flat input: %v", err)
	}
}
