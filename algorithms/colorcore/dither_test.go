package colorcore

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestVendorRGBLUTGoldenVector(t *testing.T) {
	const w, h, c = 7, 3, 3
	var src [w * h * c]byte
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for k := 0; k < c; k++ {
				src[(y*w+x)*c+k] = byte(x*37 + y*19 + k*61)
			}
		}
	}
	const want = "0000ff00ffffffffff0000ffffff00ffffffffff0000ff000000ff00ffffffff" +
		"ffffff00000000ff00ff00ffffff00ffffff0000ff00ffff00ff00ff00ff00"
	if err := Dither(src[:], w, h, c, DitherOptions{Algorithm: VendorRGBLUT}); err != nil || hex.EncodeToString(src[:]) != want {
		t.Fatalf("vendor vector: %x (%v)", src, err)
	}
}

func TestDitherStripsMatchFullRaster(t *testing.T) {
	const w, h = 11, 17
	for _, tc := range []struct {
		algorithm        DitherAlgorithm
		channels         int
		lookahead, carry bool
	}{
		{Threshold, 4, false, false}, {FloydSteinberg, 4, true, false}, {VendorRGBLUT, 3, true, false},
		{VendorMonoSerpentine, 1, false, true}, {BayerInkjet, 3, false, false}, {BayerSublimation, 4, false, false},
	} {
		opts := DitherOptions{Algorithm: tc.algorithm, Threshold: 111, RowOffset: 5}
		got := referenceNoise(w * h * tc.channels)
		want := bytes.Clone(got)
		if err := Dither(want, w, h, tc.channels, opts); err != nil {
			t.Fatal(err)
		}
		var carry []int32
		if tc.carry {
			carry = make([]int32, w)
		}
		stride := w * tc.channels
		for row := 0; row < h; {
			n := min(4, h-row)
			lookahead := tc.lookahead && row+n < h
			end := row + n
			if lookahead {
				end++
			}
			local := opts
			local.RowOffset += row
			if err := DitherStrip(got[row*stride:end*stride], w, n, tc.channels, lookahead, carry, local); err != nil {
				t.Fatal(err)
			}
			row += n
		}
		if !bytes.Equal(got, want) {
			t.Errorf("algorithm %d changed at strip boundary", tc.algorithm)
		}
		if tc.channels == 4 {
			input := referenceNoise(len(got))
			for i := 3; i < len(got); i += 4 {
				if got[i] != input[i] {
					t.Fatalf("algorithm %d changed alpha", tc.algorithm)
				}
			}
		}
	}
}

func TestTextLineEnhanceUsesOriginalEdges(t *testing.T) {
	buf := []byte{255, 0, 0x66, 255, 255, 0, 0x66, 255, 255, 0, 0x66, 255}
	if err := Dither(buf, 4, 3, 1, DitherOptions{Algorithm: TextLineEnhance, Threshold: 128}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, []byte{255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255}) {
		t.Fatalf("edges: %x", buf)
	}
}
