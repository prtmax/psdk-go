package cpcl

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	fatherArgs "github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/command"
	cpclArgs "github.com/prtmax/psdk-go/fruits/cpcl/args"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

// BasicCPCL CPCL基础实现
type BasicCPCL struct {
	connectedDevice basic.ConnectedDevice
	printer         types.CPCLPrinter
	commander       *command.Commander
	version         string
	author          string
	variables       map[string]string
}

// NewBasicCPCL 创建新的基础CPCL实例
func NewBasicCPCL(device basic.ConnectedDevice, printer types.CPCLPrinter) *BasicCPCL {
	if device == nil {
		panic("connectedDevice is required")
	}

	return &BasicCPCL{
		connectedDevice: device,
		printer:         printer,
		commander:       command.MakeCommander(),
		version:         "1.0.0",
		author:          "PSDK Go Team",
		variables:       make(map[string]string),
	}
}

// Version 获取SDK版本
func (b *BasicCPCL) Version() string {
	return b.version
}

// Author 获取SDK作者
func (b *BasicCPCL) Author() string {
	return b.author
}

// Variable 设置变量
func (b *BasicCPCL) Variable(name string, value string) *BasicCPCL {
	b.variables[name] = value
	b.commander.Variable(name, value)
	return b
}

// Raw 添加原始命令
func (b *BasicCPCL) Raw(raw *fatherArgs.Raw) *BasicCPCL {
	b.commander.PushRaw(raw)
	return b
}

// Commander 获取命令构建器
func (b *BasicCPCL) Commander() *command.Commander {
	return b.commander
}

// Command 获取当前命令
func (b *BasicCPCL) Command() command.Command {
	return b.commander.Command()
}

// ConnectedDevice 获取连接设备
func (b *BasicCPCL) ConnectedDevice() basic.ConnectedDevice {
	return b.connectedDevice
}

// Write 写入数据
func (b *BasicCPCL) Write(data []byte) error {
	reporter, err := b.connectedDevice.Write(data)
	if err != nil {
		return err
	}
	if !reporter.Success {
		return fmt.Errorf("write failed: %s", reporter.Error)
	}
	return nil
}

// Read 读取数据
func (b *BasicCPCL) Read() ([]byte, error) {
	return b.connectedDevice.Read()
}

// Clear 清空命令
func (b *BasicCPCL) Clear() *BasicCPCL {
	b.commander.Clear()
	return b
}

