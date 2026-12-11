// Fault metadata follows dart/fruits/inkjet/lib/src/preflight/inkjet_fault_codes.dart.
package inkjet

import (
	"strconv"
	"strings"
)

type FaultCode uint32
type FaultInfo struct {
	Code                                                 FaultCode
	Name, Severity, Category, Description, DescriptionZH string
	BlocksPrinting                                       bool
}

const (
	FaultNoError                      FaultCode = 0x00
	FaultUnknownError                 FaultCode = 0x01
	FaultPaperShortage                FaultCode = 0x10
	FaultPaperMismatch                FaultCode = 0x20
	FaultPaperFeedFailed              FaultCode = 0x21
	FaultPaperJam                     FaultCode = 0x22
	FaultOutputPaperJam               FaultCode = 0x23
	FaultDoubleSidedUnitPaperJam      FaultCode = 0x24
	FaultInkTankNotInstalled          FaultCode = 0x30
	FaultInkTankMismatch              FaultCode = 0x31
	FaultInkTankLifeEnd               FaultCode = 0x32
	FaultInkTankFault                 FaultCode = 0x33
	FaultOpenTheFrontDoor             FaultCode = 0x34
	FaultColorYInkLifeEnd             FaultCode = 0x35
	FaultColorMInkLifeEnd             FaultCode = 0x36
	FaultColorCInkLifeEnd             FaultCode = 0x37
	FaultBlackInkLifeEnd              FaultCode = 0x38
	FaultColorYInkLowLevel            FaultCode = 0x39
	FaultColorMInkLowLevel            FaultCode = 0x3A
	FaultColorCInkLowLevel            FaultCode = 0x3B
	FaultBlackInkLowLevel             FaultCode = 0x3C
	FaultPrintHeadRecoverableError    FaultCode = 0x40
	FaultPrintingDataError            FaultCode = 0x50
	FaultPrintingDmaError             FaultCode = 0x51
	FaultInvalidBattery               FaultCode = 0x60
	FaultPrintHeadComFail             FaultCode = 0x80
	FaultPrintHeadFault               FaultCode = 0x81
	FaultCarriageMotorReturnFailure   FaultCode = 0x82
	FaultInkjetPositionError          FaultCode = 0x83
	FaultPaperFeedingMotorMalfunction FaultCode = 0x84
	FaultCarriageMotorMalfunction     FaultCode = 0x85
)

