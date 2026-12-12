package tspl

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/prtmax/psdk-go/frame/father/command"
	tsplargs "github.com/prtmax/psdk-go/fruits/tspl/args"
	"github.com/prtmax/psdk-go/fruits/tspl/types"
)

func TestTSPLDownloadsComposeWithTextCommands(t *testing.T) {
	bmp, err := hex.DecodeString("424d42000000000000003e0000002800000008000000010000000100010000000000040000000000000000000000020000000000000000000000ffffff00f1aabbcc")
	if err != nil {
		t.Fatal(err)
	}
	b := &BasicTSPL{commander: command.MakeCommander()}
	if err := b.DownloadBMP("label.BMP", bmp); err != nil {
		t.Fatal(err)
	}
	if err := b.DownloadFlashBMP(3, bmp, tsplargs.FlashBitmapBinary); err != nil {
		t.Fatal(err)
	}
	if err := b.SetRedDensity(7); err != nil {
		t.Fatal(err)
	}
	if err := b.VendorAction(UseBlackColor); err != nil {
		t.Fatal(err)
	}
	prefix := string(bmp[:62])
	want := "DOWNLOAD F,\"label.BMP\",66," + prefix + "\xf1\xff\xff\xff\r\n" +
		"DOWNLOAD 3,66," + prefix + "\x0e\x00\x00\x00\r\n" + "SETCOLOR RED 7\r\nSETCOLOR BLACK\r\n"
	if err := b.DownloadBMP("invalid.BMP", bmp[:33]); err == nil {
		t.Fatal("accepted truncated bitmap")
	}
	if err := b.SetRedDensity(16); err == nil {
		t.Fatal("accepted out-of-range red density")
	}
	if got := string(b.Command().Binary()); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJavaTSPLDiagnosticCommands(t *testing.T) {
	for action, want := range map[VendorAction]string{
		ReadBLEMAC:           "DIAGNOSTIC REPORT BTBLEMAC",
		ReadBluetoothModule:  "DIAGNOSTIC REPORT BTMODULE",
		ReadBluetoothName:    "DIAGNOSTIC REPORT BTNAME",
		ReadBluetoothVersion: "DIAGNOSTIC REPORT BTVERSION",
		ReadFlashSpace:       "DIAGNOSTIC REPORT FPHYSPACE",
		ReadDRAMFileList:     "DIAGNOSTIC REPORT DFILELIST",
		ReadDRAMSpace:        "DIAGNOSTIC REPORT DPHYSPACE",
		ReadFlashFileList:    "DIAGNOSTIC REPORT FFILELIST",
		ReadPowerOffTime:     "READC OFFTIME",
		ReadPrinterBase:      "DIAGNOSTIC REPORT PRINTERBASE",
		ReadPrintMileage:     "DIAGNOSTIC REPORT MILAGE",
		ReadWiFiVersion:      "DIAGNOSTIC REPORT WIFIVERSION",
	} {
		got, err := action.AppendCommand(nil)
		if err != nil || string(got) != want+"\r\n" {
			t.Fatalf("action %d: %q %v", action, got, err)
		}
	}
	b := &BasicTSPL{commander: command.MakeCommander()}
	b.SetVendorPowerOffTime(17)
	if got := b.Command().String(); got != "WRITEC OFFTIME,17\r\n" {
		t.Fatalf("power-off: %q", got)
	}
	b.ImmediateStatus()
	if got := b.Command().String(); got != "WRITEC OFFTIME,17\r\n\x1b\x21\x3f" {
		t.Fatalf("immediate status: %q", got)
	}
}

func TestVendorTSPLWire(t *testing.T) {
	b := &BasicTSPL{commander: command.MakeCommander()}
	for _, a := range []VendorAction{UseUTF8CodePage, UseRedColor, ReadSerialSetting, ReadDeviceState} {
		if err := b.VendorAction(a); err != nil {
			t.Fatal(err)
		}
	}
	b.SetGapDetection(true).SetAutoDotted(false).SetCutter(true).SetCutter(false).DeleteFlashBitmap(16).ReverseRegion(1, 2, 48, 40)
	if err := b.TextBox(TextBox{X: 1, Y: 2, Width: 50, Font: types.TSS16, Rotation: types.Rotation90, ScaleX: 1, ScaleY: 2, LineSpacing: 4, Bold: true, RotateBox: true, Text: "two\"\nlines"}); err != nil {
		t.Fatal(err)
	}
	// Swift emits the numeric D90 option rather than a source enum name.
	want := "CODEPAGE UTF-8\r\nSETCOLOR RED\r\nOUT GETSETTING$(\"SYSTEM\",\"INFORMATION\",\"SERIAL\")\r\nREADSTA \r\n" +
		"SET GAP ON\r\nSETC AUTODOTTED OFF\r\nSET CUTTER 1\r\nSET CUTTER OFF\r\nBMPDELETE 16\r\nREVERSE 1,2,48,40\r\n" +
		`TEXTBOX 1,2,"TSS16.BF2",90,1,2,50,L4,B1,D90,"two\["] lines"` + "\r\n"
	if got := string(b.Command().Binary()); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if err := b.VendorAction(255); err == nil {
		t.Fatal("invalid action accepted")
	}
	if err := b.TextBox(TextBox{}); err == nil || string(b.Command().Binary()) != want {
		t.Fatal("invalid text box mutated command")
	}
	if got, err := DetectPaperGap.AppendCommand([]byte("prefix")); err != nil || string(got) != "prefixGAPDETECT\r\n" {
		t.Fatalf("append gap detection: %q, %v", got, err)
	}
}

func TestTSPLTextUsesSelectedCodePage(t *testing.T) {
	b := &BasicTSPL{commander: command.MakeCommander()}
	const value = "\u4f60\u597d"
	text := tsplargs.NewTText().SetPosition(1, 2).SetContent(value)
	b.Text(text)
	b.Text(text.SetCharset("UTF-8"))
	box := TextBox{Width: 100, Font: types.TSS16, Rotation: types.Rotation0, ScaleX: 1, ScaleY: 1, Text: value}
	if err := b.TextBox(box); err != nil {
		t.Fatal(err)
	}
	box.Charset = "UTF-8"
	if err := b.TextBox(box); err != nil {
		t.Fatal(err)
	}
	b.QRCode(tsplargs.NewTQRCode().SetContent(value))
	want := "TEXT 1,2,\"TSS16.BF2\",0,1,1,\"\xc4\xe3\xba\xc3\"\r\n" +
		"TEXT 1,2,\"TSS16.BF2\",0,1,1,\"" + value + "\"\r\n" +
		"TEXTBOX 0,0,\"TSS16.BF2\",0,1,1,100,\"\xc4\xe3\xba\xc3\"\r\n" +
		"TEXTBOX 0,0,\"TSS16.BF2\",0,1,1,100,\"" + value + "\"\r\n"
	got := b.Command().String()
	if len(got) <= len(want) || got[:len(want)] != want || !strings.HasSuffix(got, "\""+value+"\"\r\n") {
		t.Fatalf("TSPL code pages: %q", got)
	}
}

func TestTSPLVendorLinesAndInformationQueriesMatchRust(t *testing.T) {
	b := &BasicTSPL{commander: command.MakeCommander()}
	if err := b.DrawVendorLine(1, 2, 30, 40, 3, LineDotted2); err != nil {
		t.Fatal(err)
	}
	if err := b.DrawVendorLine(-5, -6, 7, -8, 2, LineDotted1); err != nil {
		t.Fatal(err)
	}
	if err := b.DrawVendorLine(0, 1, 2, 3, 6, LineSolid); err != nil {
		t.Fatal(err)
	}
	for _, a := range []VendorAction{ReadVersionSetting, ReadModelSetting} {
		if err := b.VendorAction(a); err != nil {
			t.Fatal(err)
		}
	}
	want := "LINE 1,2,30,40,3,M2\r\nLINE -5,-6,7,-8,2,M1\r\nLINE 0,1,2,3,6\r\n" +
		`OUT GETSETTING$("SYSTEM","INFORMATION","VERSION")` + "\r\n" +
		`OUT GETSETTING$("SYSTEM","INFORMATION","MODEL")` + "\r\n"
	if err := b.DrawVendorLine(1, 2, 30, 40, 3, LinePattern(5)); err == nil {
		t.Fatal("accepted unknown line pattern")
	}
	if got := string(b.Command().Binary()); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
