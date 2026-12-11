package pos

import "testing"

func TestNativeQRCodeMatchesJavaPOS(t *testing.T) {
	p := Generic(NewMockConnectedDevice("test"))
	// Java's PQRCode with version 2, level Q, and GB2312 bytes for "QR" + U+4E2D.
	if err := p.NativeQRCode(2, 2, "QR\xd6\xd0"); err != nil {
		t.Fatal(err)
	}
	const want = "\x1d\x6c\x02\x02\x04\x00QR\xd6\xd0"
	if got := p.Binary(); string(got) != want {
		t.Fatalf("got %x; want %x", got, want)
	}
}
