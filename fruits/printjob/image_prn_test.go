package printjob

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"strings"
	"testing"

	"github.com/prtmax/psdk-go/fruits/inkjet"
	"github.com/prtmax/psdk-go/fruits/rgb"
)

func TestImagePRNThermalEncodersPreserveFrames(t *testing.T) {
	img := image.NewGray(image.Rect(2, 3, 11, 7))
	opts := RasterOptions{Threshold: 190, Layout: RasterLayout{Paper: Paper{WidthDots: 40, HeightDots: 20, DPI: 200}}}
	for _, protocol := range [...]Protocol{ESC, POS, CPCL, TSPL} {
		if !protocol.SupportsImagePRN() || !protocol.SupportsNativeQR() {
			t.Fatalf("%s did not report its print capabilities", protocol)
		}
		p, err := EncodeImagePRN(context.Background(), protocol, img, ImagePRNOptions{Thermal: opts})
		want, refErr := EncodeRasterWithOptions(protocol, img, opts)
		if err != nil || refErr != nil || !bytes.Equal(p, want) {
			t.Fatalf("%s: got %x (%v), original %x (%v)", protocol, p, err, want, refErr)
		}
	}
}

func TestImagePRNEncodesRGBBitmapAndPrintTrailer(t *testing.T) {
	img := image.NewNRGBA(image.Rect(4, 5, 6, 7))
	img.SetNRGBA(5, 5, color.NRGBA{R: 151, G: 32, B: 16, A: 127})
	for _, tc := range []struct {
		mode rgb.ImageMode
		name string
	}{{rgb.PNG, "png"}, {rgb.JPEG, "jpeg"}, {rgb.BMP, "bmp"}} {
		t.Run(tc.name, func(t *testing.T) {
			opts := rgb.RasterJobOptions{PrintJobOptions: rgb.PrintJobOptions{
				PaperWidthMM: 40, PaperHeightMM: 20, Copies: 1,
				Bitmap: rgb.ImageOptions{Mode: tc.mode, Quality: rgb.Detailed},
			}, JPEGQuality: 95}
			p, err := EncodeImagePRN(context.Background(), RGB, img, ImagePRNOptions{RGB: &opts})
			if err != nil {
				t.Fatal(err)
			}
			const start = "SIZE 40 mm,20 mm\r\nCLS\r\nBITMAP 0,0,2,2,1,"
			const end = "\r\n\r\nPRINT 1,1\r\n"
			prefix := start + strconv.Itoa(int(tc.mode)) + ","
			if !bytes.HasPrefix(p, []byte(prefix)) {
				t.Fatalf("invalid RGB header %q", p)
			}
			nstr, data, ok := strings.Cut(string(p[len(prefix):]), ",")
			n, err := strconv.Atoi(nstr)
			if !ok || err != nil || n < 1 || n > len(data) || data[n:] != end {
				t.Fatalf("invalid RGB bitmap length %q or trailer (%v)", nstr, err)
			}
			decoded, mode, err := image.Decode(strings.NewReader(data[:n]))
			if err != nil || mode != tc.name || decoded.Bounds().Size() != img.Bounds().Size() {
				t.Fatalf("invalid embedded %s bitmap: %s, %v", tc.name, mode, err)
			}
			if tc.mode == rgb.PNG {
				if got := color.NRGBAModel.Convert(decoded.At(1, 0)); got != img.NRGBAAt(5, 5) {
					t.Fatalf("PNG pixel got %v, want %v", got, img.NRGBAAt(5, 5))
				}
			}
			legacy, err := rgb.AppendPrintJob(nil, []byte(data[:n]), opts.PrintJobOptions)
			if err != nil || !bytes.Equal(legacy, p) {
				t.Fatalf("RGB PRN differs from the byte-oriented encoder: %v", err)
			}
		})
	}
}

func TestImagePRNXPLMatchesDirectRasterAndJobFraming(t *testing.T) {
	img := image.NewRGBA(image.Rect(6, 9, 15, 330))
	img.Set(6, 9, color.NRGBA{R: 16, G: 24, B: 30, A: 128})
	img.Set(14, 329, color.RGBA{R: 255, A: 255})
	nrgba := image.NewNRGBA(img.Bounds())
	draw.Draw(nrgba, nrgba.Bounds(), img, img.Bounds().Min, draw.Src)
	opts := XPLImageOptions{Job: inkjet.XPLJob{
		Quality: inkjet.QualityDraft, Resolution: inkjet.Resolution{X: 300, Y: 600},
		Copies: 1, ColorMode: inkjet.ColorCMYK, Metadata: inkjet.ReferenceJobMetadata(),
	}, Raster: inkjet.RasterOptions{PageWidth: 30, PageHeight: 350, PaperCode: 3, BitThreshold: 128}}
	ctx := context.Background()
	got, err := EncodeImagePRN(ctx, XPL, img, ImagePRNOptions{XPL: &opts})
	if err != nil {
		t.Fatal(err)
	}
	job := opts.Job
	job.PageCount = 1
	var want bytes.Buffer
	err = inkjet.WriteXPL(ctx, &want, job, func(ctx context.Context, _ uint32) (inkjet.XPLPage, error) {
		return inkjet.EncodeRasterPage(ctx, nrgba, opts.Raster)
	})
	if err != nil || !bytes.Equal(want.Bytes(), got) || !bytes.HasSuffix(got, []byte(inkjet.XPLJobEnd)) {
		t.Fatalf("XPL output length = %d; direct = %d; %v", len(got), want.Len(), err)
	}
}

func TestImagePRNRejectsMissingWrongOrLiveProtocolOptions(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 10, 11))
	for _, protocol := range []Protocol{RGB, XPL, "sublimation", "wifi", "emapi", "esc-pos", ""} {
		if protocol.SupportsNativeQR() || protocol.SupportsImagePRN() != (protocol == XPL || protocol == RGB) {
			t.Errorf("unexpected capabilities for %q", protocol)
		}
		if p, err := EncodeImagePRN(context.Background(), protocol, img, ImagePRNOptions{}); err == nil || p != nil {
			t.Errorf("unexpected job from %q without options: %x, %v", protocol, p, err)
		}
	}
	xpl := &XPLImageOptions{Job: inkjet.XPLJob{PageCount: 2}, Raster: inkjet.RasterOptions{PageWidth: 10, PageHeight: 11}}
	if p, err := EncodeImagePRN(context.Background(), XPL, img, ImagePRNOptions{XPL: xpl}); err == nil || p != nil {
		t.Error("accepted multiple pages in a single-image job")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if p, err := EncodeImagePRN(ctx, ESC, img, ImagePRNOptions{}); !errors.Is(err, context.Canceled) || p != nil {
		t.Fatalf("canceled PRN = %x, %v", p, err)
	}
}
