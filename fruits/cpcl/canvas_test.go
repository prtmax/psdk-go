package cpcl

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"hash/fnv"
	"image"
	"io"
	"strings"
	"testing"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/args"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func TestTextCanvasBuiltinMatchesRustPixels(t *testing.T) {
	for _, c := range []struct {
		text    string
		rotate  types.Rotation
		bold    bool
		opacity uint8
		size    image.Point
		want    uint64
	}{
		{"Hi", types.Rotation0, false, 255, image.Pt(26, 18), 0xb13249276b0e0815},
		{"A9 ?", types.Rotation90, true, 137, image.Pt(18, 50), 0x40f32b2026b9b695},
		{"CPCL", types.Rotation180, true, 255, image.Pt(50, 18), 0xffdc4a41f8952555},
		{"t42", types.Rotation270, false, 96, image.Pt(18, 38), 0xbfe835c0cc0d4365},
	} {
		img, err := RenderTextCanvas(c.text, TextCanvasOptions{Font: types.TSS16, Rotation: c.rotate, Bold: c.bold, Opacity: &c.opacity})
		if err != nil {
			t.Fatal(err)
		}
		hash := fnv.New64a()
		hash.Write(img.Pix)
		if got := hash.Sum64(); got != c.want || img.Bounds().Size() != c.size {
			t.Errorf("%s rotation %s: got %v %016x, want %v %016x", c.text, c.rotate, img.Bounds().Size(), got, c.size, c.want)
		}
	}
}

func TestCanvasBinaryAndPNGPathsProduceSameFrame(t *testing.T) {
	textOpts := TextCanvasOptions{Font: types.TSS16}
	rasterOpts := CanvasRasterOptions{X: 17, Y: 2}
	var png bytes.Buffer
	if err := WriteTextCanvasPNG(&png, "Hi", textOpts); err != nil {
		t.Fatal(err)
	}
	fromImage, err := AppendCanvasImage(nil, png.Bytes(), rasterOpts)
	if err != nil || !bytes.HasPrefix(fromImage, []byte("CG 4 18 17 2 ")) {
		t.Fatalf("bad CPCL PNG conversion: %q, %v", fromImage, err)
	}
	b := &BasicCPCL{commander: command.MakeCommander()}
	if err := b.TextCanvas("Hi", textOpts, rasterOpts); err != nil || !bytes.Equal(b.Binary(), fromImage) {
		t.Fatalf("direct text and PNG produced different wire bytes: %v", err)
	}
	rasterOpts.Compress = true
	compressed, err := AppendCanvasImage(nil, png.Bytes(), rasterOpts)
	const header = "ZG 4 18 2 2 "
	if err != nil || !bytes.HasPrefix(compressed, []byte(header)) || !bytes.HasSuffix(compressed, []byte("\r\n")) {
		t.Fatalf("bad compressed CPCL image: %q, %v", compressed, err)
	}
	n, payload, ok := bytes.Cut(compressed[len(header):len(compressed)-2], []byte{' '})
	if !ok || string(n) != fmt.Sprint(len(payload)) || !bytes.HasPrefix(payload, []byte{0x28, 0x91}) {
		t.Fatalf("bad compressed payload length or ZLIB window: %q %x", n, payload)
	}
	z, err := zlib.NewReader(bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(z)
	_ = z.Close()
	if err != nil || !bytes.Equal(decoded, fromImage[len("CG 4 18 17 2 "):len(fromImage)-2]) {
		t.Fatalf("compressed image pixels differ: %v", err)
	}
	if p, err := AppendCanvasImage([]byte("prefix"), []byte("not an image"), rasterOpts); err == nil || string(p) != "prefix" {
		t.Fatalf("invalid image wrote partial command: %q, %v", p, err)
	}
}

func TestCanvasCustomFontAndOpacity(t *testing.T) {
	face, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	black := func(img *image.NRGBA) (count int) {
		for i := 0; i < len(img.Pix); i += 4 {
			if img.Pix[i] == 0 {
				count++
			}
			if img.Pix[i] != img.Pix[i+1] || img.Pix[i] != img.Pix[i+2] || img.Pix[i+3] != 255 {
				t.Fatal("dithered RGB and alpha disagree")
			}
		}
		return count
	}
	opacity := uint8(153)
	opts := TextCanvasOptions{Font: types.TSS32, Typeface: face, Opacity: &opacity, Dither: true}
	img, err := RenderTextCanvas("Label\r\nA7", opts)
	if err != nil || black(img) == 0 {
		t.Fatalf("font did not render: %v", err)
	}
	rotated, err := RenderTextCanvas("Label\r\nA7", TextCanvasOptions{Font: types.TSS32, Typeface: face, Rotation: types.Rotation90, Dither: true})
	if err != nil || rotated.Bounds().Dx() != img.Bounds().Dy() || rotated.Bounds().Dy() != img.Bounds().Dx() {
		t.Fatalf("wrong OpenType rotated size: %v", err)
	}
	opacity = 0
	transparent, err := RenderTextCanvas("Label", opts)
	if err != nil || black(transparent) != 0 {
		t.Fatalf("fully transparent text produced ink: %v", err)
	}
	if _, err := RenderTextCanvas("\U0010ffff", opts); err == nil || !strings.Contains(err.Error(), "glyphs") {
		t.Fatalf("missing glyph was not detected: %v", err)
	}
}

func TestCPCLWatermarkDialects(t *testing.T) {
	b := &BasicCPCL{commander: command.MakeCommander()}
	b.WaterMark(args.NewCWaterMark().SetValue(128)).WatermarkDensity(-8)
	if got := string(b.Binary()); got != "WAT 9 128\r\nWAT -8\r\n" {
		t.Fatalf("wrong watermark commands: %q", got)
	}
}
