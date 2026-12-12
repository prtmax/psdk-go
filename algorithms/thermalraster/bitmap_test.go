package thermalraster

import (
	"encoding/hex"
	"image"
	"image/color"
	"testing"
)

func edgeFixture() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, 16, 13)).SubImage(image.Rect(1, 2, 14, 11)).(*image.Gray)
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			v := 40 + (x*19+y*23)%87
			if x == 0 || x == 12 || y == 0 || y == 8 || x == 9 && y > 3 {
				v = 225
			}
			img.SetGray(x+1, y+2, color.Gray{Y: byte(v)})
		}
	}
	return img
}

func TestEdgeBitmapMatchesReferenceKernels(t *testing.T) {
	// These opaque gray fixtures produce the same pixels in Dart Pbita and
	// Rust convert_to_bitmap. Width 13 also exercises scanline padding.
	golden := [5][3]string{
		{"00005de07ff07fa07fb07fa03f9076b00000", "00005de057507fb05ea07fb03a806b300000", "00005de057507ad05f305aa06d9077300000"},
		{"00006ef03fe07fd07f307fa03fa07bb00000", "00006ef03bc07f707f305fa07d9067300000", "00006ef03bc073705f304da07d9073b00000"},
		{"00006ee03ff07fb07fa07fb03f8077300000", "00006ee035d07f505fb07e903ba06b300000", "00006ee035d077505eb05d906ba076300000"},
		{"00005de07ff07fa07fb07fa03fa076b00000", "00005de056a07fb05ea07fb03a906b300000", "00005de056a077b05ea05ab06d9076b00000"},
		{"00006ef07fe07fb07fb07f903fa07b300000", "00006ef05bc07f307f303fa07b9056300000", "00006ef05bc077305eb04da07b106bb00000"},
	}
	img := edgeFixture()
	for m, values := range golden {
		for d, want := range values {
			opts := Options{Threshold: 128, Processing: Processing{EdgeMode: EdgeMode(m + 1), EdgeDepth: EdgeDepth(d)}}
			raw, err := AppendBitmap(nil, img, opts)
			if got := hex.EncodeToString(raw); err != nil || got != want {
				t.Fatalf("mode=%d depth=%d: got %s (%v), want %s", m, d, got, err, want)
			}
			opts.Reverse, opts.WhiteBit = true, true
			reversed, err := AppendBitmap(nil, img, opts)
			if err != nil || len(raw) != len(reversed) {
				t.Fatalf("reverse + white polarity: %v", err)
			}
			for i, b := range reversed {
				padding := byte(0)
				if i%2 != 0 {
					padding = 7
				}
				if b != raw[i]|padding {
					t.Fatalf("polarity or reversal changed padding/edge at %d", i)
				}
			}
		}
	}
}

func TestBitmapSmoothingThresholdAndAlpha(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 3, 1))
	img.Pix[0], img.Pix[2] = 255, 255
	for _, tc := range []struct {
		threshold, weight int
		want              byte
	}{{128, 0, 0x40}, {128, 1, 0}, {128, -1, 0x40}, {-1, 1, 0}, {300, 1, 0xe0}} {
		got, err := AppendBitmap([]byte{9}, img, Options{Threshold: tc.threshold, Processing: Processing{SmoothWeight: tc.weight}})
		if err != nil || len(got) != 2 || got[0] != 9 || got[1] != tc.want {
			t.Fatalf("smooth %+v: %x, %v", tc, got, err)
		}
	}
	transparent := image.NewNRGBA(image.Rect(0, 0, 4, 1))
	copy(transparent.Pix, []byte{0, 0, 0, 0, 0, 0, 0, 127, 0, 0, 0, 128, 0, 255, 0, 255})
	got, err := AppendBitmap(nil, transparent, Options{Threshold: 128})
	if err != nil || len(got) != 1 || got[0] != 0x30 {
		t.Fatalf("alpha/strict threshold/RGB mean: %x, %v", got, err)
	}
}

func TestBlackDistancesMatchBruteForce(t *testing.T) {
	const w, h = 19, 11
	mask := make([]byte, w*h)
	for i := range mask {
		if i%51 != 17 && i%37 != 8 {
			mask[i] = 4
		}
	}
	got := append([]byte(nil), mask...)
	blackDistances(got, w, h)
	delta := func(a, b int) int { return max(a-b, b-a) }
	for i := range got {
		want := 4
		for j, p := range mask {
			if p == 0 {
				want = min(want, max(delta(i%w, j%w), delta(i/w, j/w)))
			}
		}
		if int(got[i]) != want {
			t.Fatalf("distance index %d: got %d, want %d", i, got[i], want)
		}
	}
}

func BenchmarkThermalBitmap(b *testing.B) {
	img := image.NewNRGBA(image.Rect(0, 0, 832, 2000))
	for i := 0; i < len(img.Pix); i += 4 {
		v := byte((i / 77) % 256)
		copy(img.Pix[i:i+4], []byte{v, v, v, 255})
	}
	for _, tc := range []struct {
		name string
		proc Processing
	}{{"threshold", Processing{}}, {"edge", Processing{SmoothWeight: 5, EdgeMode: EdgeFloyd, EdgeDepth: EdgeNormal}}} {
		b.Run(tc.name, func(b *testing.B) {
			dst := make([]byte, 0, 832/8*2000)
			b.ReportAllocs()
			b.SetBytes(int64(len(img.Pix)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := AppendBitmap(dst, img, Options{Threshold: 128, Processing: tc.proc}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
