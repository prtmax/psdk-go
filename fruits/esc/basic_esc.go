package esc

import (
	"bytes"
	"fmt"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	fatherArgs "github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/command"
	fatherTypes "github.com/prtmax/psdk-go/frame/father/types"
	escArgs "github.com/prtmax/psdk-go/fruits/esc/args"
	"github.com/prtmax/psdk-go/fruits/esc/types"
)

var (
	escProtocolHeader = []byte{0x10, 0xFF, 0xFE, 0x01}
	escProtocolFooter = []byte{0x10, 0xFF, 0xFE, 0x45}
	escDefaultTail    = []byte{0x0D, 0x0A}
)

type escProtocolCommand struct {
	inner command.Command
}

func (c *escProtocolCommand) Binary() []byte {
	raw := c.inner.Binary()
	for bytes.HasSuffix(raw, escDefaultTail) {
		raw = raw[:len(raw)-len(escDefaultTail)]
	}

	// 检查raw是否已经以escProtocolHeader开头（避免重复包头）
	// 如果raw已包含包头，则直接添加包尾；否则前后都添加
	var packet []byte
	if bytes.HasPrefix(raw, escProtocolHeader) {
		// raw已包含包头，只需添加包尾
		packet = make([]byte, 0, len(raw)+len(escProtocolFooter))
		packet = append(packet, raw...)
	} else {
		// raw不包含包头，前后都添加
		packet = make([]byte, 0, len(escProtocolHeader)+len(raw)+len(escProtocolFooter))
		packet = append(packet, escProtocolHeader...)
		packet = append(packet, raw...)
	}
	packet = append(packet, escProtocolFooter...)
	return packet
}

func (c *escProtocolCommand) String() string {
	return string(c.Binary())
}

func (c *escProtocolCommand) Hex() string {
	return c.HexWithOption(fatherTypes.DefOutput())
}

func (c *escProtocolCommand) HexWithOption(option fatherTypes.HexOutput) string {
	return option.Output(c.Binary())
}

// BasicESC ESC基础实现
type BasicESC struct {
	connectedDevice basic.ConnectedDevice
	printer         types.ESCPrinter
	commander       *command.Commander
	version         string
	author          string
	variables       map[string]string
}

// NewBasicESC 创建新的基础ESC实例
func NewBasicESC(device basic.ConnectedDevice, printer types.ESCPrinter) *BasicESC {
	if device == nil {
		panic("connectedDevice is required")
	}

	return &BasicESC{
		connectedDevice: device,
		printer:         printer,
		commander:       command.MakeCommanderWithNewline(false), // 禁用自动换行，与Java版本一致
		version:         "1.0.0",
		author:          "PSDK Go Team",
		variables:       make(map[string]string),
	}
}

// Version 获取SDK版本
func (b *BasicESC) Version() string {
	return b.version
}

// Author 获取SDK作者
func (b *BasicESC) Author() string {
	return b.author
}

// Variable 设置变量
func (b *BasicESC) Variable(name string, value string) *BasicESC {
	b.variables[name] = value
	b.commander.Variable(name, value)
	return b
}

// Raw 添加原始命令
func (b *BasicESC) Raw(raw *fatherArgs.Raw) *BasicESC {
	b.commander.PushRaw(raw)
	return b
}

// Commander 获取命令构建器
func (b *BasicESC) Commander() *command.Commander {
	return b.commander
}

// Command 获取当前命令
func (b *BasicESC) Command() command.Command {
	return &escProtocolCommand{inner: b.commander.Command()}
}

// ConnectedDevice 获取连接设备
func (b *BasicESC) ConnectedDevice() basic.ConnectedDevice {
	return b.connectedDevice
}

