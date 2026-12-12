package args

import "testing"

func TestImageWireFormatMatchesJavaPOS(t *testing.T) {
	bitmap := NewPImageAdvanced().SetSize(9, 1).SetMode(2).SetImageData([]byte{0x80, 0x00})
	const normal = "\x1d\x76\x30\x02\x02\x00\x01\x00\x80\x00"
	if got := bitmap.Clause().String(); got != normal {
		t.Fatalf("normal: got %x; want %x", got, normal)
	}
	bitmap.SetReverse(true)
	const reverse = "\x1d\x76\x30\x02\x02\x00\x01\x00\x7f\xff"
	if got := bitmap.Clause().String(); got != reverse {
		t.Fatalf("reverse: got %x; want %x", got, reverse)
	}
	bitmap.SetReverse(false).SetCompress(true).SetImageData([]byte{0x78, 0x9c, 0xaa, 0xbb})
	const compressed = "\x1f\x00\x00\x02\x00\x01\x00\x00\x00\x02\xaa\xbb"
	if got := bitmap.Clause().String(); got != compressed {
		t.Fatalf("compressed: got %x; want %x", got, compressed)
	}
}
