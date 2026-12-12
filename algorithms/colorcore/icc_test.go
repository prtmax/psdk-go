package colorcore

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"image"
	"math"
	"testing"
)

type iccTestTag struct {
	name string
	data []byte
}

func iccFixture(major byte, class, pcs string, tags ...iccTestTag) []byte {
	b := make([]byte, 132+12*len(tags))
	b[8] = major
	copy(b[12:], class)
	copy(b[16:], "RGB "+pcs)
	copy(b[36:], "acsp")
	put := binary.BigEndian
	put.PutUint32(b[128:], uint32(len(tags)))
	for i, t := range tags {
		e := b[132+12*i:]
		copy(e, t.name)
		put.PutUint32(e[4:], uint32(len(b)))
		put.PutUint32(e[8:], uint32(len(t.data)))
		b = append(b, t.data...)
		b = append(b, make([]byte, -len(b)&3)...)
	}
	put.PutUint32(b, uint32(len(b)))
	return b
}

func iccMatrixFixture(wide bool) []byte {
	primaries := [3][3]uint32{{0x6f9d, 0x38f5, 0x0390}, {0x6299, 0xb785, 0x18da}, {0x24a0, 0x0f86, 0xb6c3}}
	gamma := uint16(563)
	if wide {
		primaries = [3][3]uint32{{0x9c18, 0x4fa4, 0x04fc}, {0x348d, 0xa02c, 0x0f95}, {0x2631, 0x1030, 0xbe9c}}
		gamma = 461
	}
	var tags []iccTestTag
	trc := make([]byte, 14)
	copy(trc, "curv")
	binary.BigEndian.PutUint32(trc[8:], 1)
	binary.BigEndian.PutUint16(trc[12:], gamma)
	for i, name := range []string{"r", "g", "b"} {
		b := make([]byte, 20)
		copy(b, "XYZ ")
		for j, v := range primaries[i] {
			binary.BigEndian.PutUint32(b[8+j*4:], v)
		}
		tags = append(tags, iccTestTag{name + "XYZ", b}, iccTestTag{name + "TRC", trc})
	}
	return iccFixture(2, "mntr", "XYZ ", tags...)
}

const iccInputHex = "ff0000ff00ff00010000ff00ffffffff7f7f7f80000000ff1b35acc0fec86a04"

func iccHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

func TestICCMatrixCrossLanguage(t *testing.T) {
	srgb, wide := iccMatrixFixture(false), iccMatrixFixture(true)
	for _, tc := range []struct {
		name     string
		src, dst []byte
		want     string
	}{
		{"identity", srgb, srgb, iccInputHex},
		{"built-in", nil, srgb, "ff0001ff00ff00010000ff00ffffffff7e7e7e80000000ff2138aac0fec76a04"},
		{"wide", srgb, wide, "d40100ff7fff2b010100f900ffffffff6d6d6d80000000ff18259ac0edbe5d04"},
		{"built-in-wide", nil, wide, "d40100ff7fff2b010100f900ffffffff6c6c6c80000000ff1b2899c0edbc5d04"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Golden pixels from the Dart pure ICC engine with the same primaries
			// as SyntheticFixtures and eight straight-alpha RGBA samples.
			for i := ICCPerceptual; i <= ICCAbsoluteColorimetric; i++ {
				tr, err := NewICCTransform(tc.src, tc.dst, i)
				if err != nil {
					t.Fatal(err)
				}
				input := iccHex(iccInputHex)
				src := &image.NRGBA{Pix: input, Stride: 16, Rect: image.Rect(10, 30, 14, 32)}
				work := image.NewNRGBA(image.Rect(40, 50, 46, 54))
				dst := work.SubImage(image.Rect(41, 51, 45, 53)).(*image.NRGBA)
				if err := tr.ApplyNRGBA(dst, src); err != nil {
					t.Fatal(err)
				}
				want := iccHex(tc.want)
				if !bytes.Equal(dst.Pix[:16], want[:16]) || !bytes.Equal(dst.Pix[dst.Stride:][:16], want[16:]) {
					t.Fatalf("intent %d: got %x%x, want %x", i, dst.Pix[:16], dst.Pix[dst.Stride:][:16], want)
				}
			}
		})
	}
}

func iccCLUTFixture(kind string) []byte {
	point := func(i int) byte {
		corner, ch := i/3, i%3
		v := corner*17 + ch*8 + (corner>>ch&1)*109
		if corner == 7 && ch == 0 {
			v += 20
		}
		return byte(v)
	}
	put := binary.BigEndian
	switch kind {
	case "mAB ", "mBA ":
		b := make([]byte, 32+20+2*24+36)
		copy(b, kind)
		b[8], b[9] = 3, 3
		put.PutUint32(b[12:], 32+20+2*24)
		put.PutUint32(b[24:], 32)
		b[32], b[33], b[34], b[48] = 2, 2, 2, 2
		for i := 0; i < 24; i++ {
			put.PutUint16(b[52+2*i:], uint16(point(i))*257)
		}
		for i := 0; i < 3; i++ {
			copy(b[100+12*i:], "curv")
		}
		return b
	case "mft1":
		b := make([]byte, 48+6*256+24)
		copy(b, kind)
		b[8], b[9], b[10] = 3, 3, 2
		for i := 0; i < 3; i++ {
			put.PutUint32(b[12+16*i:], 65536)
			for j := 0; j < 256; j++ {
				b[48+256*i+j], b[48+3*256+24+256*i+j] = byte(j), byte(j)
			}
		}
		for i := 0; i < 24; i++ {
			b[48+3*256+i] = point(i)
		}
		return b
	default:
		b := make([]byte, 52+12+48+12)
		copy(b, "mft2")
		b[8], b[9], b[10] = 3, 3, 2
		put.PutUint16(b[48:], 2)
		put.PutUint16(b[50:], 2)
		for i := 0; i < 3; i++ {
			put.PutUint32(b[12+16*i:], 65536)
			put.PutUint16(b[54+4*i:], 65535)
			put.PutUint16(b[114+4*i:], 65535)
		}
		for i := 0; i < 24; i++ {
			put.PutUint16(b[64+2*i:], uint16(point(i))*257)
		}
		return b
	}
}

