package cpcl

import (
	"bytes"
	"testing"

	cpclargs "github.com/prtmax/psdk-go/fruits/cpcl/args"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

func TestCPCLQueriesMatchRustAndDart(t *testing.T) {
	b := Generic(NewMockConnectedDevice("queries"))
	b.StatusQuery().SNQuery().ModelQuery().VersionQueryShort().BatteryVolumeQuery()
	want := []byte("\x10\x04\x05\x10\xff\xef\xf2\x10\xff\xef\xf0\x10\xff\xef\xf1\x10\xff\xef\xf3")
	if got := b.Binary(); !bytes.Equal(got, want) {
		t.Fatalf("queries: got %x, want %x", got, want)
	}
}

func TestDartInterleavedBarcode(t *testing.T) {
	got := cpclargs.NewCBar().SetCodeType(types.I2OF5).SetLineWidth(2).SetHeight(30).SetContent("123456").Clause().String()
	if want := "B I2OF5 2 2 30 0 0 123456"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCPCLFeedAndStylesMatchRustAndDart(t *testing.T) {
	b := Generic(NewMockConnectedDevice("style"))
	b.Feed().Bold(true).Underline(false).Underline(true)
	const want = "! 0 200 200 0 1 \r\nPAGE-WIDTH 576\r\nGAP-SENSE\r\nFORM\r\nPRINT\r\n" +
		"SETBOLD 1\r\nUNDERLINE OFF\r\nUNDERLINE ON\r\n"
	if got := b.Command().String(); got != want {
		t.Fatalf("feed and styles: got %q, want %q", got, want)
	}
}

func TestCPCLTextAndBarcodeCharsets(t *testing.T) {
	b := Generic(NewMockConnectedDevice("charset"))
	value := "\u4f60\u597d"
	text := cpclargs.NewCText().SetPosition(12, 34).SetFont(types.TSS28MAX1).
		SetContent(value).SetBold(true).SetUnderline(false).SetMag(true)
	bar := cpclargs.NewCBar().SetPosition(3, 4).SetLineWidth(2).SetHeight(30).SetContent(value)
	qr := cpclargs.NewCQRCode().SetPosition(10, 20).SetWidth(4).SetContent(value)
	b.Text(text).AddAdvancedText(text).Bar(bar).QRCode(qr)
	const wantText = "SETBOLD 1\r\nUNDERLINE OFF\r\nSETMAG 2 2\r\nT 7 0 12 34 \xc4\xe3\xba\xc3\r\n"
	want := wantText + wantText + "B 128 2 2 30 3 4 \xc4\xe3\xba\xc3\r\n" +
		"SETQRVER 0\nB QR 10 20 M 2 U 4\nLA," + value + "\nENDQR\r\n"
	if got := b.Command().String(); got != want {
		t.Fatalf("charset and style: got %q, want %q", got, want)
	}
	if got := cpclargs.NewCText().SetContent("\U0001f642").Clause().String(); got != "T 55 0 0 0 \xa7\xf6" {
		t.Fatalf("GBK replacement: %q", got)
	}
	if got := text.SetMag(false).SetCharset("UTF-8").Clause().String(); got !=
		"SETBOLD 1\r\nUNDERLINE OFF\r\nSETMAG 1 1\r\nT 7 0 12 34 "+value {
		t.Fatalf("UTF-8 text and reset: %q", got)
	}
	if got := cpclargs.NewCInverse().SetPosition(10, 20).SetContent("\U0001f642").Clause().String(); got !=
		"INVERSE-LINE 10 20 26 20 16" {
		t.Fatalf("UTF-16 inverse width: %q", got)
	}
}
