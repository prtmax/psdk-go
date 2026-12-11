package printjob

import "testing"

func TestEncodeQRCode(t *testing.T) {
	layout := QRLayout{
		Paper: Paper{WidthDots: 400, HeightDots: 200, DPI: 200},
		X:     10, Y: 10, CellWidth: 3, TextX: 8, FirstTextY: 128, LineHeight: 20,
	}
	const payload = "sn:ABC;code:123456"
	const receipt = "\x1b\x61\x01\x1d\x6c\x02\x00\x12\x00" + payload +
		"\x1b\x4a\x10\x1b\x61\x01\r\nSN: ABC\r\nCODE: 123456\r\n"
	for protocol, want := range map[Protocol]string{
		ESC:  "\x10\xff\xfe\x01" + receipt + "\x10\xff\xfe\x45",
		POS:  receipt,
		CPCL: "! 0 200 200 200 1\r\nPAGE-WIDTH 400\r\nSETQRVER 0\nB QR 10 10 M 2 U 3\nLA," + payload + "\nENDQR\r\nT 55 0 8 128 SN: ABC\r\nT 55 0 8 148 CODE: 123456\r\nPRINT\r\n",
		TSPL: "SIZE 50.800 mm,25.400 mm\r\nCLS\r\nQRCODE 10,10,M,3,A,0,M2,S7,\"" + payload + "\"\r\nTEXT 8,128,\"TSS16.BF2\",0,1,1,\"SN: ABC\"\r\nTEXT 8,148,\"TSS16.BF2\",0,1,1,\"CODE: 123456\"\r\nPRINT 1,1\r\n",
	} {
		t.Run(string(protocol), func(t *testing.T) {
			got, err := EncodeQRCode(protocol, payload, []string{"SN: ABC", "CODE: 123456"}, layout)
			if err != nil || string(got) != want {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestEncodeQRCodeRejectsInvalidInputs(t *testing.T) {
	layout := QRLayout{Paper: Paper{WidthDots: 400, HeightDots: 200, DPI: 200}, CellWidth: 4}
	for _, tt := range []struct {
		protocol Protocol
		payload  string
		layout   QRLayout
	}{
		{"wifi", "test", layout},
		{TSPL, "test", QRLayout{}},
		{CPCL, "test\nPRINT", layout},
		{POS, "", layout},
	} {
		if got, err := EncodeQRCode(tt.protocol, tt.payload, nil, tt.layout); err == nil || got != nil {
			t.Errorf("accepted %s with %q and %+v: %x, %v", tt.protocol, tt.payload, tt.layout, got, err)
		}
	}
}