func TestICCLUTOrderAndInterpolation(t *testing.T) {
	for _, kind := range []string{"mft1", "mft2", "mAB ", "mBA "} {
		lut, err := parseICCPipeline(iccCLUTFixture(kind), false, false)
		if err != nil {
			t.Fatal(err)
		}
		got := lut.evaluate(iccVector{0.75, 0.5, 0.25})
		want := iccVector{104.5 / 255, 134.75 / 255, 170.0 / 255}
		for i := range got {
			if math.Abs(got[i]-want[i]) > 1e-9 {
				t.Fatalf("%s tetrahedral got %v, want %v", kind, got, want)
			}
		}
		lut.tri = true
		got = lut.evaluate(iccVector{0.75, 0.5, 0.25})
		if math.Abs(got[0]-101.375/255) > 1e-9 {
			t.Fatalf("%s trilinear got %v", kind, got)
		}
	}
}

func TestICCLUTCrossLanguage(t *testing.T) {
	// Generated by Dart's pure ICC engine using the same 2x2x2 profiles.
	for _, tc := range []struct {
		kind, pcs string
		want      [4]string
	}{
		{"mft1", "XYZ ", [4]string{
			"14273bff21493f0134182400ffffffff18202880000810ff17111bc02f4f5804",
			"14273aff20493f0133172400ffffffff17202780000810ff17111ac02f4e5804",
			"14273bff21493f0134182400ffffffff18202880000810ff17111bc02f4f5804",
			"14273aff20493f01331724006e777dff17202780000810ff17111ac02f4e5804",
		}},
		{"mft2", "Lab ", [4]string{
			"a7ae99ffab6dbf01378a6100ffffffff777c8880525a2fff47765bc0ac9bc304",
			"a9af99ffac6dbf01368b5f00ffffffff777c878050582aff467659c0ac9cc304",
			"a7ae99ffab6dbf01378a6100ffffffff777c8880525a2fff47765bc0ac9bc304",
			"a9af99ffac6dbf01368b5f00999cdaff777c878050582aff467659c0ac9cc304",
		}},
		{"mBA ", "Lab ", [4]string{
			"a8af99ffac6dc001378b6100ffffffff777d8880535a2fff48775bc0ac9cc404",
			"a9af99ffac6dc001368b6000ffffffff777d888050582aff46765ac0ac9cc404",
			"a8af99ffac6dc001378b6100ffffffff777d8880535a2fff48775bc0ac9cc404",
			"a9af99ffac6dc001368b6000999cdbff777d888050582aff46765ac0ac9cc404",
		}},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			for i, want := range tc.want {
				b := iccFixture(4, "prtr", tc.pcs, iccTestTag{"B2A0", iccCLUTFixture(tc.kind)})
				tr, err := NewICCTransform(nil, b, ICCIntent(i))
				if err != nil {
					t.Fatal(err)
				}
				clear(b) // Parsed LUTs must remain valid after the caller releases the bytes.
				out := &image.NRGBA{Pix: iccHex(iccInputHex), Stride: 16, Rect: image.Rect(0, 0, 4, 2)}
				if err := tr.ApplyNRGBA(out, out); err != nil {
					t.Fatal(err)
				}
				if got := hex.EncodeToString(out.Pix); got != want {
					t.Fatalf("intent %d: got %s, want %s", i, got, want)
				}
			}
		})
	}
}

func TestICCRejectsUndeclaredTagAndMalformedRaster(t *testing.T) {
	dst := iccMatrixFixture(false)
	transform, err := NewICCTransform(nil, dst, ICCPerceptual)
	if err != nil {
		t.Fatal(err)
	}
	bad := &image.NRGBA{Pix: make([]byte, 5), Rect: image.Rect(0, 0, 1, 2), Stride: 4}
	if transform.ApplyNRGBA(bad, bad) == nil {
		t.Fatal("accepted truncated raster")
	}
	binary.BigEndian.PutUint32(dst, uint32(len(dst)-8))
	if _, err := NewICCTransform(nil, dst, ICCPerceptual); err == nil {
		t.Fatal("accepted tag outside declared profile")
	}
}

func FuzzICCProfile(f *testing.F) {
	f.Add(iccMatrixFixture(false))
	for _, kind := range []string{"mft1", "mft2", "mBA "} {
		f.Add(iccFixture(4, "prtr", "XYZ ", iccTestTag{"B2A0", iccCLUTFixture(kind)}))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if tr, err := NewICCTransform(nil, data, ICCPerceptual); err == nil {
			tr.RGB8(0, 0, 0)
			tr.RGB8(27, 127, 172)
			tr.RGB8(255, 255, 255)
		}
	})
}
