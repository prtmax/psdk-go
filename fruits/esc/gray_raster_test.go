package esc

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"image"
	"image/color"
	"io"
	"testing"
)

func TestGrayRasterMatchesDart(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 12, 10)).SubImage(image.Rect(3, 4, 10, 8)).(*image.NRGBA)
	for y := 0; y < 4; y++ {
		for x := 0; x < 7; x++ {
			i := y*7 + x
			img.SetNRGBA(3+x, 4+y, color.NRGBA{R: byte(17*i + 5), G: byte(29*i + 17), B: byte(9*i + 45), A: 255})
		}
	}
	want, _ := hex.DecodeString("edba976043b986504764ca9086554ca0") // Dart Pbita gray fixture.
	for _, compressed := range []bool{false, true} {
		buf := bytes.Repeat([]byte{0xff}, 48)
		got, err := AppendGrayRaster(buf[:1], img, GrayRasterOptions{Compress: compressed})
		if err != nil || len(got) < 9 || string(got[:9]) != "\xff\x1d\x76\x30\x00\x07\x00\x04\x00" {
			t.Fatalf("wrong grayscale command: %x, %v", got, err)
		}
		got = got[9:]
		if compressed {
			if len(got) < 2 || string(got[:2]) != "\x28\x91" {
				t.Fatalf("wrong compression window: %x", got)
			}
			r, err := zlib.NewReader(bytes.NewReader(got))
			if err != nil {
				t.Fatal(err)
			}
			got, err = io.ReadAll(r)
			_ = r.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("grayscale pixels: got %x, want %x", got, want)
		}
	}
}

func TestGrayRasterAlphaAndReverse(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	img.SetNRGBA(0, 0, color.NRGBA{A: 255})
	img.SetNRGBA(2, 0, color.NRGBA{A: 255})
	for _, tc := range []struct {
		reverse bool
		want    string
	}{{false, "\xf0\xf0"}, {true, "\x0f\x00"}} {
		got, err := AppendGrayRaster(nil, img, GrayRasterOptions{Reverse: tc.reverse})
		if err != nil || len(got) != 10 || string(got[8:]) != tc.want {
			t.Fatalf("reverse %t: got %x, %v", tc.reverse, got, err)
		}
	}
}
