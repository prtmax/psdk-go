package inkjet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image"
	"slices"
	"testing"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

func TestRasterPageMatchesDartColorPipeline(t *testing.T) {
	const w, h = 9, 301
	// A nonzero-origin subimage exercises the difference between row bytes and stride.
	box := image.Rect(5, 3, 5+w, 3+h)
	base := image.NewNRGBA(image.Rect(0, 0, 16, box.Max.Y))
	raster := base.SubImage(box).(*image.NRGBA)
	for y := 0; y < h; y++ {
		for x := 0; x < w*4; x++ {
			i := y*w*4 + x
			raster.Pix[y*raster.Stride+x] = byte(i*47 + y*13)
		}
	}
	for _, tc := range []struct {
		mode   ColorMode
		dither colorcore.DitherAlgorithm
		hash   string
		dots   []uint32
	}{
		{Monochrome, colorcore.VendorMonoSerpentine, "ce91c06462adff5d7747831d8d4a5afca2b9e3e794e619dbce96ca2bb2e36706", []uint32{754, 3}},
		{ColorCMYK, colorcore.VendorRGBLUT, "bfd32d02b73e70e39d952e0e2c5503228f8804dd885898453d5c2746cdce3127", []uint32{83, 656, 640, 521, 0, 1, 1, 2}},
		{ColorMixedBlack, colorcore.VendorRGBLUT, "0e1cb1bd80d3800bdbda46f76d469414a02fe6653eafc6bd32a4047ddb26fc70", []uint32{739, 723, 604, 1, 1, 2}},
	} {
		p, err := EncodeRasterPage(context.Background(), raster, RasterOptions{PageWidth: w, PageHeight: h, ColorMode: tc.mode, Dither: colorcore.DitherOptions{Algorithm: tc.dither, Threshold: 128}, BitThreshold: 64})
		if err != nil {
			t.Fatal(err)
		}
		var dots []uint32
		hash := sha256.New()
		for _, band := range p.Bands {
			hash.Write(band.JBIG)
			dots = append(dots, band.DotCount)
		}
		if sum := fmt.Sprintf("%x", hash.Sum(nil)); sum != tc.hash || !slices.Equal(dots, tc.dots) {
			t.Errorf("mode %d: hash %s, dots %v", tc.mode, sum, dots)
		}
	}
}

func TestCoveragePageProducesVendorDotBand(t *testing.T) {
	p := CoveragePage{PaperCode: 3, PageWidth: 1, PageHeight: 1, CanvasWidth: 1, CanvasHeight: 1}
	p.Planes[ChannelK] = []byte{64}
	page, err := p.EncodePage(context.Background(), Monochrome, 64)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Bands) != 1 || page.AlignedWidth != 8 || page.Bands[0].DotCount != 1 || string(page.Bands[0].JBIG) != "\xd5\x40\xff\x02" {
		t.Fatalf("band: %+v", page)
	}
}

func TestCoveragePageBandGeometryAndChannelOrder(t *testing.T) {
	const width, height = 9, 601
	p := CoveragePage{PageWidth: width, PageHeight: height, CanvasWidth: width, CanvasHeight: height}
	for i := range p.Planes {
		p.Planes[i] = make([]byte, width*height)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			p.Planes[(y+x)%4][y*width+x] = 0xff
		}
	}
	page, err := p.EncodePage(context.Background(), ColorCMYK, 64)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Bands) != 12 || page.AlignedWidth != 16 || page.CanvasHeight != 601 {
		t.Fatalf("wrong geometry: %+v", page)
	}
	for i, band := range page.Bands {
		wantTop := i / 4 * 300
		rows := min(300, height-wantTop)
		if int(band.TopRow) != wantTop || int(band.Rows) != rows || int(band.Channel) != i%4 {
			t.Fatalf("band %d: %+v", i, band)
		}
		got, err := colorcore.DecodeT82Band(band.JBIG, 16, rows, colorcore.T82DefaultOptions, rows*2)
		if err != nil {
			t.Fatal(err)
		}
		want, dots, err := colorcore.AppendPackedPlane(nil, p.Planes[band.Channel][wantTop*width:(wantTop+rows)*width], width, rows, 64)
		if err != nil || !bytes.Equal(got, want) || int(band.DotCount) != dots {
			t.Fatalf("band %d dots or payload mismatch: %v", i, err)
		}
	}
	if _, err := p.EncodePage(context.Background(), Monochrome, 64); err == nil {
		t.Fatal("accepted extra coverage channels")
	}
}