// Text 添加文本
func (b *BasicCPCL) Text(text *cpclArgs.CText) *BasicCPCL {
	clause := text.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Line 添加线条
func (b *BasicCPCL) Line(line *cpclArgs.CLine) *BasicCPCL {
	clause := line.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Print 执行打印 - 简化版本，可选择打印份数
func (b *BasicCPCL) Print(copies ...int) *BasicCPCL {
	if len(copies) > 0 && copies[0] > 1 {
		cmd := fmt.Sprintf("PRINT %d", copies[0])
		b.commander.PushText(cmd)
	} else {
		b.commander.PushText("PRINT")
	}
	return b
}

// Box 添加矩形框
func (b *BasicCPCL) Box(box *cpclArgs.CBox) *BasicCPCL {
	clause := box.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Bar 添加条码
func (b *BasicCPCL) Bar(bar *cpclArgs.CBar) *BasicCPCL {
	clause := bar.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QRCode 添加二维码
func (b *BasicCPCL) QRCode(qr *cpclArgs.CQRCode) *BasicCPCL {
	clause := qr.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Page 设置页面参数
func (b *BasicCPCL) Page(page *cpclArgs.CPage) *BasicCPCL {
	clause := page.Clause()
	b.commander.PushText(clause.String())
	return b
}

// PageWidth 设置页面宽度 - 简化版本，直接传入宽度值
func (b *BasicCPCL) PageWidth(width int) *BasicCPCL {
	cmd := fmt.Sprintf("PAGE-WIDTH %d", width)
	b.commander.PushText(cmd)
	return b
}

// PageHeight 设置页面高度 - 简化版本，直接传入高度值和份数
func (b *BasicCPCL) PageHeight(height int, copies ...int) *BasicCPCL {
	num := 1
	if len(copies) > 0 {
		num = copies[0]
	}
	cmd := fmt.Sprintf("! 0 200 200 %d %d", height, num)
	b.commander.PushText(cmd)
	return b
}

// Feed 进纸 - 简化版本，无参数
func (b *BasicCPCL) Feed() *BasicCPCL {
	b.commander.PushText("! 0 200 200 0 1")
	b.commander.PushText("PAGE-WIDTH 576")
	b.commander.PushText("GAP-SENSE")
	b.commander.PushText("FORM")
	b.commander.PushText("PRINT")
	return b
}

// Form 表单模式 - 简化版本，无参数
func (b *BasicCPCL) Form() *BasicCPCL {
	b.commander.PushText("FORM")
	return b
}

// Gap 间隙感应 - 简化版本，无参数
func (b *BasicCPCL) Gap() *BasicCPCL {
	b.commander.PushText("GAP-SENSE")
	return b
}

// Inverse 反色文本
func (b *BasicCPCL) Inverse(inverse *cpclArgs.CInverse) *BasicCPCL {
	clause := inverse.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Image 图片
func (b *BasicCPCL) Image(image *cpclArgs.CImage) *BasicCPCL {
	clause := image.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Status 查询状态
func (b *BasicCPCL) Status(status *cpclArgs.CStatus) *BasicCPCL {
	clause := status.Clause()
	// 从clause中获取二进制数据的方法需要查看具体实现
	b.commander.PushText(clause.String())
	return b
}

// SN 查询序列号
func (b *BasicCPCL) SN(sn *cpclArgs.CSN) *BasicCPCL {
	clause := sn.Clause()
	b.commander.PushText(clause.String())
	return b
}

// VersionQuery 查询版本
func (b *BasicCPCL) VersionQuery(version *cpclArgs.CVersion) *BasicCPCL {
	clause := version.Clause()
	b.commander.PushText(clause.String())
	return b
}

// BatteryVolume 查询电池电量
func (b *BasicCPCL) BatteryVolume(battery *cpclArgs.CBatteryVolume) *BasicCPCL {
	clause := battery.Clause()
	b.commander.PushText(clause.String())
	return b
}

// 便捷方法 - 无参数版本

// StatusQuery 查询状态（便捷方法）
func (b *BasicCPCL) StatusQuery() *BasicCPCL {
	status := cpclArgs.NewCStatus()
	return b.Status(status)
}

// SNQuery 查询序列号（便捷方法）
func (b *BasicCPCL) SNQuery() *BasicCPCL {
	sn := cpclArgs.NewCSN()
	return b.SN(sn)
}

// VersionQueryShort 查询版本（便捷方法）
func (b *BasicCPCL) VersionQueryShort() *BasicCPCL {
	version := cpclArgs.NewCVersion()
	return b.VersionQuery(version)
}

// BatteryVolumeQuery 查询电池电量（便捷方法）
func (b *BasicCPCL) BatteryVolumeQuery() *BasicCPCL {
	battery := cpclArgs.NewCBatteryVolume()
	return b.BatteryVolume(battery)
}

// Model 查询型号
func (b *BasicCPCL) Model(model *cpclArgs.CModel) *BasicCPCL {
	clause := model.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ModelQuery 查询型号（便捷方法）
func (b *BasicCPCL) ModelQuery() *BasicCPCL {
	model := cpclArgs.NewCModel()
	return b.Model(model)
}

// Bold 设置加粗 - 简化版本，直接传入布尔值
func (b *BasicCPCL) Bold(enable bool) *BasicCPCL {
	var value int
	if enable {
		value = 1
	} else {
		value = 0
	}
	cmd := fmt.Sprintf("SETBOLD %d", value)
	b.commander.PushText(cmd)
	return b
}

// Underline 设置下划线 - 简化版本，直接传入布尔值
func (b *BasicCPCL) Underline(enable bool) *BasicCPCL {
	var value int
	if enable {
		value = 1
	} else {
		value = 0
	}
	cmd := fmt.Sprintf("UNDERLINE %d", value)
	b.commander.PushText(cmd)
	return b
}

// Mag 设置字体放大 - 简化版本，直接传入宽度和高度倍数
func (b *BasicCPCL) Mag(widthMultiplier, heightMultiplier int) *BasicCPCL {
	cmd := fmt.Sprintf("SETMAG %d %d", widthMultiplier, heightMultiplier)
	b.commander.PushText(cmd)
	return b
}

// PageMode 设置页面模式
func (b *BasicCPCL) PageMode(pageMode *cpclArgs.CPageMode) *BasicCPCL {
	clause := pageMode.Clause()
	b.commander.PushText(clause.String())
	return b
}

// WaterMark 设置水印
func (b *BasicCPCL) WaterMark(waterMark *cpclArgs.CWaterMark) *BasicCPCL {
	clause := waterMark.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Execute 执行当前命令
func (b *BasicCPCL) Execute() error {
	cmd := b.Command()
	data := cmd.Binary()
	return b.Write(data)
}

// GetPrinter 获取打印机类型
func (b *BasicCPCL) GetPrinter() types.CPCLPrinter {
	return b.printer
}

// IsConnected 检查设备是否连接
func (b *BasicCPCL) IsConnected() bool {
	return b.connectedDevice.ConnectionState() == "CONNECTED"
}

// String 返回当前命令的字符串表示
func (b *BasicCPCL) String() string {
	return b.commander.String()
}

// Hex 返回当前命令的十六进制表示
func (b *BasicCPCL) Hex() string {
	cmd := b.Command()
	return cmd.Hex()
}

// Binary 返回当前命令的二进制数据
func (b *BasicCPCL) Binary() []byte {
	cmd := b.Command()
	return cmd.Binary()
}

// safeCheck 安全检查
func (b *BasicCPCL) safeCheck() error {
	if !b.IsConnected() {
		return fmt.Errorf("device is not connected")
	}
	return nil
}

// ==================== CPCL 优化设计方案 ====================
// 设计原则：
// 1. 简单参数：通过快捷方法直接设置CPCL指令 (推荐使用)
// 2. 复杂命令：通过构造参数对象的方式添加 (高级用法)

// ================ 简单参数快捷指令 ================
// 这些方法直接生成CPCL指令，无需创建参数对象

// PageSetup 快捷页面设置 - 直接生成CPCL指令
func (b *BasicCPCL) PageSetup(offset, height, qty int) *BasicCPCL {
	// 直接生成 "! offset height qty" 指令
	cmd := fmt.Sprintf("! %d %d %d", offset, height, qty)
	b.commander.PushText(cmd)
	return b
}

// FeedLines 快捷进纸 - 直接生成CPCL指令
func (b *BasicCPCL) FeedLines(lines int) *BasicCPCL {
	// 直接生成 "FEED lines" 指令
	cmd := fmt.Sprintf("FEED %d", lines)
	b.commander.PushText(cmd)
	return b
}

// PrintSingle 快捷打印单份 - 直接生成CPCL指令
func (b *BasicCPCL) PrintSingle() *BasicCPCL {
	b.commander.PushText("PRINT")
	return b
}

// ================ 简单文本快捷方法 ================

// AddText 快捷添加文本 - 直接生成CPCL指令
func (b *BasicCPCL) AddText(x, y int, content string, options ...int) *BasicCPCL {
	// 默认参数：字体4，大小0，旋转0
	font := 4
	size := 0
	rotation := 0

	if len(options) > 0 {
		font = options[0]
	}
	if len(options) > 1 {
		size = options[1]
	}
	if len(options) > 2 {
		rotation = options[2]
	}

	cmd := fmt.Sprintf("TEXT %d %d %d %d %s", font, size, x, y, content)
	if rotation != 0 {
		cmd = fmt.Sprintf("TEXT %d %d %d %d %d %s", font, size, x, y, rotation, content)
	}
	b.commander.PushText(cmd)
	return b
}

// ================ 简单图形快捷方法 ================

// AddLine 快捷添加线条 - 直接生成CPCL指令
func (b *BasicCPCL) AddLine(x1, y1, x2, y2 int, width ...int) *BasicCPCL {
	lineWidth := 1
	if len(width) > 0 {
		lineWidth = width[0]
	}
	cmd := fmt.Sprintf("LINE %d %d %d %d %d", x1, y1, x2, y2, lineWidth)
	b.commander.PushText(cmd)
	return b
}

// AddBox 快捷添加矩形框 - 直接生成CPCL指令
func (b *BasicCPCL) AddBox(x1, y1, x2, y2 int, thickness ...int) *BasicCPCL {
	boxThickness := 1
	if len(thickness) > 0 {
		boxThickness = thickness[0]
	}
	cmd := fmt.Sprintf("BOX %d %d %d %d %d", x1, y1, x2, y2, boxThickness)
	b.commander.PushText(cmd)
	return b
}

// ================ 简单样式快捷方法 ================

// ================ 复杂命令 - 使用参数对象构造 ================
// 这些方法用于复杂的命令，需要多个参数配置时使用

// AdvancedPageWidth 高级页面宽度设置 - 使用参数对象构造
func (b *BasicCPCL) AdvancedPageWidth(pageWidth *cpclArgs.CPageWidth) *BasicCPCL {
	clause := pageWidth.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPageHeight 高级页面高度设置 - 使用参数对象构造
func (b *BasicCPCL) AdvancedPageHeight(pageHeight *cpclArgs.CPageHeight) *BasicCPCL {
	clause := pageHeight.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedFeed 高级进纸 - 使用参数对象构造
func (b *BasicCPCL) AdvancedFeed(feed *cpclArgs.CFeed) *BasicCPCL {
	clause := feed.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedForm 高级表单模式 - 使用参数对象构造
func (b *BasicCPCL) AdvancedForm(form *cpclArgs.CForm) *BasicCPCL {
	clause := form.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedGap 高级间隙感应 - 使用参数对象构造
func (b *BasicCPCL) AdvancedGap(gap *cpclArgs.CGap) *BasicCPCL {
	clause := gap.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPrint 高级打印 - 使用参数对象构造
func (b *BasicCPCL) AdvancedPrint(print *cpclArgs.CPrint) *BasicCPCL {
	clause := print.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBold 高级加粗设置 - 使用参数对象构造
func (b *BasicCPCL) AdvancedBold(bold *cpclArgs.CBold) *BasicCPCL {
	clause := bold.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedUnderline 高级下划线设置 - 使用参数对象构造
func (b *BasicCPCL) AdvancedUnderline(underline *cpclArgs.CUnderline) *BasicCPCL {
	clause := underline.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedMag 高级字体放大设置 - 使用参数对象构造
func (b *BasicCPCL) AdvancedMag(mag *cpclArgs.CMag) *BasicCPCL {
	clause := mag.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AddAdvancedText 添加高级文本 - 使用参数对象构造
// 用于需要精确控制旋转、对齐等复杂属性的文本
func (b *BasicCPCL) AddAdvancedText(text *cpclArgs.CText) *BasicCPCL {
	clause := text.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AddAdvancedBarCode 添加高级条码 - 使用参数对象构造
// 用于需要精确控制条码参数的场景
func (b *BasicCPCL) AddAdvancedBarCode(bar *cpclArgs.CBar) *BasicCPCL {
	clause := bar.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AddAdvancedQRCode 添加高级二维码 - 使用参数对象构造
// 用于需要精确控制二维码参数的场景
func (b *BasicCPCL) AddAdvancedQRCode(qr *cpclArgs.CQRCode) *BasicCPCL {
	clause := qr.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AddAdvancedLine 添加高级线条 - 使用参数对象构造
// 用于需要复杂线条样式的场景
func (b *BasicCPCL) AddAdvancedLine(line *cpclArgs.CLine) *BasicCPCL {
	clause := line.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AddAdvancedBox 添加高级矩形框 - 使用参数对象构造
// 用于需要复杂矩形样式的场景
func (b *BasicCPCL) AddAdvancedBox(box *cpclArgs.CBox) *BasicCPCL {
	clause := box.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 常用简单条码方法 ================

// AddBarcode 快捷添加条码 - 直接生成CPCL指令
func (b *BasicCPCL) AddBarcode(barcodeType string, x, y int, content string, options ...int) *BasicCPCL {
	// 默认参数：宽度2，比例2，高度50
	width := 2
	ratio := 2
	height := 50

	if len(options) > 0 {
		width = options[0]
	}
	if len(options) > 1 {
		ratio = options[1]
	}
	if len(options) > 2 {
		height = options[2]
	}

	cmd := fmt.Sprintf("BARCODE %s %d %d %d %d %d %s", barcodeType, width, ratio, height, x, y, content)
	b.commander.PushText(cmd)
	return b
}

// AddCode128 快捷添加Code128条码
func (b *BasicCPCL) AddCode128(x, y int, content string, options ...int) *BasicCPCL {
	return b.AddBarcode("128", x, y, content, options...)
}

// AddCode39 快捷添加Code39条码
func (b *BasicCPCL) AddCode39(x, y int, content string, options ...int) *BasicCPCL {
	return b.AddBarcode("39", x, y, content, options...)
}

// AddQRCode 快捷添加二维码 - 直接生成CPCL指令
func (b *BasicCPCL) AddQRCode(x, y int, content string, unitWidth ...int) *BasicCPCL {
	unit := 4
	if len(unitWidth) > 0 {
		unit = unitWidth[0]
	}

	cmd := fmt.Sprintf("BARCODE QR %d %d M 2 U %d", x, y, unit)
	b.commander.PushText(cmd)
	b.commander.PushText("MA," + content)
	b.commander.PushText("ENDQR")
	return b
}

// ================ 常用布局命令 ================

// SetAlign 快捷设置对齐方式 - 直接生成CPCL指令
func (b *BasicCPCL) SetAlign(align string) *BasicCPCL {
	switch align {
	case "left", "LEFT":
		b.commander.PushText("LEFT")
	case "center", "CENTER":
		b.commander.PushText("CENTER")
	case "right", "RIGHT":
		b.commander.PushText("RIGHT")
	}
	return b
}

// LeftAlign 快捷左对齐
func (b *BasicCPCL) LeftAlign() *BasicCPCL {
	return b.SetAlign("LEFT")
}

// CenterAlign 快捷居中对齐
func (b *BasicCPCL) CenterAlign() *BasicCPCL {
	return b.SetAlign("CENTER")
}

// RightAlign 快捷右对齐
func (b *BasicCPCL) RightAlign() *BasicCPCL {
	return b.SetAlign("RIGHT")
}

// ================ 链式调用示例方法 ================

// QuickLabel 快速创建标签的链式方法
func (b *BasicCPCL) QuickLabel(width, height int) *BasicCPCL {
	return b.PageSetup(0, height, 1).PageWidth(width)
}

// QuickReceipt 快速创建收据的链式方法
func (b *BasicCPCL) QuickReceipt(width int) *BasicCPCL {
	return b.PageSetup(0, 0, 1). // 连续纸模式
					PageWidth(width).
					Form()
}

// QuickTextLabel 快速创建文本标签
func (b *BasicCPCL) QuickTextLabel(width, height int, text string) *BasicCPCL {
	return b.QuickLabel(width, height).
		AddText(10, 10, text).
		PrintSingle()
}

// QuickBarcodeLabel 快速创建条码标签
func (b *BasicCPCL) QuickBarcodeLabel(width, height int, barcode string) *BasicCPCL {
	return b.QuickLabel(width, height).
		AddCode128(10, 50, barcode).
		AddText(10, 10, barcode). // 在条码上方显示文本
		PrintSingle()
}
