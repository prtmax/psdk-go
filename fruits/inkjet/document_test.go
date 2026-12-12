package inkjet

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

func TestWriteRasterDocumentOrderCopiesAndCache(t *testing.T) {
	ctx := context.Background()
	pages := make([]*image.NRGBA, 3)
	for i := range pages {
		pages[i] = image.NewNRGBA(image.Rect(0, 0, 2, 1))
		for x := 0; x < 2; x++ {
			pages[i].SetNRGBA(x, 0, []color.NRGBA{{A: 255}, {R: 255, A: 255}, {G: 255, A: 255}}[i])
		}
	}
	job := XPLJob{Quality: QualityStandard, Resolution: Resolution{150, 150}, ColorMode: ColorCMYK, Copies: 2}
	layout := colorcore.CanvasOptions{PaperWidthMM: 4, PaperHeightMM: 4, DPIX: 150, DPIY: 150, NUp: 2, Borderless: true}
	raster := RasterOptions{BitThreshold: 64, ColorMode: ColorCMYK}
	var expectedPages [2]XPLPage
	for i, group := range [][]*image.NRGBA{pages[:2], pages[2:]} {
		sheet, err := PrepareRasterSheet(group, layout)
		if err != nil {
			t.Fatal(err)
		}
		expectedPages[i], err = sheet.Encode(ctx, raster)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, collate := range []bool{false, true} {
		wireJob := job
		wireJob.PageCount = 2
		if collate {
			wireJob.PageCount, wireJob.Copies = 4, 1
		}
		var want bytes.Buffer
		if err := WriteXPL(ctx, &want, wireJob, func(_ context.Context, i uint32) (XPLPage, error) {
			return expectedPages[1-i%2], nil
		}); err != nil {
			t.Fatal(err)
		}
		for _, budget := range []int{0, 1, 1 << 20} {
			var got bytes.Buffer
			if err := WriteRasterDocument(ctx, &got, job, pages, RasterDocumentOptions{Layout: layout, Raster: raster, Reverse: true, Collate: collate, CacheBytes: budget}); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want.Bytes(), got.Bytes()) {
				t.Fatalf("XPL stream mismatch: collate=%t cache=%d", collate, budget)
			}
		}
	}
}
