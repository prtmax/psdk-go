package tspl

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	fatherArgs "github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/command"
	tsplArgs "github.com/prtmax/psdk-go/fruits/tspl/args"
	"github.com/prtmax/psdk-go/fruits/tspl/types"
)

// BasicTSPL TSPL基础实现
type BasicTSPL struct {
	connectedDevice basic.ConnectedDevice
	printer         types.TSPLPrinter
	commander       *command.Commander
	version         string
	author          string
	variables       map[string]string
}

// NewBasicTSPL 创建新的基础TSPL实例
func NewBasicTSPL(device basic.ConnectedDevice, printer types.TSPLPrinter) *BasicTSPL {
	if device == nil {
		panic("connectedDevice is required")
	}

	return &BasicTSPL{
		connectedDevice: device,
		printer:         printer,
		commander:       command.MakeCommander(),
		version:         "1.0.0",
		author:          "PSDK Go Team",
		variables:       make(map[string]string),
	}
}

// Version 获取SDK版本
func (b *BasicTSPL) Version() string {
	return b.version
}

// Author 获取SDK作者
func (b *BasicTSPL) Author() string {
	return b.author
}

// Variable 设置变量
func (b *BasicTSPL) Variable(name string, value string) *BasicTSPL {
	b.variables[name] = value
	b.commander.Variable(name, value)
	return b
}

// Raw 添加原始命令
func (b *BasicTSPL) Raw(raw *fatherArgs.Raw) *BasicTSPL {
	b.commander.PushRaw(raw)
	return b
}

// Commander 获取命令构建器
func (b *BasicTSPL) Commander() *command.Commander {
	return b.commander
}

// Command 获取当前命令
func (b *BasicTSPL) Command() command.Command {
	return b.commander.Command()
}

// ConnectedDevice 获取连接设备
func (b *BasicTSPL) ConnectedDevice() basic.ConnectedDevice {
	return b.connectedDevice
}