var faultTable = [...]FaultInfo{
	{0x00, "noError", "info", "none", "No errors", "\u65e0\u9519\u8bef", false},
	{0x01, "unknownError", "fatalError", "unknown", "Unknown error", "\u672a\u77e5\u9519\u8bef", true},
	{0x10, "paperShortage", "recoverableError", "media", "Paper shortage", "\u7f3a\u7eb8", true},
	{0x20, "paperMismatch", "recoverableError", "media", "Paper mismatch", "\u7eb8\u5f20\u4e0d\u5339\u914d", true},
	{0x21, "paperFeedFailed", "recoverableError", "media", "Paper feed failed", "\u8fdb\u7eb8\u5931\u8d25", true},
	{0x22, "paperJam", "recoverableError", "transportOrJam", "Paper jam", "\u5361\u7eb8", true},
	{0x23, "outputPaperJam", "recoverableError", "transportOrJam", "Output paper jam", "\u51fa\u7eb8\u5361\u7eb8", true},
	{0x24, "doubleSidedUnitPaperJam", "recoverableError", "transportOrJam", "Double-sided unit paper jam", "\u53cc\u9762\u5355\u5143\u5361\u7eb8", true},
	{0x30, "inkTankNotInstalled", "recoverableError", "supply", "Ink tank not installed", "\u58a8\u76d2\u672a\u5b89\u88c5", true},
	{0x31, "inkTankMismatch", "recoverableError", "supply", "Ink tank mismatch", "\u58a8\u76d2\u4e0d\u5339\u914d", true},
	{0x32, "inkTankLifeEnd", "recoverableError", "supply", "Ink tank life end", "\u58a8\u76d2\u5bff\u547d\u5c3d", true},
	{0x33, "inkTankFault", "fatalError", "supply", "Ink tank fault", "\u58a8\u76d2\u9519\u8bef", true},
	{0x34, "openTheFrontDoor", "recoverableError", "coverOrDoor", "Front door is open", "\u524d\u95e8\u6253\u5f00", true},
	{0x35, "colorYInkLifeEnd", "recoverableError", "supply", "Yellow ink life end", "\u9ec4\u8272\u58a8\u6c34\u8017\u5c3d", true},
	{0x36, "colorMInkLifeEnd", "recoverableError", "supply", "Magenta ink life end", "\u6d0b\u7ea2\u8272\u58a8\u6c34\u8017\u5c3d", true},
	{0x37, "colorCInkLifeEnd", "recoverableError", "supply", "Cyan ink life end", "\u9752\u8272\u58a8\u6c34\u8017\u5c3d", true},
	{0x38, "blackInkLifeEnd", "recoverableError", "supply", "Black ink life end", "\u9ed1\u8272\u58a8\u6c34\u8017\u5c3d", true},
	{0x39, "colorYInkLowLevel", "warning", "supply", "Yellow ink low level", "\u9ec4\u8272\u58a8\u76d2\u58a8\u91cf\u4f4e", false},
	{0x3A, "colorMInkLowLevel", "warning", "supply", "Magenta ink low level", "\u6d0b\u7ea2\u8272\u58a8\u76d2\u58a8\u91cf\u4f4e", false},
	{0x3B, "colorCInkLowLevel", "warning", "supply", "Cyan ink low level", "\u9752\u8272\u58a8\u76d2\u58a8\u91cf\u4f4e", false},
	{0x3C, "blackInkLowLevel", "warning", "supply", "Black ink low level", "\u9ed1\u8272\u58a8\u76d2\u58a8\u91cf\u4f4e", false},
	{0x40, "printHeadRecoverableError", "recoverableError", "printHead", "Print head recoverable error", "\u6253\u5370\u5934\u53ef\u6062\u590d\u9519\u8bef", true},
	{0x50, "printingDataError", "recoverableError", "communication", "Printing data error", "\u6253\u5370\u6570\u636e\u51fa\u9519", true},
	{0x51, "printingDmaError", "fatalError", "printHead", "Printing DMA error", "DMA\u6545\u969c", true},
	{0x60, "invalidBattery", "fatalError", "powerOrBattery", "Invalid battery", "\u7535\u6c60\u4e0d\u5408\u6cd5\uff0c\u8bf7\u66f4\u6362", true},
	{0x80, "printHeadComFail", "fatalError", "printHead", "Print head communication failed", "\u58a8\u76d2\u901a\u4fe1\u5931\u8d25", true},
	{0x81, "printHeadFault", "fatalError", "printHead", "Print head fault", "\u58a8\u76d2\u6545\u969c", true},
	{0x82, "carriageMotorReturnFailure", "fatalError", "transportOrJam", "Carriage motor return failure", "\u5b57\u8f66\u9a6c\u8fbe\u56de\u4f4d\u5931\u8d25", true},
	{0x83, "inkjetPositionError", "fatalError", "printHead", "Inkjet position error", "\u55b7\u58a8\u4f4d\u7f6e\u9519\u8bef", true},
	{0x84, "paperFeedingMotorMalfunction", "fatalError", "transportOrJam", "Paper feeding motor malfunction", "\u8fdb\u7eb8\u9a6c\u8fbe\u6545\u969c", true},
	{0x85, "carriageMotorMalfunction", "fatalError", "transportOrJam", "Carriage motor malfunction", "\u5b57\u8f66\u9a6c\u8fbe\u6545\u969c", true},
}

var faultIndex = func() (index [0x86]uint8) {
	for i, fault := range faultTable {
		index[fault.Code] = uint8(i + 1)
	}
	return
}()

func (c FaultCode) Info() (FaultInfo, bool) {
	if c >= FaultCode(len(faultIndex)) || faultIndex[c] == 0 {
		return FaultInfo{}, false
	}
	return faultTable[faultIndex[c]-1], true
}
func (c FaultCode) IsInkLevel() bool { return c >= 0x35 && c <= 0x3c }
func (c FaultCode) IsLowInk() bool   { return c >= 0x39 && c <= 0x3c }
func ParseFaultCode(raw string) (FaultCode, bool) {
	raw = strings.TrimSpace(raw)
	base := 10
	if strings.HasPrefix(raw, "0x") || strings.HasPrefix(raw, "0X") {
		raw = raw[2:]
		base = 16
	}
	n, e := strconv.ParseUint(raw, base, 32)
	if e != nil {
		return 0, false
	}
	c := FaultCode(n)
	_, ok := c.Info()
	return c, ok
}
