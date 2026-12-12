package tspl

import (
	"errors"
	"fmt"
	"strings"

	tsplargs "github.com/prtmax/psdk-go/fruits/tspl/args"
	"github.com/prtmax/psdk-go/fruits/tspl/types"
	"github.com/prtmax/psdk-go/internal/printertext"
)

// VendorAction is a parameterless command used by the TSPL vendor SDKs.
type VendorAction uint8

const (
	FactoryReset VendorAction = iota + 1
	DetectPaperGap
	ReadHardwareVersion
	ReadFirmwareVersion
	ReadProductID
	ReadSerialSetting
	ReadBatteryLevel
	ReadDeviceState
	ReadMiddleSensor
	ReadRibbonEnd
	UseGBKCodePage
	UseUTF8CodePage
	UseBlackColor
	UseRedColor
	ReadModelSetting
	ReadVersionSetting
	ReadBLEMAC
	ReadBluetoothModule
	ReadBluetoothName
	ReadBluetoothVersion
	ReadFlashSpace
	ReadDRAMFileList
	ReadDRAMSpace
	ReadFlashFileList
	ReadPowerOffTime
	ReadPrinterBase
	ReadPrintMileage
	ReadWiFiVersion
)

var vendorActionHeaders = [...]string{
	FactoryReset:         "RESET FACTORY",
	DetectPaperGap:       "GAPDETECT",
	ReadHardwareVersion:  "READC HW_VERSION",
	ReadFirmwareVersion:  "READC VERSION",
	ReadProductID:        "READC PRDOCUTID", // Spelled this way by the printer firmware.
	ReadSerialSetting:    `OUT GETSETTING$("SYSTEM","INFORMATION","SERIAL")`,
	ReadBatteryLevel:     "READC BATTERY_LEVEL",
	ReadDeviceState:      "READSTA ",
	ReadMiddleSensor:     "READC MDDLE",
	ReadRibbonEnd:        "DIAGNOSTIC REPORT RIBBONEND",
	UseGBKCodePage:       "CODEPAGE 936",
	UseUTF8CodePage:      "CODEPAGE UTF-8",
	UseBlackColor:        "SETCOLOR BLACK",
	UseRedColor:          "SETCOLOR RED",
	ReadModelSetting:     `OUT GETSETTING$("SYSTEM","INFORMATION","MODEL")`,
	ReadVersionSetting:   `OUT GETSETTING$("SYSTEM","INFORMATION","VERSION")`,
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
}

// AppendCommand appends one complete TSPL command, including CRLF.
func (a VendorAction) AppendCommand(dst []byte) ([]byte, error) {
	if a == 0 || int(a) >= len(vendorActionHeaders) {
		return dst, fmt.Errorf("unknown TSPL action %d", a)
	}
	return append(append(dst, vendorActionHeaders[a]...), '\r', '\n'), nil
}

func (b *BasicTSPL) VendorAction(a VendorAction) error {
	if a == 0 || int(a) >= len(vendorActionHeaders) {
		return fmt.Errorf("unknown TSPL action %d", a)
	}
	b.commander.PushText(vendorActionHeaders[a])
	return nil
}

// SetVendorPowerOffTime emits the WRITEC dialect used by the Java SDK. It is
// distinct from the SET OFFTIME command supported by the original Go API.
func (b *BasicTSPL) SetVendorPowerOffTime(minutes uint16) *BasicTSPL {
	b.commander.PushText(fmt.Sprintf("WRITEC OFFTIME,%d", minutes))
	return b
}

// AppendImmediateStatus emits the binary ESC ! ? status request used by the
// Java TSPL SDK. Unlike a text query it must not acquire a CRLF terminator.
func AppendImmediateStatus(dst []byte) []byte { return append(dst, 0x1b, 0x21, 0x3f) }

func (b *BasicTSPL) ImmediateStatus() *BasicTSPL {
	b.commander.PushBinaryWithNewline(AppendImmediateStatus(nil), false)
	return b
}

func (b *BasicTSPL) SetGapDetection(enabled bool) *BasicTSPL {
	return b.vendorSwitch("SET GAP", enabled, "ON")
}

func (b *BasicTSPL) SetAutoDotted(enabled bool) *BasicTSPL {
	return b.vendorSwitch("SETC AUTODOTTED", enabled, "ON")
}

func (b *BasicTSPL) SetCutter(enabled bool) *BasicTSPL {
	return b.vendorSwitch("SET CUTTER", enabled, "1")
}