// Write 写入数据
func (b *BasicTSPL) Write(data []byte) error {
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
func (b *BasicTSPL) Read() ([]byte, error) {
	return b.connectedDevice.Read()
}

// Clear 清空命令
func (b *BasicTSPL) Clear() *BasicTSPL {
	b.commander.Clear()
	return b
}

// Size 设置页面尺寸 - 使用参数对象构造
func (b *BasicTSPL) Size(size *tsplArgs.TSize) *BasicTSPL {
	return b.AdvancedSize(size)
}

// Gap 设置间隙 - 使用参数对象构造
func (b *BasicTSPL) Gap(gap *tsplArgs.TGap) *BasicTSPL {
	return b.AdvancedGap(gap)
}

// Direction 设置打印方向 - 使用参数对象构造
func (b *BasicTSPL) Direction(direction *tsplArgs.TDirection) *BasicTSPL {
	return b.AdvancedDirection(direction)
}

// CLS 清空缓冲区 - 简化版本
func (b *BasicTSPL) CLS() *BasicTSPL {
	cls := tsplArgs.NewTClear()
	clause := cls.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Text 添加文本 - 使用参数对象构造
func (b *BasicTSPL) Text(text *tsplArgs.TText) *BasicTSPL {
	return b.AdvancedText(text)
}

// Line 添加线条 - 使用参数对象构造
func (b *BasicTSPL) Line(line *tsplArgs.TLine) *BasicTSPL {
	return b.AdvancedLine(line)
}

// Bar 添加矩形条 - 使用参数对象构造
func (b *BasicTSPL) Bar(bar *tsplArgs.TBar) *BasicTSPL {
	return b.AdvancedBar(bar)
}

// Box 添加矩形框 - 使用参数对象构造
func (b *BasicTSPL) Box(box *tsplArgs.TBox) *BasicTSPL {
	return b.AdvancedBox(box)
}

// Circle 添加圆形 - 使用参数对象构造
func (b *BasicTSPL) Circle(circle *tsplArgs.TCircle) *BasicTSPL {
	return b.AdvancedCircle(circle)
}

// BarCode 添加条码 - 使用参数对象构造
func (b *BasicTSPL) BarCode(barCode *tsplArgs.TBarCode) *BasicTSPL {
	return b.AdvancedBarCode(barCode)
}

// QRCode 添加二维码 - 使用参数对象构造
func (b *BasicTSPL) QRCode(qrCode *tsplArgs.TQRCode) *BasicTSPL {
	return b.AdvancedQRCode(qrCode)
}

// Print 执行打印 - 使用参数对象构造
func (b *BasicTSPL) Print(print *tsplArgs.TPrint) *BasicTSPL {
	return b.AdvancedPrint(print)
}

// 状态查询相关方法

// Status 查询状态 - 使用参数对象构造
func (b *BasicTSPL) Status(status *tsplArgs.TStatus) *BasicTSPL {
	return b.AdvancedStatus(status)
}

// StatusQuery 查询状态（简化方法）
func (b *BasicTSPL) StatusQuery() *BasicTSPL {
	status := tsplArgs.NewTStatus()
	return b.AdvancedStatus(status)
}

// SN 查询序列号 - 使用参数对象构造
func (b *BasicTSPL) SN(sn *tsplArgs.TSN) *BasicTSPL {
	return b.AdvancedSN(sn)
}

// SNQuery 查询序列号（简化方法）
func (b *BasicTSPL) SNQuery() *BasicTSPL {
	sn := tsplArgs.NewTSN()
	return b.AdvancedSN(sn)
}

// VersionQuery 查询版本 - 使用参数对象构造
func (b *BasicTSPL) VersionQuery(version *tsplArgs.TVersion) *BasicTSPL {
	return b.AdvancedVersionQuery(version)
}

// VersionQueryShort 查询版本（简化方法）
func (b *BasicTSPL) VersionQueryShort() *BasicTSPL {
	version := tsplArgs.NewTVersion()
	return b.AdvancedVersionQuery(version)
}

// Versions 查询多版本 - 使用参数对象构造
func (b *BasicTSPL) Versions(versions *tsplArgs.TVersions) *BasicTSPL {
	return b.AdvancedVersions(versions)
}

// VersionsQuery 查询多版本（简化方法）
func (b *BasicTSPL) VersionsQuery() *BasicTSPL {
	versions := tsplArgs.NewTVersions()
	return b.AdvancedVersions(versions)
}

// Models 查询型号 - 使用参数对象构造
func (b *BasicTSPL) Models(models *tsplArgs.TModels) *BasicTSPL {
	return b.AdvancedModels(models)
}

// ModelsQuery 查询型号（简化方法）
func (b *BasicTSPL) ModelsQuery() *BasicTSPL {
	models := tsplArgs.NewTModels()
	return b.AdvancedModels(models)
}

// BatteryVolume 查询电池电量 - 使用参数对象构造
func (b *BasicTSPL) BatteryVolume(battery *tsplArgs.TBatteryVolume) *BasicTSPL {
	return b.AdvancedBatteryVolume(battery)
}

// BatteryVolumeQuery 查询电池电量（简化方法）
func (b *BasicTSPL) BatteryVolumeQuery() *BasicTSPL {
	battery := tsplArgs.NewTBatteryVolume()
	return b.AdvancedBatteryVolume(battery)
}

// ReadState 读取状态 - 使用参数对象构造
func (b *BasicTSPL) ReadState(readState *tsplArgs.TReadState) *BasicTSPL {
	return b.AdvancedReadState(readState)
}

// ReadStateQuery 读取状态（简化方法）
func (b *BasicTSPL) ReadStateQuery() *BasicTSPL {
	readState := tsplArgs.NewTReadState()
	return b.AdvancedReadState(readState)
}

// SelfTest 自检 - 使用参数对象构造
func (b *BasicTSPL) SelfTest(selfTest *tsplArgs.TSelfTest) *BasicTSPL {
	return b.AdvancedSelfTest(selfTest)
}

// SelfTestRun 运行自检（简化方法）
func (b *BasicTSPL) SelfTestRun() *BasicTSPL {
	selfTest := tsplArgs.NewTSelfTest()
	return b.AdvancedSelfTest(selfTest)
}

// Execute 执行当前命令
func (b *BasicTSPL) Execute() error {
	cmd := b.Command()
	data := cmd.Binary()
	return b.Write(data)
}

// GetPrinter 获取打印机类型
func (b *BasicTSPL) GetPrinter() types.TSPLPrinter {
	return b.printer
}

// IsConnected 检查设备是否连接
func (b *BasicTSPL) IsConnected() bool {
	return b.connectedDevice.ConnectionState() == "CONNECTED"
}

// String 返回当前命令的字符串表示
func (b *BasicTSPL) String() string {
	return b.commander.String()
}

// Hex 返回当前命令的十六进制表示
func (b *BasicTSPL) Hex() string {
	cmd := b.Command()
	return cmd.Hex()
}

// Binary 返回当前命令的二进制数据
func (b *BasicTSPL) Binary() []byte {
	cmd := b.Command()
	return cmd.Binary()
}

// safeCheck 安全检查
func (b *BasicTSPL) safeCheck() error {
	if !b.IsConnected() {
		return fmt.Errorf("device is not connected")
	}
	return nil
}

// ==================== TSPL 简化设计方案 ====================
// 设计原则：
// 1. 简单参数：通过快捷方法直接设置TSPL指令 (推荐使用)
// 2. 复杂命令：通过构造参数对象的方式添加 (高级用法)

// ================ 复杂命令 - 使用参数对象构造 ================
// 这些方法用于复杂的命令，需要多个参数配置时使用

// AdvancedSize 高级页面尺寸设置 - 使用参数对象构造
func (b *BasicTSPL) AdvancedSize(size *tsplArgs.TSize) *BasicTSPL {
	clause := size.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedGap 高级间隙设置 - 使用参数对象构造
func (b *BasicTSPL) AdvancedGap(gap *tsplArgs.TGap) *BasicTSPL {
	clause := gap.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedDirection 高级打印方向设置 - 使用参数对象构造
func (b *BasicTSPL) AdvancedDirection(direction *tsplArgs.TDirection) *BasicTSPL {
	clause := direction.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedText 高级文本 - 使用参数对象构造
func (b *BasicTSPL) AdvancedText(text *tsplArgs.TText) *BasicTSPL {
	clause := text.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLine 高级线条 - 使用参数对象构造
func (b *BasicTSPL) AdvancedLine(line *tsplArgs.TLine) *BasicTSPL {
	clause := line.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBar 高级矩形条 - 使用参数对象构造
func (b *BasicTSPL) AdvancedBar(bar *tsplArgs.TBar) *BasicTSPL {
	clause := bar.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBox 高级矩形框 - 使用参数对象构造
func (b *BasicTSPL) AdvancedBox(box *tsplArgs.TBox) *BasicTSPL {
	clause := box.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedCircle 高级圆形 - 使用参数对象构造
func (b *BasicTSPL) AdvancedCircle(circle *tsplArgs.TCircle) *BasicTSPL {
	clause := circle.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBarCode 高级条码 - 使用参数对象构造
func (b *BasicTSPL) AdvancedBarCode(barCode *tsplArgs.TBarCode) *BasicTSPL {
	clause := barCode.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedQRCode 高级二维码 - 使用参数对象构造
func (b *BasicTSPL) AdvancedQRCode(qrCode *tsplArgs.TQRCode) *BasicTSPL {
	clause := qrCode.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPrint 高级打印 - 使用参数对象构造
func (b *BasicTSPL) AdvancedPrint(print *tsplArgs.TPrint) *BasicTSPL {
	clause := print.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedStatus 高级状态查询 - 使用参数对象构造
func (b *BasicTSPL) AdvancedStatus(status *tsplArgs.TStatus) *BasicTSPL {
	clause := status.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedSN 高级序列号查询 - 使用参数对象构造
func (b *BasicTSPL) AdvancedSN(sn *tsplArgs.TSN) *BasicTSPL {
	clause := sn.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedVersionQuery 高级版本查询 - 使用参数对象构造
func (b *BasicTSPL) AdvancedVersionQuery(version *tsplArgs.TVersion) *BasicTSPL {
	clause := version.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedVersions 高级多版本查询 - 使用参数对象构造
func (b *BasicTSPL) AdvancedVersions(versions *tsplArgs.TVersions) *BasicTSPL {
	clause := versions.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedModels 高级型号查询 - 使用参数对象构造
func (b *BasicTSPL) AdvancedModels(models *tsplArgs.TModels) *BasicTSPL {
	clause := models.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBatteryVolume 高级电池电量查询 - 使用参数对象构造
func (b *BasicTSPL) AdvancedBatteryVolume(battery *tsplArgs.TBatteryVolume) *BasicTSPL {
	clause := battery.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedReadState 高级状态读取 - 使用参数对象构造
func (b *BasicTSPL) AdvancedReadState(readState *tsplArgs.TReadState) *BasicTSPL {
	clause := readState.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedSelfTest 高级自检 - 使用参数对象构造
func (b *BasicTSPL) AdvancedSelfTest(selfTest *tsplArgs.TSelfTest) *BasicTSPL {
	clause := selfTest.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 链式调用示例方法 ================

// QuickSetup 快速设置TSPL打印机
func (b *BasicTSPL) QuickSetup(width, height float64) *BasicTSPL {
	return b.SetSize(width, height). // 设置页面尺寸
						SetGap(2, 0).    // 设置间隙
						SetDirection(0). // 设置方向
						SetSpeed(4).     // 设置速度
						SetDensity(8).   // 设置浓度
						CLS()            // 清空缓冲区
}

// QuickLabel 快速创建标签
func (b *BasicTSPL) QuickLabel(width, height float64, gap float64) *BasicTSPL {
	return b.SetSize(width, height).
		SetGap(gap, 0).
		CLS()
}

// QuickTextLabel 快速创建文本标签
func (b *BasicTSPL) QuickTextLabel(width, height float64, text string) *BasicTSPL {
	return b.QuickLabel(width, height, 2).
		AddText(10, 10, text, types.TSS24).
		PrintSingle()
}

// QuickBarcodeLabel 快速创建条码标签
func (b *BasicTSPL) QuickBarcodeLabel(width, height float64, barcode string) *BasicTSPL {
	return b.QuickLabel(width, height, 2).
		AddBarCode(10, 50, "128", barcode, 50).
		AddText(10, 10, barcode, types.TSS16).
		PrintSingle()
}

// ==================== 快捷指令方法 ====================
// 以下方法提供快捷的指令添加功能，无需手动创建参数对象

// ================ 页面设置快捷方法 ================

// SetSize 快捷设置页面尺寸
func (b *BasicTSPL) SetSize(width, height float64) *BasicTSPL {
	size := tsplArgs.NewTSize().SetSize(width, height)
	return b.Size(size)
}

// SetGap 快捷设置标签间距
func (b *BasicTSPL) SetGap(gap, offset float64) *BasicTSPL {
	gapArg := tsplArgs.NewTGap().SetGap(gap, offset)
	return b.Gap(gapArg)
}

// SetDirection 快捷设置打印方向
func (b *BasicTSPL) SetDirection(direction int) *BasicTSPL {
	directionArg := tsplArgs.NewTDirection().SetDirection(direction)
	return b.Direction(directionArg)
}

// ================ 设置快捷方法 ================

// SetSpeed 快捷设置打印速度
func (b *BasicTSPL) SetSpeed(speed int) *BasicTSPL {
	speedArg := tsplArgs.NewTSpeed().SetSpeed(speed)
	clause := speedArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetDensity 快捷设置打印浓度
func (b *BasicTSPL) SetDensity(density int) *BasicTSPL {
	densityArg := tsplArgs.NewTDensity().SetDensity(density)
	clause := densityArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetReverse 快捷设置反向打印
func (b *BasicTSPL) SetReverse(enable bool) *BasicTSPL {
	reverseArg := tsplArgs.NewTReverse().SetEnable(enable)
	clause := reverseArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetContinuous 快捷设置连续模式
func (b *BasicTSPL) SetContinuous() *BasicTSPL {
	continuousArg := tsplArgs.NewTContinuous()
	clause := continuousArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetAutoDot 快捷设置自动点阵
func (b *BasicTSPL) SetAutoDot(enable bool) *BasicTSPL {
	autoDotArg := tsplArgs.NewTAutoDot().SetEnable(enable)
	clause := autoDotArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetBlack 快捷设置黑标
func (b *BasicTSPL) SetBlack(height, offset int) *BasicTSPL {
	blackArg := tsplArgs.NewTBlack().SetHeight(height).SetOffset(offset)
	clause := blackArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 文本快捷方法 ================

// AddText 快捷添加文本
func (b *BasicTSPL) AddText(x, y int, content string, font types.Font) *BasicTSPL {
	text := tsplArgs.NewTText().
		SetPosition(x, y).
		SetContent(content).
		SetFont(font)
	return b.Text(text)
}

// AddTextWithRotation 快捷添加带旋转的文本
func (b *BasicTSPL) AddTextWithRotation(x, y int, content string, font types.Font, rotation types.Rotation) *BasicTSPL {
	text := tsplArgs.NewTText().
		SetPosition(x, y).
		SetContent(content).
		SetFont(font).
		SetRotation(rotation)
	return b.Text(text)
}

// AddTextWithMulti 快捷添加带放大倍数的文本
func (b *BasicTSPL) AddTextWithMulti(x, y int, content string, font types.Font, xMulti, yMulti int) *BasicTSPL {
	text := tsplArgs.NewTText().
		SetPosition(x, y).
		SetContent(content).
		SetFont(font).
		SetMulti(xMulti, yMulti)
	return b.Text(text)
}

// ================ 图形快捷方法 ================

// AddLine 快捷添加线条
func (b *BasicTSPL) AddLine(x1, y1, x2, y2 int) *BasicTSPL {
	line := tsplArgs.NewTLine().SetLine(x1, y1, x2, y2)
	return b.Line(line)
}

// AddBar 快捷添加矩形条
func (b *BasicTSPL) AddBar(x, y, width, height int) *BasicTSPL {
	bar := tsplArgs.NewTBar().SetBar(x, y, width, height)
	return b.Bar(bar)
}

// AddBox 快捷添加矩形框
func (b *BasicTSPL) AddBox(x, y, xEnd, yEnd, thickness int) *BasicTSPL {
	box := tsplArgs.NewTBox().SetBox(x, y, xEnd, yEnd, thickness)
	return b.Box(box)
}

// AddCircle 快捷添加圆形
func (b *BasicTSPL) AddCircle(x, y, radius, thickness int) *BasicTSPL {
	circle := tsplArgs.NewTCircle().SetCircle(x, y, radius, thickness)
	return b.Circle(circle)
}

// AddEllipse 快捷添加椭圆
func (b *BasicTSPL) AddEllipse(x, y, width, height int) *BasicTSPL {
	ellipse := tsplArgs.NewTEllipse().SetEllipse(x, y, width, height)
	clause := ellipse.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 条码快捷方法 ================

// AddBarCode 快捷添加条码
func (b *BasicTSPL) AddBarCode(x, y int, codeType, content string, height int) *BasicTSPL {
	barcode := tsplArgs.NewTBarCode().
		SetPosition(x, y).
		SetCodeType(codeType).
		SetContent(content).
		SetHeight(height)
	return b.BarCode(barcode)
}

// AddBarCodeWithRotation 快捷添加带旋转的条码
func (b *BasicTSPL) AddBarCodeWithRotation(x, y int, codeType, content string, height int, rotation types.Rotation) *BasicTSPL {
	barcode := tsplArgs.NewTBarCode().
		SetPosition(x, y).
		SetCodeType(codeType).
		SetContent(content).
		SetHeight(height).
		SetRotation(rotation)
	return b.BarCode(barcode)
}

// AddQRCode 快捷添加二维码
func (b *BasicTSPL) AddQRCode(x, y int, content string, cellWidth int) *BasicTSPL {
	qrcode := tsplArgs.NewTQRCode().
		SetPosition(x, y).
		SetContent(content).
		SetCellWidth(cellWidth)
	return b.QRCode(qrcode)
}

// AddQRCodeWithLevel 快捷添加带纠错等级的二维码
func (b *BasicTSPL) AddQRCodeWithLevel(x, y int, content string, cellWidth int, eccLevel string) *BasicTSPL {
	qrcode := tsplArgs.NewTQRCode().
		SetPosition(x, y).
		SetContent(content).
		SetCellWidth(cellWidth).
		SetECCLevel(eccLevel)
	return b.QRCode(qrcode)
}

// ================ 布局快捷方法 ================

// SetLabel 快捷设置标签
func (b *BasicTSPL) SetLabel(height, offset int) *BasicTSPL {
	label := tsplArgs.NewTLabel().SetHeight(height).SetOffset(offset)
	clause := label.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetRibbon 快捷设置色带
func (b *BasicTSPL) SetRibbon(enable bool) *BasicTSPL {
	ribbon := tsplArgs.NewTRibbon().SetEnable(enable)
	clause := ribbon.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetOffset 快捷设置偏移
func (b *BasicTSPL) SetOffset(offset float64) *BasicTSPL {
	offsetArg := tsplArgs.NewTOffset().SetOffset(offset)
	clause := offsetArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetShift 快捷设置位移
func (b *BasicTSPL) SetShift(shift int) *BasicTSPL {
	shiftArg := tsplArgs.NewTShift().SetShift(shift)
	clause := shiftArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetReference 快捷设置参考点
func (b *BasicTSPL) SetReference(x, y int) *BasicTSPL {
	reference := tsplArgs.NewTReference().SetReference(x, y)
	clause := reference.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 色带控制快捷方法 ================

// SetPeel 快捷设置撕纸
func (b *BasicTSPL) SetPeel(enable bool) *BasicTSPL {
	peel := tsplArgs.NewTPeel().SetEnable(enable)
	clause := peel.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetTear 快捷设置切纸
func (b *BasicTSPL) SetTear(enable bool) *BasicTSPL {
	tear := tsplArgs.NewTTear().SetEnable(enable)
	clause := tear.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetRibbonEnd 快捷设置色带结束
func (b *BasicTSPL) SetRibbonEnd(action string) *BasicTSPL {
	ribbonEnd := tsplArgs.NewTSetRibbonEnd().SetAction(action)
	clause := ribbonEnd.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetOffTime 快捷设置关机时间
func (b *BasicTSPL) SetOffTime(minutes int) *BasicTSPL {
	offTime := tsplArgs.NewTSetOffTime().SetMinutes(minutes)
	clause := offTime.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 高级图形快捷方法 ================

// AddBline 快捷添加黑线
func (b *BasicTSPL) AddBline(height, offset int) *BasicTSPL {
	bline := tsplArgs.NewTBline().SetBline(height, offset)
	clause := bline.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AddTextBox 快捷添加文本框
func (b *BasicTSPL) AddTextBox(x, y, width, height int) *BasicTSPL {
	textBox := tsplArgs.NewTTextBox().SetTextBox(x, y, width, height)
	clause := textBox.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 图片快捷方法 ================

// AddImage 快捷添加图片（使用图片数据）
func (b *BasicTSPL) AddImage(x, y int, imageData []byte) *BasicTSPL {
	image := tsplArgs.NewTImage().SetPosition(x, y).SetImageData(imageData)
	clause := image.Clause()
	b.commander.PushText(clause.String())
	return b
}

// PutImage 快捷放置图片
func (b *BasicTSPL) PutImage(x, y int, filename string) *BasicTSPL {
	putImage := tsplArgs.NewTPutImage().SetPosition(x, y).SetImageName(filename)
	clause := putImage.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 打印快捷方法 ================

// PrintCopies 快捷打印指定份数
func (b *BasicTSPL) PrintCopies(copies int) *BasicTSPL {
	print := tsplArgs.NewTPrint().SetCopies(copies)
	return b.Print(print)
}

// PrintSingle 快捷打印单份
func (b *BasicTSPL) PrintSingle() *BasicTSPL {
	return b.PrintCopies(1)
}

// ================ 控制快捷方法 ================

// Cut 快捷切纸
func (b *BasicTSPL) Cut() *BasicTSPL {
	cut := tsplArgs.NewTCut()
	clause := cut.Clause()
	b.commander.PushText(clause.String())
	return b
}

// CleanBmpFlash 快捷清理BMP Flash
func (b *BasicTSPL) CleanBmpFlash() *BasicTSPL {
	clean := tsplArgs.NewTCleanBmpFlash()
	clause := clean.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 查询快捷方法 ================

// GetRibbonEnd 快捷查询色带结束状态
func (b *BasicTSPL) GetRibbonEnd() *BasicTSPL {
	getRibbonEnd := tsplArgs.NewTGetRibbonEnd()
	clause := getRibbonEnd.Clause()
	b.commander.PushText(clause.String())
	return b
}

// GetOffTime 快捷查询关机时间
func (b *BasicTSPL) GetOffTime() *BasicTSPL {
	getOffTime := tsplArgs.NewTGetOffTime()
	clause := getOffTime.Clause()
	b.commander.PushText(clause.String())
	return b
}
