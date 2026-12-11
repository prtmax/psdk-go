package printjob

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/prtmax/psdk-go/algorithms/thermalraster"
)

func TestRasterWireFormats(t *testing.T) {
	bitmap := image.NewGray(image.Rect(2, 3, 3, 4))
	const raster = "\x1d\x76\x30\x00\x01\x00\x01\x00\x80"
	layout := RasterLayout{Paper: Paper{WidthDots: 200, HeightDots: 100, DPI: 200}, X: 1, Y: 2}
	for protocol, want := range map[Protocol]string{
		ESC:  "\x10\xff\xfe\x01" + raster + "\x10\xff\xfe\x45",
		POS:  raster,
		CPCL: "! 0 200 200 100 1\r\nPAGE-WIDTH 200\r\nCG 1 1 1 2 \x80\r\nPRINT\r\n",
		TSPL: "SIZE 25.400 mm,12.700 mm\r\nCLS\r\nBITMAP 1,2,1,1,0,\x7f\r\nPRINT 1,1\r\n",
	} {
		t.Run(string(protocol), func(t *testing.T) {
			got, err := EncodeRaster(protocol, bitmap, 190, layout)
			if err != nil || string(got) != want {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestRasterAlphaAndStride(t *testing.T) {
	bitmap := image.NewNRGBA(image.Rect(2, 4, 15, 7))
	bitmap.SetNRGBA(5, 5, color.NRGBA{A: 255})
	bitmap.SetNRGBA(6, 5, color.NRGBA{A: 63}) // 192 on a white background.
	bitmap.SetNRGBA(13, 5, color.NRGBA{A: 127})
	img := bitmap.SubImage(image.Rect(5, 5, 14, 6))
	if got := packRaster(img, 190, false); string(got) != "\x80\x80" {
		t.Fatalf("ink bits: %x", got)
	}
	if got := packRaster(img, 190, true); string(got) != "\x7f\x7f" {
		t.Fatalf("white bits: %x", got)
	}
}

func TestEncodeRasterRejectsOversizedJob(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 9, 2))
	layout := RasterLayout{Paper: Paper{WidthDots: 8, HeightDots: 2}}
	if got, err := EncodeRaster(CPCL, img, 190, layout); err == nil || got != nil {
		t.Fatalf("accepted raster wider than paper: %x, %v", got, err)
	}
}

func TestRasterProcessingPreservesProtocolPolarity(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 4, 1))
	copy(img.Pix, []byte{120, 120, 120, 255})
	opts := RasterOptions{Threshold: 128, Layout: RasterLayout{Paper: Paper{WidthDots: 16, HeightDots: 8, DPI: 200}},
		Processing: &thermalraster.Processing{EdgeMode: thermalraster.EdgeFloyd, EdgeDepth: thermalraster.EdgeDeep}}
	for _, c := range []struct {
		p      Protocol
		bitmap string
	}{
		{ESC, "\x1d\x76\x30\x00\x01\x00\x01\x00\xa0"},
		{POS, "\x1d\x76\x30\x00\x01\x00\x01\x00\xa0"},
		{CPCL, "CG 1 1 0 0 \xa0\r\n"},
		{TSPL, "BITMAP 0,0,1,1,0,\x5f\r\n"},
	} {
		got, err := EncodeRasterWithOptions(c.p, img, opts)
		if err != nil || !bytes.Contains(got, []byte(c.bitmap)) {
			t.Fatalf("%s raster: %x, %v", c.p, got, err)
		}
	}
	opts.Processing.EdgeMode = thermalraster.EdgeMode(255)
	if got, err := EncodeRasterWithOptions(ESC, img, opts); err == nil || got != nil {
		t.Fatal("invalid processing option emitted a job")
	}
}

func BenchmarkEncodeRaster(b *testing.B) {
	img := image.NewNRGBA(image.Rect(0, 0, 832, 2000))
	b.SetBytes(int64(len(img.Pix)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := EncodeRaster(ESC, img, 190, RasterLayout{}); err != nil {
			b.Fatal(err)
		}
	}
}