func (b *BasicTSPL) SetRedDensity(density int) error {
	if density < 0 || density > 15 {
		return errors.New("TSPL red density must be 0 to 15")
	}
	b.commander.PushText(fmt.Sprintf("SETCOLOR RED %d", density))
	return nil
}

func (b *BasicTSPL) vendorSwitch(header string, enabled bool, on string) *BasicTSPL {
	value := "OFF"
	if enabled {
		value = on
	}
	b.commander.PushText(header + " " + value)
	return b
}

func (b *BasicTSPL) DeleteFlashBitmap(index uint16) *BasicTSPL {
	b.commander.PushText(fmt.Sprintf("BMPDELETE %d", index))
	return b
}

func (b *BasicTSPL) DownloadBMP(filename string, data []byte) error {
	p, err := (&tsplargs.TDownloadBmp{FileName: filename, ImageData: data}).AppendTo(nil)
	if err == nil {
		b.commander.PushBinaryWithNewline(p, false)
	}
	return err
}

func (b *BasicTSPL) DownloadFlashBMP(index byte, data []byte, format tsplargs.FlashBitmapFormat) error {
	p, err := tsplargs.AppendFlashBitmap(nil, index, data, format)
	if err == nil {
		b.commander.PushBinaryWithNewline(p, false)
	}
	return err
}

func (b *BasicTSPL) ReverseRegion(x, y, width, height int) *BasicTSPL {
	b.commander.PushText(fmt.Sprintf("REVERSE %d,%d,%d,%d", x, y, width, height))
	return b
}

type LinePattern uint8

const (
	LineSolid LinePattern = iota
	LineDotted1
	LineDotted2
	LineDotted3
	LineDotted4
)

// DrawVendorLine queues LINE with explicit thickness and optional M1-M4
// pattern. Devices that only support DIAGONAL can still use AddLine.
func (b *BasicTSPL) DrawVendorLine(x1, y1, x2, y2, thickness int, pattern LinePattern) error {
	if thickness <= 0 || pattern > LineDotted4 {
		return errors.New("invalid TSPL line thickness or pattern")
	}
	wire := fmt.Sprintf("LINE %d,%d,%d,%d,%d", x1, y1, x2, y2, thickness)
	if pattern != LineSolid {
		wire += [...]string{"", ",M1", ",M2", ",M3", ",M4"}[pattern]
	}
	b.commander.PushText(wire)
	return nil
}

var vendorQuote = strings.NewReplacer("\r", " ", "\n", " ", `"`, `\["]`)

// TextBox lays out native multiline text. Unlike BLOCK, TEXTBOX supports
// vendor extensions for line spacing, bold, and rotating the entire box.
type TextBox struct {
	X, Y, Width     int
	Font            types.Font
	Rotation        types.Rotation
	ScaleX, ScaleY  int
	LineSpacing     int
	Bold, RotateBox bool
	Text            string
	Charset         string // Empty uses GBK.
}

// TextBox queues a TEXTBOX command; text is in the active printer code page.
func (b *BasicTSPL) TextBox(t TextBox) error {
	if t.Width <= 0 || t.ScaleX <= 0 || t.ScaleY <= 0 || t.LineSpacing < 0 || t.Font.Name == "" {
		return errors.New("invalid TSPL text box")
	}
	switch t.Rotation {
	case types.Rotation0, types.Rotation90, types.Rotation180, types.Rotation270:
	default:
		return errors.New("invalid TSPL text box rotation")
	}
	var cmd strings.Builder
	fmt.Fprintf(&cmd, `TEXTBOX %d,%d,"%s",%s,%d,%d,%d`, t.X, t.Y,
		printertext.Encode(vendorQuote.Replace(t.Font.Name), t.Charset), t.Rotation, t.ScaleX, t.ScaleY, t.Width)
	if t.LineSpacing > 0 {
		fmt.Fprintf(&cmd, ",L%d", t.LineSpacing)
	}
	if t.Bold {
		cmd.WriteString(",B1")
	}
	if t.RotateBox {
		cmd.WriteString(",D")
		cmd.WriteString(string(t.Rotation))
	}
	cmd.WriteString(`,"`)
	cmd.WriteString(printertext.Encode(vendorQuote.Replace(t.Text), t.Charset))
	cmd.WriteByte('"')
	b.commander.PushText(cmd.String())
	return nil
}