// Write 写入数据
func (b *BasicESC) Write(data []byte) error {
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
func (b *BasicESC) Read() ([]byte, error) {
	return b.connectedDevice.Read()
}

// Clear 清空命令
func (b *BasicESC) Clear() *BasicESC {
	b.commander.Clear()
	return b
}

// LineDot 走纸命令 - 简化版本，直接传入点数
func (b *BasicESC) LineDot(dot int) *BasicESC {
	return b.FeedDots(dot)
}

// BackLineDot 回纸命令 - 简化版本，直接传入点数
func (b *BasicESC) BackLineDot(dot int) *BasicESC {
	return b.BackFeedDots(dot)
}

// Line 绘制线条 - 使用参数对象构造
func (b *BasicESC) Line(line *escArgs.ELine) *BasicESC {
	return b.AdvancedLine(line)
}

// Thickness 设置线条粗细 - 使用参数对象构造
func (b *BasicESC) Thickness(thickness *escArgs.EThickness) *BasicESC {
	return b.AdvancedThickness(thickness)
}

// Enable 使能打印机 - 简化版本
func (b *BasicESC) Enable() *BasicESC {
	return b.EnablePrinter()
}

// Cut 切纸 - 简化版本
func (b *BasicESC) Cut() *BasicESC {
	return b.CutPaper()
}

// BatteryVolume 查询电池电量 - 简化版本
func (b *BasicESC) BatteryVolume() *BasicESC {
	return b.QueryBattery()
}

// State 查询状态 - 简化版本
func (b *BasicESC) State() *BasicESC {
	return b.QueryState()
}

// SN 查询序列号 - 简化版本
func (b *BasicESC) SN() *BasicESC {
	return b.QuerySN()
}

// VersionQuery 查询版本 - 简化版本
func (b *BasicESC) VersionQuery() *BasicESC {
	return b.QueryVersion()
}

// Image 添加图片 - 使用参数对象构造
func (b *BasicESC) Image(image *escArgs.EImage) *BasicESC {
	return b.AdvancedImage(image)
}

// ImageGray 添加灰度图片 - 使用参数对象构造
func (b *BasicESC) ImageGray(image *escArgs.EImageGray) *BasicESC {
	return b.AdvancedImageGray(image)
}

// Location 设置打印位置 - 使用参数对象构造
func (b *BasicESC) Location(location *escArgs.ELocation) *BasicESC {
	return b.AdvancedLocation(location)
}

// Position 设置位置 - 使用参数对象构造
func (b *BasicESC) Position(position *escArgs.EPosition) *BasicESC {
	return b.AdvancedPosition(position)
}

// Info 查询信息 - 简化版本
func (b *BasicESC) Info() *BasicESC {
	return b.QueryInfo()
}

// Mac 查询MAC地址 - 简化版本
func (b *BasicESC) Mac() *BasicESC {
	return b.QueryMac()
}

// Name 查询名称 - 简化版本
func (b *BasicESC) Name() *BasicESC {
	return b.QueryName()
}

// Model 查询型号 - 简化版本
func (b *BasicESC) Model() *BasicESC {
	return b.QueryModel()
}

// PrinterVersion 查询打印机版本 - 简化版本
func (b *BasicESC) PrinterVersion() *BasicESC {
	return b.QueryPrinterVersion()
}

// PaperType 设置纸张类型 - 使用参数对象构造
func (b *BasicESC) PaperType(paperType *escArgs.EPaperType) *BasicESC {
	return b.AdvancedPaperType(paperType)
}

// PaperTypeQ3 查询Q3纸张类型 - 简化版本
func (b *BasicESC) PaperTypeQ3() *BasicESC {
	return b.QueryPaperTypeQ3()
}

// GetPaperTypeQ3 获取Q3纸张类型 - 简化版本
func (b *BasicESC) GetPaperTypeQ3() *BasicESC {
	return b.GetPaperTypeQ3Info()
}

// LearnLabelGap 学习标签间隙 - 简化版本
func (b *BasicESC) LearnLabelGap() *BasicESC {
	return b.LearnGap()
}

// NfcUID 查询NFC UID - 简化版本
func (b *BasicESC) NfcUID() *BasicESC {
	return b.QueryNfcUID()
}

// NfcPaper 查询NFC纸张 - 简化版本
func (b *BasicESC) NfcPaper() *BasicESC {
	return b.QueryNfcPaper()
}

// NfcUsedLength 查询NFC已用长度 - 简化版本
func (b *BasicESC) NfcUsedLength() *BasicESC {
	return b.QueryNfcUsedLength()
}

// NfcRestLength 查询NFC剩余长度 - 简化版本
func (b *BasicESC) NfcRestLength() *BasicESC {
	return b.QueryNfcRestLength()
}

// SetCurrentTime 设置当前时间 - 使用参数对象构造
func (b *BasicESC) SetCurrentTime(time *escArgs.ESetCurrentTime) *BasicESC {
	return b.AdvancedSetCurrentTime(time)
}

// SetShutdownTime 设置关机时间 - 使用参数对象构造
func (b *BasicESC) SetShutdownTime(time *escArgs.ESetShutdownTime) *BasicESC {
	return b.AdvancedSetShutdownTime(time)
}

// GetShutdownTime 获取关机时间 - 简化版本
func (b *BasicESC) GetShutdownTime() *BasicESC {
	return b.QueryShutdownTime()
}

// Wakeup 唤醒 - 简化版本
func (b *BasicESC) Wakeup() *BasicESC {
	return b.WakeupPrinter()
}

// EnableGray 启用灰度 - 使用参数对象构造
func (b *BasicESC) EnableGray(enable *escArgs.EEnableGray) *BasicESC {
	return b.AdvancedEnableGray(enable)
}

// StopJob 停止作业 - 简化版本
func (b *BasicESC) StopJob() *BasicESC {
	return b.StopPrinting()
}

// LineDotCut 点行进纸并切纸 - 使用参数对象构造
func (b *BasicESC) LineDotCut(cut *escArgs.ELineDotCut) *BasicESC {
	return b.AdvancedLineDotCut(cut)
}

// BTType 设置蓝牙类型 - 使用参数对象构造
func (b *BasicESC) BTType(btType *escArgs.EBTType) *BasicESC {
	return b.AdvancedBTType(btType)
}

// NN 设置NN参数 - 使用参数对象构造
func (b *BasicESC) NN(nn *escArgs.ENN) *BasicESC {
	return b.AdvancedNN(nn)
}

// Execute 执行当前命令
func (b *BasicESC) Execute() error {
	cmd := b.Command()
	data := cmd.Binary()
	return b.Write(data)
}

// GetPrinter 获取打印机类型
func (b *BasicESC) GetPrinter() types.ESCPrinter {
	return b.printer
}

// IsConnected 检查设备是否连接
func (b *BasicESC) IsConnected() bool {
	return b.connectedDevice.ConnectionState() == "CONNECTED"
}

// String 返回当前命令的字符串表示
func (b *BasicESC) String() string {
	return b.commander.String()
}

// Hex 返回当前命令的十六进制表示
func (b *BasicESC) Hex() string {
	cmd := b.Command()
	return cmd.Hex()
}

// Binary 返回当前命令的二进制数据
func (b *BasicESC) Binary() []byte {
	cmd := b.Command()
	return cmd.Binary()
}

// safeCheck 安全检查
func (b *BasicESC) safeCheck() error {
	if !b.IsConnected() {
		return fmt.Errorf("device is not connected")
	}
	return nil
}

// ==================== ESC 简化设计方案 ====================
// 设计原则：
// 1. 简单参数：通过快捷方法直接设置ESC指令 (推荐使用)
// 2. 复杂命令：通过构造参数对象的方式添加 (高级用法)

// ================ 简单参数快捷指令 ================

// FeedDots 快捷进纸 - 直接传入点数
func (b *BasicESC) FeedDots(dots int) *BasicESC {
	lineDot := escArgs.NewELineDot().SetDot(dots)
	clause := lineDot.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// BackFeedDots 快捷回纸 - 直接传入点数
func (b *BasicESC) BackFeedDots(dots int) *BasicESC {
	backLineDot := escArgs.NewEBackLineDot().SetDot(dots)
	clause := backLineDot.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// SetThickness 快捷设置线条粗细 - 直接传入粗细值(1-8)
func (b *BasicESC) SetThickness(thickness int) *BasicESC {
	thicknessArg := escArgs.NewEThickness().SetThickness(thickness)
	clause := thicknessArg.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// DrawLine 快捷绘制线条 - 直接传入坐标
func (b *BasicESC) DrawLine(x, y int) *BasicESC {
	line := escArgs.NewELine().SetPosition(x, y)
	clause := line.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// SetLocation 快捷设置打印位置 - 直接传入位置
func (b *BasicESC) SetLocation(location escArgs.Location) *BasicESC {
	locationArg := escArgs.NewELocation().SetLocation(location)
	clause := locationArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetPosition 快捷设置位置 - 直接传入坐标
func (b *BasicESC) SetPosition(x, y int) *BasicESC {
	position := escArgs.NewEPosition().SetPosition(x, y)
	clause := position.Clause()
	b.commander.PushText(clause.String())
	return b
}

// LeftAlign 快捷左对齐
func (b *BasicESC) LeftAlign() *BasicESC {
	return b.SetLocation(escArgs.LocationLeft)
}

// CenterAlign 快捷居中对齐
func (b *BasicESC) CenterAlign() *BasicESC {
	return b.SetLocation(escArgs.LocationCenter)
}

// RightAlign 快捷右对齐
func (b *BasicESC) RightAlign() *BasicESC {
	return b.SetLocation(escArgs.LocationRight)
}

// EnablePrinter 快捷使能打印机
func (b *BasicESC) EnablePrinter() *BasicESC {
	enable := escArgs.NewEEnable()
	clause := enable.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// CutPaper 快捷切纸
func (b *BasicESC) CutPaper() *BasicESC {
	cut := escArgs.NewECut()
	clause := cut.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// QueryBattery 快捷查询电池电量
func (b *BasicESC) QueryBattery() *BasicESC {
	battery := escArgs.NewEBatteryVolume()
	clause := battery.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryState 快捷查询状态
func (b *BasicESC) QueryState() *BasicESC {
	state := escArgs.NewEState()
	clause := state.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QuerySN 快捷查询序列号
func (b *BasicESC) QuerySN() *BasicESC {
	sn := escArgs.NewESN()
	clause := sn.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// QueryVersion 快捷查询版本
func (b *BasicESC) QueryVersion() *BasicESC {
	version := escArgs.NewEVersion()
	clause := version.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// QueryInfo 快捷查询信息
func (b *BasicESC) QueryInfo() *BasicESC {
	info := escArgs.NewEInfo()
	clause := info.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// QueryMac 快捷查询MAC地址
func (b *BasicESC) QueryMac() *BasicESC {
	mac := escArgs.NewEMac()
	clause := mac.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// QueryName 快捷查询名称
func (b *BasicESC) QueryName() *BasicESC {
	name := escArgs.NewEName()
	clause := name.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryModel 快捷查询型号
func (b *BasicESC) QueryModel() *BasicESC {
	model := escArgs.NewEModel()
	clause := model.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryPrinterVersion 快捷查询打印机版本
func (b *BasicESC) QueryPrinterVersion() *BasicESC {
	version := escArgs.NewEPrinterVersion()
	clause := version.Clause()
	b.commander.PushText(clause.String())
	return b
}

// WakeupPrinter 快捷唤醒打印机
func (b *BasicESC) WakeupPrinter() *BasicESC {
	wakeup := escArgs.NewEWakeup()
	clause := wakeup.Clause()
	b.commander.PushText(clause.String())
	return b
}

// StopPrinting 快捷停止打印
func (b *BasicESC) StopPrinting() *BasicESC {
	stop := escArgs.NewEStopJob()
	clause := stop.Clause()
	b.commander.PushText(clause.String())
	return b
}

// LearnGap 快捷学习标签间隙
func (b *BasicESC) LearnGap() *BasicESC {
	learn := escArgs.NewELearnLabelGap()
	clause := learn.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryNfcUID 快捷查询NFC UID
func (b *BasicESC) QueryNfcUID() *BasicESC {
	nfc := escArgs.NewENfcUID()
	clause := nfc.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryNfcPaper 快捷查询NFC纸张
func (b *BasicESC) QueryNfcPaper() *BasicESC {
	nfc := escArgs.NewENfcPaper()
	clause := nfc.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryNfcUsedLength 快捷查询NFC已用长度
func (b *BasicESC) QueryNfcUsedLength() *BasicESC {
	nfc := escArgs.NewENfcUsedLength()
	clause := nfc.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryNfcRestLength 快捷查询NFC剩余长度
func (b *BasicESC) QueryNfcRestLength() *BasicESC {
	nfc := escArgs.NewENfcRestLength()
	clause := nfc.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryPaperTypeQ3 快捷查询Q3纸张类型
func (b *BasicESC) QueryPaperTypeQ3() *BasicESC {
	paperType := escArgs.NewEPaperTypeQ3()
	clause := paperType.Clause()
	b.commander.PushText(clause.String())
	return b
}

// GetPaperTypeQ3Info 快捷获取Q3纸张类型信息
func (b *BasicESC) GetPaperTypeQ3Info() *BasicESC {
	paperType := escArgs.NewEGetPaperTypeQ3()
	clause := paperType.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryShutdownTime 快捷查询关机时间
func (b *BasicESC) QueryShutdownTime() *BasicESC {
	time := escArgs.NewEGetShutdownTime()
	clause := time.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 复杂命令 - 使用参数对象构造 ================
// 这些方法用于复杂的命令，需要多个参数配置时使用

// AdvancedLineDot 高级进纸 - 使用参数对象构造
func (b *BasicESC) AdvancedLineDot(dot int) *BasicESC {
	lineDot := escArgs.NewELineDot().SetDot(dot)
	clause := lineDot.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// AdvancedBackLineDot 高级回纸 - 使用参数对象构造
func (b *BasicESC) AdvancedBackLineDot(dot int) *BasicESC {
	backLineDot := escArgs.NewEBackLineDot().SetDot(dot)
	clause := backLineDot.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// AdvancedLine 高级线条 - 使用参数对象构造
func (b *BasicESC) AdvancedLine(line *escArgs.ELine) *BasicESC {
	clause := line.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// AdvancedThickness 高级线条粗细 - 使用参数对象构造
func (b *BasicESC) AdvancedThickness(thickness *escArgs.EThickness) *BasicESC {
	clause := thickness.Clause()
	b.commander.PushBinaryWithNewline([]byte(clause.String()), false)
	return b
}

// AdvancedLocation 高级打印位置 - 使用参数对象构造
func (b *BasicESC) AdvancedLocation(location *escArgs.ELocation) *BasicESC {
	clause := location.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPosition 高级位置设置 - 使用参数对象构造
func (b *BasicESC) AdvancedPosition(position *escArgs.EPosition) *BasicESC {
	clause := position.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedImage 高级图片 - 使用参数对象构造
func (b *BasicESC) AdvancedImage(image *escArgs.EImage) *BasicESC {
	clause := image.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedImageGray 高级灰度图片 - 使用参数对象构造
func (b *BasicESC) AdvancedImageGray(image *escArgs.EImageGray) *BasicESC {
	clause := image.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPaperType 高级纸张类型 - 使用参数对象构造
func (b *BasicESC) AdvancedPaperType(paperType *escArgs.EPaperType) *BasicESC {
	clause := paperType.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedSetCurrentTime 高级设置当前时间 - 使用参数对象构造
func (b *BasicESC) AdvancedSetCurrentTime(time *escArgs.ESetCurrentTime) *BasicESC {
	clause := time.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedSetShutdownTime 高级设置关机时间 - 使用参数对象构造
func (b *BasicESC) AdvancedSetShutdownTime(time *escArgs.ESetShutdownTime) *BasicESC {
	clause := time.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedEnableGray 高级启用灰度 - 使用参数对象构造
func (b *BasicESC) AdvancedEnableGray(enable *escArgs.EEnableGray) *BasicESC {
	clause := enable.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLineDotCut 高级点行进纸并切纸 - 使用参数对象构造
func (b *BasicESC) AdvancedLineDotCut(cut *escArgs.ELineDotCut) *BasicESC {
	clause := cut.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBTType 高级设置蓝牙类型 - 使用参数对象构造
func (b *BasicESC) AdvancedBTType(btType *escArgs.EBTType) *BasicESC {
	clause := btType.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedNN 高级设置NN参数 - 使用参数对象构造
func (b *BasicESC) AdvancedNN(nn *escArgs.ENN) *BasicESC {
	clause := nn.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 链式调用示例方法 ================

// QuickSetup 快速设置ESC打印机
func (b *BasicESC) QuickSetup() *BasicESC {
	return b.EnablePrinter().
		SetThickness(1).
		CenterAlign()
}

// QuickFeedAndCut 快速进纸并切纸
func (b *BasicESC) QuickFeedAndCut(dots int) *BasicESC {
	return b.FeedDots(dots).
		CutPaper()
}
