package pos

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"io"
	"testing"

	"github.com/prtmax/psdk-go/fruits/pos/types"
)

func TestVendorPageJavaVectors(t *testing.T) {
	for _, tc := range []struct {
		name, hex string
		command   VendorCommand
	}{
		{"page", "1c4c704002200300", VendorPage{576, 800}},
		{"print", "1c4c6f01010000", VendorPrint{true, true}},
		{"page QR", "1c4c42110007010240820400c4e3bac3", VendorPageQR{17, 263, 2, types.LevelQ, types.Rotation90, []byte("\xc4\xe3\xba\xc3")}},
		{"line", "1c4c6c02030004002c010401", VendorLine{3, 4, 300, 260, 2}},
		{"reverse", "1c4c72030004002c010401000100", VendorReverseRegion{3, 4, 300, 260, true}},
		{"flash picture", "1c700604", VendorPicture{6, 4}},
		{"alignment", "1b6101", VendorAlignCenter},
		{"font scale", "1d2172", VendorFontScale{8, 3}},
		{"double strike", "1b4701", VendorDoubleStrike(true)},
		{"battery", "10ff50f1", VendorBatteryQuery},
		{"feed", "0c", VendorFeedPage},
		{"return", "0a0d", VendorReturnLine},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := tc.command.AppendCommand([]byte{0xab})
			if err != nil || hex.EncodeToString(p) != "ab"+tc.hex {
				t.Fatalf("wire %x, want ab%s: %v", p, tc.hex, err)
			}
		})
	}
}

func TestVendorPageRasterMatchesJavaPayload(t *testing.T) {
	raw := []byte{0x81, 0x80, 0, 0x80}
	p, err := (VendorPageRaster{7, 259, 9, 2, raw}).AppendCommand(nil)
	if err != nil {
		t.Fatal(err)
	}
	java, err := hex.DecodeString("1c4c6d07000301020002000028916b6c6068000004080182")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) < 14 || !bytes.Equal(p[:14], java[:14]) {
		t.Fatalf("got %x, want Java frame prefix %x", p, java[:14])
	}
	for _, packet := range [][]byte{java, p} {
		r, err := zlib.NewReader(bytes.NewReader(packet[12:]))
		if err != nil {
			t.Fatal(err)
		}
		got, readErr := io.ReadAll(r)
		closeErr := r.Close()
		if readErr != nil || closeErr != nil || !bytes.Equal(raw, got) {
			t.Fatalf("raster data %x, read %v, close %v", got, readErr, closeErr)
		}
	}
}

func TestVendorPageTextFontLabelsAndCommandQueue(t *testing.T) {
	b := Generic(NewMockConnectedDevice("POS"))
	text := VendorTextAt{X: 17, Y: 263, VendorTextStyle: VendorTextStyle{
		Font: VendorFont32Triple, Rotation: types.Rotation270, Bold: true, Reverse: true,
	}}
	for _, cmd := range []VendorCommand{
		VendorPage{576, 800}, text, VendorTextRegion{text, 520, 112}, VendorPrint{},
	} {
		if err := b.Vendor(cmd); err != nil {
			t.Fatal(err)
		}
	}
	got := b.Binary()
	const want = "1c4c7040022003001c4c741100070126cf1c4c54110007010802700026cf1c4c6f00000000"
	if hex.EncodeToString(got) != want {
		t.Fatalf("wire %x, want %s", got, want)
	}
	for _, tc := range []VendorCommand{
		VendorPage{}, VendorPageQR{Version: 41, Data: []byte("x")}, VendorPageQR{Data: make([]byte, 65536)},
		VendorPageRaster{Width: 9, Height: 1, Bitmap: []byte{0xff}},
		VendorTextAt{VendorTextStyle: VendorTextStyle{Font: 7}}, VendorTextRegion{text, 0, 1},
		VendorPicture{Mode: 5}, VendorAlignment(3), VendorFontScale{0, 8},
	} {
		if err := b.Vendor(tc); err == nil || !bytes.Equal(got, b.Binary()) {
			t.Fatalf("invalid %T changed the queue", tc)
		}
	}
	for font, want := range []byte{0, 0x10, 0x20, 0, 0x20, 0, 0x20} {
		p, err := (VendorTextAt{VendorTextStyle: VendorTextStyle{Font: VendorPageFont(font)}}).AppendCommand(nil)
		if err != nil || p[7] != want {
			t.Fatalf("font %d: got %x, %v", font, p, err)
		}
	}
}

func TestVendorBarcodeFrames(t *testing.T) {
	for _, tc := range []struct {
		want string
		cmd  VendorCommand
	}{
		// Only the bytes counted by Java's length field are part of the record.
		{"1c4c620500060000c21e0141", VendorPageBarcode{VendorCode39, 5, 6, 2, 30, types.Rotation270, []byte("A")}},
		{"1d68321d48021d6b4504414243300d0a", VendorReceiptBarcode{VendorCode39, 50, 2, []byte("ABC0")}},
		{"1c4c620100020001021e077b430c227b4141", VendorPageBarcode{VendorCode128, 1, 2, 2, 30, types.Rotation0, []byte("1234A")}},
		{"1d681e1d48001d6b49077b42617b7b62310d0a", VendorReceiptBarcode{VendorCode128, 30, 0, []byte("a{b1")}},
	} {
		got, err := tc.cmd.AppendCommand(nil)
		if err != nil || hex.EncodeToString(got) != tc.want {
			t.Fatalf("wire %x, want %s: %v", got, tc.want, err)
		}
	}
	p, err := (VendorReceiptBarcode{Height: 30, Data: bytes.Repeat([]byte("12"), 253)}).AppendCommand(nil)
	if err != nil || len(p) != 267 || p[9] != 255 {
		t.Fatalf("largest compressed barcode: len=%d, err=%v", len(p), err)
	}
	for _, invalid := range [][]byte{nil, {0xc4, 0xe3}, bytes.Repeat([]byte("x"), 254), bytes.Repeat([]byte("1"), 507)} {
		if p, err := (VendorReceiptBarcode{Height: 30, Data: invalid}).AppendCommand([]byte{0xff}); err == nil ||
			!bytes.Equal(p, []byte{0xff}) {
			t.Fatalf("invalid barcode of length %d was accepted", len(invalid))
		}
	}
}
