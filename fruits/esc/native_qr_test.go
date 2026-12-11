package esc

import "testing"

func TestLegacyBindingReceiptWireFormat(t *testing.T) {
	// ByteOne's binding command for printer PRN-001 and code 123456.
	const want = "\x10\xff\xfe\x01\x1b\x61\x01\x1d\x6c\x02\x00\x16\x00sn:PRN-001;code:123456" +
		"\x1b\x4a\x10\x1b\x61\x01\r\nSN: PRN-001\r\nCODE: 123456\r\n\x10\xff\xfe\x45"
	got, err := EncodeQRCodeReceipt("sn:PRN-001;code:123456", "SN: PRN-001", "CODE: 123456")
	if err != nil || string(got) != want {
		t.Fatalf("got %x, %v; want %x", got, err, want)
	}
	if data, err := EncodeQRCodeReceipt("qr", "first\nsecond"); err == nil || data != nil {
		t.Fatalf("accepted embedded control character: %q, %v", data, err)
	}
}

func TestNativeQRCodePreservesTrailingBinaryBytes(t *testing.T) {
	p := Generic(NewMockConnectedDevice("test"))
	if err := p.NativeQRCode(2, 0, "QR\r\n"); err != nil {
		t.Fatal(err)
	}
	p.Commander().Newline().Newline()
	const want = "\x10\xff\xfe\x01\x1d\x6c\x02\x00\x04\x00QR\r\n\x10\xff\xfe\x45"
	if got := p.Binary(); string(got) != want {
		t.Fatalf("got %x; want %x", got, want)
	}
}

func BenchmarkEncodeQRCodeReceipt(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := EncodeQRCodeReceipt("sn:PRN-001;code:123456", "SN: PRN-001", "CODE: 123456"); err != nil {
			b.Fatal(err)
		}
	}
}
