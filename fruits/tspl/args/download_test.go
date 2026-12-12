package args

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

const downloadBMPHeader = "424d46000000000000003e000000280000000d000000020000000100010000000000080000000000000000000000020000000000000000000000ffffff00"

func downloadTestBMP(t *testing.T) []byte {
	t.Helper()
	b, err := hex.DecodeString(downloadBMPHeader + "f5f75a6b0a0d1122")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBitmapDownloadMatchesJavaAndJS(t *testing.T) {
	bmp := downloadTestBMP(t)
	original := bytes.Clone(bmp)
	t.Run("named", func(t *testing.T) {
		a := NewTDownloadBmp().SetFileName("test.BMP").SetImageData(bmp)
		out, err := a.AppendTo([]byte("keep"))
		const want = "6b656570444f574e4c4f414420462c22746573742e424d50222c37302c" + downloadBMPHeader + "f5f0ffff0a08ffff0d0a"
		if err != nil || hex.EncodeToString(out) != want || !bytes.Equal(a.Clause().AppendTo(nil), out[4:]) {
			t.Fatalf("named download: %x, %v", out, err)
		}
	})
	t.Run("flash binary", func(t *testing.T) {
		out, err := AppendFlashBitmap(nil, 3, bmp, FlashBitmapBinary)
		const want = "444f574e4c4f414420332c37302c" + downloadBMPHeader + "0a080000f5f000000d0a"
		if err != nil || hex.EncodeToString(out) != want {
			t.Fatalf("binary download: %x, %v", out, err)
		}
	})
	t.Run("flash decimal", func(t *testing.T) {
		out, err := AppendFlashBitmap(nil, 3, bmp, FlashBitmapDecimal)
		// The Java decimal variant casts the partial-byte complement too late:
		// it emits 2032 in place of the intended byte 240.
		const want = "DOWNLOAD 165,90,3,70,0,0,0,66,77,70,0,0,0,0,0,0,0,62,0,0,0,40,0,0,0,13,0,0,0,2,0,0,0,1,0,1,0,0,0,0,0,8,0,0,0,0,0,0,0,0,0,0,0,2,0,0,0,0,0,0,0,0,0,0,0,255,255,255,0,10,8,0,0,245,240,0,0,0,\r\n"
		if err != nil || string(out) != want {
			t.Fatalf("decimal download: %q, %v", out, err)
		}
	})
	if !bytes.Equal(bmp, original) {
		t.Fatal("download changed the source bitmap")
	}
}

func TestBitmapDownloadValidatesLayout(t *testing.T) {
	bmp := downloadTestBMP(t)
	for n := 0; n < len(bmp); n++ {
		out, err := AppendFlashBitmap([]byte("keep"), 0, bmp[:n], FlashBitmapBinary)
		if err == nil || string(out) != "keep" {
			t.Fatalf("accepted truncated BMP length %d", n)
		}
	}
	for _, mutate := range []func([]byte){
		func(p []byte) { p[0] = 0 },
		func(p []byte) { p[28] = 24 },
		func(p []byte) { p[30] = 1 },
		func(p []byte) { p[18] = 0 },
		func(p []byte) { p[22] = 3 },
		func(p []byte) { binary.LittleEndian.PutUint32(p[10:], 0xffffffff) },
		func(p []byte) { binary.LittleEndian.PutUint32(p[14:], 0xffffffff) },
	} {
		bad := bytes.Clone(bmp)
		mutate(bad)
		out, err := NewTDownloadBmp().SetFileName("a").SetImageData(bad).AppendTo([]byte("keep"))
		if err == nil || string(out) != "keep" {
			t.Fatalf("accepted invalid BMP %x", bad[:34])
		}
	}

	binary.LittleEndian.PutUint32(bmp[22:], 0xfffffffe) // top-down, two rows
	bmp[54], bmp[55], bmp[56] = 255, 255, 255
	bmp[58], bmp[59], bmp[60] = 0, 0, 0
	got, err := AppendFlashBitmap(nil, 0, bmp, FlashBitmapBinary)
	if err != nil || !bytes.Equal(got[len("DOWNLOAD 0,70,"):len(got)-2], bmp) {
		t.Fatalf("white-first top-down BMP: %x, %v", got, err)
	}
	for _, name := range []string{"", "file\r.bmp", "file\x00.bmp"} {
		if out, err := NewTDownloadBmp().SetFileName(name).SetImageData(bmp).AppendTo([]byte("keep")); err == nil || string(out) != "keep" {
			t.Fatalf("accepted invalid name %q", name)
		}
	}
	if _, err := AppendFlashBitmap(nil, 0, bmp, FlashBitmapFormat(255)); err == nil {
		t.Fatal("accepted unknown bitmap download format")
	}
}
