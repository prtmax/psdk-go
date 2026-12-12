package colorcore

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func referenceNoise(n int) []byte {
	out := make([]byte, n)
	seed := uint32(1)
	for i := range out {
		seed = 1664525*seed + 1013904223
		out[i] = byte(seed >> 24)
	}
	return out
}

func TestLZO1XReferenceStreams(t *testing.T) {
	block := referenceNoise(20000)
	for _, tc := range []struct {
		src    []byte
		length int
		wire   string
	}{
		{nil, 3, "110000"}, {[]byte{11}, 5, "120b110000"}, {[]byte{10, 20, 30}, 7, "140a141e110000"},
		{bytes.Repeat([]byte{0x7f}, 65), 9, "127f201f0000110000"},
		{[]byte{0, 255, 250, 250, 0, 255}, 10, "1700fffafa00ff110000"},
		{block, 20083, "b749cf8b56fdfb400ba7ee557f29317f346111c81ee6990bd2e578d6743bd144"},
		{append(bytes.Clone(block), block[:80]...), 20087, "3db697963d9ef6e57169d8bb0fb260cd707a0c8b81b9f464380a3de05e3332be"},
	} {
		got := AppendLZO1X([]byte("p"), tc.src)[1:]
		var wire string
		if tc.length < 40 {
			wire = fmt.Sprintf("%x", got)
		} else {
			wire = fmt.Sprintf("%x", sha256.Sum256(got))
		}
		if len(got) != tc.length || wire != tc.wire {
			t.Errorf("LZO input %d compressed to %d: %s", len(tc.src), len(got), wire)
		}
		out, err := AppendDecodedLZO1X([]byte("prefix"), got, len(tc.src))
		if err != nil || !bytes.Equal(out[6:], tc.src) || string(out[:6]) != "prefix" {
			t.Fatalf("LZO decode %d: %v", len(tc.src), err)
		}
	}
}

func TestLZO1XRejectsMalformedStreams(t *testing.T) {
	valid := AppendLZO1X(nil, []byte("hello"))
	for _, tc := range []struct {
		src []byte
		n   int
	}{
		{valid[:len(valid)-1], 5}, {append(bytes.Clone(valid), 0), 5}, {valid, 4}, {valid, 6}, {[]byte{0x11, 1, 0}, 0},
		{[]byte{0x40, 0, 0x11, 0, 0}, 3}, {[]byte{0x12, 0x61, 0x48, 0, 0x11, 0, 0}, 4},
	} {
		out, err := AppendDecodedLZO1X([]byte("prefix"), tc.src, tc.n)
		if err == nil || string(out) != "prefix" {
			t.Fatalf("accepted %x with size %d: %x (%v)", tc.src, tc.n, out, err)
		}
	}
}

func TestT82ReferenceStreams(t *testing.T) {
	band := referenceNoise(4 * 41)
	copy(band[8:12], band[4:8])
	clear(band[:4])
	for _, tc := range []struct {
		opt    T82Options
		length int
		sum    string
	}{
		{0, 185, "3458948d43f7232a9a29bcbaa018cf2e6b791e55c79d4a4e51254d902ebe2006"},
		{8, 182, "191072bc4eabe9974bb6f4952ad20414d1f353b82456864fa7e7e9589ade7d86"},
		{64, 186, "81bd1dc0ba03b29a70e7815620d13447515876a6bef80669f11f66506842d3d6"},
		{72, 183, "e06def2523ecc1d8b20a49a4d02ad80b3b9e8b0b014b7d0a583856fc7f1cd4ae"},
	} {
		got, err := AppendT82Band([]byte{0x55}, band, 32, 41, tc.opt)
		if err != nil || got[0] != 0x55 || len(got) != tc.length+1 || fmt.Sprintf("%x", sha256.Sum256(got[1:])) != tc.sum {
			t.Fatalf("options %d: got %x (%v)", tc.opt, got, err)
		}
		out, err := DecodeT82Band(got[1:], 32, 41, tc.opt, len(band))
		if err != nil || !bytes.Equal(out, band) {
			t.Fatalf("decode options %d: %v", tc.opt, err)
		}
	}
	for i, wire := range []string{"\xff\x02", "\xd5\x40\xff\x02"} {
		got, err := AppendT82Band(nil, []byte{byte(i) << 7}, 8, 1, T82DefaultOptions)
		if err != nil || string(got) != wire {
			t.Fatalf("vendor dot vector %d: %x (%v)", i, got, err)
		}
	}
}

func TestT82RejectsDimensionsAndTermination(t *testing.T) {
	for _, p := range [][]byte{{0xff}, {0xff, 1}, {0xff, 2, 0xff, 2}, {0xff, 3, 0}} {
		if out, err := DecodeT82Band(p, 8, 1, T82DefaultOptions, 1); err == nil || out != nil {
			t.Fatalf("accepted %x", p)
		}
	}
	if _, err := DecodeT82Band([]byte{0xff, 2}, 32, 8, T82DefaultOptions, 31); err == nil {
		t.Fatal("exceeded allocation limit")
	}
	if _, err := AppendT82Band(nil, []byte{0x80}, 7, 1, T82DefaultOptions); err == nil {
		t.Fatal("accepted unaligned width")
	}
}

func BenchmarkT82Band(b *testing.B) {
	const width, rows = 4960, 300
	src := referenceNoise(width * rows / 8)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	dst := make([]byte, 0, len(src)*2)
	for i := 0; i < b.N; i++ {
		out, err := AppendT82Band(dst[:0], src, width, rows, T82DefaultOptions)
		if err != nil {
			b.Fatal(err)
		}
		dst = out
	}
}

func BenchmarkLZOResinPlane(b *testing.B) {
	src := bytes.Repeat([]byte{0, 0, 0, 0xff, 0xff, 0xfa, 0xff, 0xff}, 1016*656/8)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	dst := make([]byte, 0, 8192)
	for i := 0; i < b.N; i++ {
		dst = AppendLZO1X(dst[:0], src)
	}
}

func FuzzLZO1XRoundTrip(f *testing.F) {
	f.Add([]byte(""))
	f.Add(bytes.Repeat([]byte{0x45}, 512))
	f.Add(referenceNoise(20000))
	f.Fuzz(func(t *testing.T, src []byte) {
		if len(src) > 65536 {
			t.Skip()
		}
		wire := AppendLZO1X(nil, src)
		got, err := AppendDecodedLZO1X(nil, wire, len(src))
		if err != nil || !bytes.Equal(got, src) {
			t.Fatalf("LZO round-trip failed: %v", err)
		}
	})
}

func FuzzDecodeLZO1X(f *testing.F) {
	f.Add([]byte{0x11, 0, 0}, uint16(0))
	f.Add([]byte{0x21, 0, 0, 0x11, 0, 0}, uint16(3))
	f.Fuzz(func(t *testing.T, src []byte, want uint16) {
		out, err := AppendDecodedLZO1X([]byte("prefix"), src, int(want))
		if err == nil && len(out) != len("prefix")+int(want) || !bytes.HasPrefix(out, []byte("prefix")) {
			t.Fatalf("wrong size or prefix after decode: %d (%v)", len(out), err)
		}
	})
}
