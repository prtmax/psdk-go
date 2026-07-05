package pos

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	fatherArgs "github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/command"
	posArgs "github.com/prtmax/psdk-go/fruits/pos/args"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// BasicPOS POS基础实现
type BasicPOS struct {
	connectedDevice basic.ConnectedDevice
	printer         types.POSPrinter
	commander       *command.Commander
	version         string
	author          string
	variables       map[string]string
}

// NewBasicPOS 创建新的基础POS实例
func NewBasicPOS(device basic.ConnectedDevice, printer types.POSPrinter) *BasicPOS {
	if device == nil {
		panic("connectedDevice is required")
	}

	return &BasicPOS{
		connectedDevice: device,
		printer:         printer,
		commander:       command.MakeCommander(),
		version:         "1.0.0",
		author:          "PSDK Go Team",
		variables:       make(map[string]string),
	}
}

// Version 获取SDK版本
func (b *BasicPOS) Version() string {
	return b.version
}

// Author 获取SDK作者
func (b *BasicPOS) Author() string {
	return b.author
}

// Variable 设置变量
func (b *BasicPOS) Variable(name string, value string) *BasicPOS {
	b.variables[name] = value
	b.commander.Variable(name, value)
	return b
}

// Raw 添加原始命令
func (b *BasicPOS) Raw(raw *fatherArgs.Raw) *BasicPOS {
	b.commander.PushRaw(raw)
	return b
}

// Commander 获取命令构建器
func (b *BasicPOS) Commander() *command.Commander {
	return b.commander
}

// Command 获取当前命令
func (b *BasicPOS) Command() command.Command {
	return b.commander.Command()
}

// ConnectedDevice 获取连接设备
func (b *BasicPOS) ConnectedDevice() basic.ConnectedDevice {
	return b.connectedDevice
}

// Write 写入数据
func (b *BasicPOS) Write(data []byte) error {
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
func (b *BasicPOS) Read() ([]byte, error) {
	return b.connectedDevice.Read()
}

// Clear 清空命令
func (b *BasicPOS) Clear() *BasicPOS {
	b.commander.Clear()
	return b
}

// Page 进入页面模式 - 简化版本
func (b *BasicPOS) Page() *BasicPOS {
	return b.EnterPageMode()
}

// PageText 添加页面模式文本 - 使用参数对象构造
func (b *BasicPOS) PageText(text *posArgs.PPageText) *BasicPOS {
	return b.AdvancedPageText(text)
}

// BarCode 添加条码 - 使用参数对象构造
func (b *BasicPOS) BarCode(barCode *posArgs.PBarCode) *BasicPOS {
	return b.AdvancedBarCode(barCode)
}

// QRCode 添加二维码 - 使用参数对象构造
func (b *BasicPOS) QRCode(qrCode *posArgs.PQRCode) *BasicPOS {
	return b.AdvancedQRCode(qrCode)
}

// LF 换行 - 简化版本
func (b *BasicPOS) LF() *BasicPOS {
	return b.NewLine()
}

// CR 回车 - 简化版本
func (b *BasicPOS) CR() *BasicPOS {
	return b.CarriageReturn()
}

// Feed 进纸 - 使用参数对象构造
func (b *BasicPOS) Feed(feed *posArgs.PFeed) *BasicPOS {
	return b.AdvancedFeed(feed)
}

// LineDot 点行进纸 - 使用参数对象构造
func (b *BasicPOS) LineDot(lineDot *posArgs.PLineDot) *BasicPOS {
	return b.AdvancedLineDot(lineDot)
}

// Print 打印 - 简化版本
func (b *BasicPOS) Print() *BasicPOS {
	return b.PrintPage()
}

// Bold 设置加粗 - 使用参数对象构造
func (b *BasicPOS) Bold(bold *posArgs.PBold) *BasicPOS {
	return b.AdvancedBold(bold)
}

// Underline 设置下划线 - 使用参数对象构造
func (b *BasicPOS) Underline(underline *posArgs.PUnderline) *BasicPOS {
	return b.AdvancedUnderline(underline)
}

// Double 设置双倍 - 使用参数对象构造
func (b *BasicPOS) Double(double *posArgs.PDouble) *BasicPOS {
	return b.AdvancedDouble(double)
}

// Reverse 设置反向 - 使用参数对象构造
func (b *BasicPOS) Reverse(reverse *posArgs.PReverse) *BasicPOS {
	return b.AdvancedReverse(reverse)
}

// Font 设置字体 - 使用参数对象构造
func (b *BasicPOS) Font(font *posArgs.PFont) *BasicPOS {
	return b.AdvancedFont(font)
}

// FontSize 设置字体大小 - 使用参数对象构造
func (b *BasicPOS) FontSize(fontSize *posArgs.PFontSize) *BasicPOS {
	return b.AdvancedFontSize(fontSize)
}

// CharSpace 设置字符间距 - 使用参数对象构造
func (b *BasicPOS) CharSpace(charSpace *posArgs.PCharSpace) *BasicPOS {
	return b.AdvancedCharSpace(charSpace)
}

// LineSpace 设置行间距 - 使用参数对象构造
func (b *BasicPOS) LineSpace(lineSpace *posArgs.PLineSpace) *BasicPOS {
	return b.AdvancedLineSpace(lineSpace)
}

// Rotation 设置旋转 - 使用参数对象构造
func (b *BasicPOS) Rotation(rotation *posArgs.PRotation) *BasicPOS {
	return b.AdvancedRotation(rotation)
}

// AbsPosition 设置绝对位置 - 使用参数对象构造
func (b *BasicPOS) AbsPosition(position *posArgs.PAbsPosition) *BasicPOS {
	return b.AdvancedAbsPosition(position)
}

// RelPosition 设置相对位置 - 使用参数对象构造
func (b *BasicPOS) RelPosition(position *posArgs.PRelPosition) *BasicPOS {
	return b.AdvancedRelPosition(position)
}

// LeftMargin 设置左边距 - 使用参数对象构造
func (b *BasicPOS) LeftMargin(margin *posArgs.PLeftMargin) *BasicPOS {
	return b.AdvancedLeftMargin(margin)
}

// Location 设置位置 - 使用参数对象构造
func (b *BasicPOS) Location(location *posArgs.PLocation) *BasicPOS {
	return b.AdvancedLocation(location)
}

// PageBar 添加页面条码 - 使用参数对象构造
func (b *BasicPOS) PageBar(pageBar *posArgs.PPageBar) *BasicPOS {
	return b.AdvancedPageBar(pageBar)
}

// PageImage 添加页面图片 - 使用参数对象构造
func (b *BasicPOS) PageImage(pageImage *posArgs.PPageImage) *BasicPOS {
	return b.AdvancedPageImage(pageImage)
}

// PageTextBar 添加页面文本条码 - 使用参数对象构造
func (b *BasicPOS) PageTextBar(pageTextBar *posArgs.PPageTextBar) *BasicPOS {
	return b.AdvancedPageTextBar(pageTextBar)
}

// LineChar 添加行字符 - 使用参数对象构造
func (b *BasicPOS) LineChar(lineChar *posArgs.PLineChar) *BasicPOS {
	return b.AdvancedLineChar(lineChar)
}

// Line 添加线条 - 使用参数对象构造
func (b *BasicPOS) Line(line *posArgs.PLine) *BasicPOS {
	return b.AdvancedLine(line)
}

// PicFlash 添加Flash图片 - 使用参数对象构造
func (b *BasicPOS) PicFlash(picFlash *posArgs.PPicFlash) *BasicPOS {
	return b.AdvancedPicFlash(picFlash)
}

// BatteryVolume 查询电池电量 - 简化版本
func (b *BasicPOS) BatteryVolume() *BasicPOS {
	return b.QueryBattery()
}

// PageAdvanced 高级页面模式 - 使用参数对象构造
func (b *BasicPOS) PageAdvanced(page *posArgs.PPageAdvanced) *BasicPOS {
	return b.AdvancedPageAdvanced(page)
}

// ImageAdvanced 高级图片处理 - 使用参数对象构造
func (b *BasicPOS) ImageAdvanced(image *posArgs.PImageAdvanced) *BasicPOS {
	return b.AdvancedImageAdvanced(image)
}

// PageQRCodeAdvanced 高级页面二维码 - 使用参数对象构造
func (b *BasicPOS) PageQRCodeAdvanced(qr *posArgs.PPageQRCodeAdvanced) *BasicPOS {
	return b.AdvancedPageQRCodeAdvanced(qr)
}

// Execute 执行当前命令
func (b *BasicPOS) Execute() error {
	cmd := b.Command()
	data := cmd.Binary()
	return b.Write(data)
}

// GetPrinter 获取打印机类型
func (b *BasicPOS) GetPrinter() types.POSPrinter {
	return b.printer
}

// IsConnected 检查设备是否连接
func (b *BasicPOS) IsConnected() bool {
	return b.connectedDevice.ConnectionState() == "CONNECTED"
}

// String 返回当前命令的字符串表示
func (b *BasicPOS) String() string {
	return b.commander.String()
}

// Hex 返回当前命令的十六进制表示
func (b *BasicPOS) Hex() string {
	cmd := b.Command()
	return cmd.Hex()
}

// Binary 返回当前命令的二进制数据
func (b *BasicPOS) Binary() []byte {
	cmd := b.Command()
	return cmd.Binary()
}

// safeCheck 安全检查
func (b *BasicPOS) safeCheck() error {
	if !b.IsConnected() {
		return fmt.Errorf("device is not connected")
	}
	return nil
}

// ==================== POS 简化设计方案 ====================
// 设计原则：
// 1. 简单参数：通过快捷方法直接设置POS指令 (推荐使用)
// 2. 复杂命令：通过构造参数对象的方式添加 (高级用法)

// ================ 简单参数快捷指令 ================

// EnterPageMode 快捷进入页面模式
func (b *BasicPOS) EnterPageMode() *BasicPOS {
	page := posArgs.NewPPage()
	clause := page.Clause()
	b.commander.PushText(clause.String())
	return b
}

// PrintPage 快捷打印页面
func (b *BasicPOS) PrintPage() *BasicPOS {
	print := posArgs.NewPPrint()
	clause := print.Clause()
	b.commander.PushText(clause.String())
	return b
}

// FeedLines 快捷进纸 - 直接传入行数
func (b *BasicPOS) FeedLines(lines int) *BasicPOS {
	feed := posArgs.NewPFeed().SetLines(lines)
	clause := feed.Clause()
	b.commander.PushText(clause.String())
	return b
}

// FeedDots 快捷点行进纸 - 直接传入点数
func (b *BasicPOS) FeedDots(dots int) *BasicPOS {
	lineDot := posArgs.NewPLineDot().SetDots(dots)
	clause := lineDot.Clause()
	b.commander.PushText(clause.String())
	return b
}

// NewLine 快捷换行
func (b *BasicPOS) NewLine() *BasicPOS {
	lf := posArgs.NewPLF()
	clause := lf.Clause()
	b.commander.PushText(clause.String())
	return b
}

// CarriageReturn 快捷回车
func (b *BasicPOS) CarriageReturn() *BasicPOS {
	cr := posArgs.NewPCR()
	clause := cr.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetBold 快捷设置加粗 - 直接传入布尔值
func (b *BasicPOS) SetBold(enable bool) *BasicPOS {
	bold := posArgs.NewPBold().SetBold(enable)
	clause := bold.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetUnderline 快捷设置下划线 - 直接传入布尔值
func (b *BasicPOS) SetUnderline(enable bool) *BasicPOS {
	underline := posArgs.NewPUnderline().SetUnderline(enable)
	clause := underline.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetDouble 快捷设置双倍 - 直接传入宽度和高度布尔值
func (b *BasicPOS) SetDouble(width, height bool) *BasicPOS {
	double := posArgs.NewPDouble().SetDoubleWidth(width).SetDoubleHeight(height)
	clause := double.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetReverse 快捷设置反向 - 直接传入布尔值
func (b *BasicPOS) SetReverse(enable bool) *BasicPOS {
	reverse := posArgs.NewPReverse().SetReverse(enable)
	clause := reverse.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetFont 快捷设置字体 - 直接传入字体类型
func (b *BasicPOS) SetFont(fontType posArgs.FontType) *BasicPOS {
	font := posArgs.NewPFont().SetFont(fontType)
	clause := font.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetFontSize 快捷设置字体大小 - 直接传入大小值(0-7)
func (b *BasicPOS) SetFontSize(size int) *BasicPOS {
	fontSize := posArgs.NewPFontSize().SetSize(size)
	clause := fontSize.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetCharSpace 快捷设置字符间距 - 直接传入间距值
func (b *BasicPOS) SetCharSpace(space int) *BasicPOS {
	charSpace := posArgs.NewPCharSpace().SetSpace(space)
	clause := charSpace.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetLineSpace 快捷设置行间距 - 直接传入间距值
func (b *BasicPOS) SetLineSpace(space int) *BasicPOS {
	lineSpace := posArgs.NewPLineSpace().SetSpace(space)
	clause := lineSpace.Clause()
	b.commander.PushText(clause.String())
	return b
}

// SetRotation 快捷设置旋转 - 直接传入旋转角度
func (b *BasicPOS) SetRotation(rotation types.Rotation) *BasicPOS {
	rotationArg := posArgs.NewPRotation().SetRotation(rotation)
	clause := rotationArg.Clause()
	b.commander.PushText(clause.String())
	return b
}

// QueryBattery 快捷查询电池电量
func (b *BasicPOS) QueryBattery() *BasicPOS {
	battery := posArgs.NewPBatteryVolume()
	clause := battery.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 文本样式快捷方法 ================

// BoldOn 快捷开启加粗
func (b *BasicPOS) BoldOn() *BasicPOS {
	return b.SetBold(true)
}

// BoldOff 快捷关闭加粗
func (b *BasicPOS) BoldOff() *BasicPOS {
	return b.SetBold(false)
}

// UnderlineOn 快捷开启下划线
func (b *BasicPOS) UnderlineOn() *BasicPOS {
	return b.SetUnderline(true)
}

// UnderlineOff 快捷关闭下划线
func (b *BasicPOS) UnderlineOff() *BasicPOS {
	return b.SetUnderline(false)
}

// DoubleWidthOn 快捷开启双倍宽度
func (b *BasicPOS) DoubleWidthOn() *BasicPOS {
	return b.SetDouble(true, false)
}

// DoubleHeightOn 快捷开启双倍高度
func (b *BasicPOS) DoubleHeightOn() *BasicPOS {
	return b.SetDouble(false, true)
}

// DoubleSizeOn 快捷开启双倍大小
func (b *BasicPOS) DoubleSizeOn() *BasicPOS {
	return b.SetDouble(true, true)
}

// DoubleSizeOff 快捷关闭双倍大小
func (b *BasicPOS) DoubleSizeOff() *BasicPOS {
	return b.SetDouble(false, false)
}

// ReverseOn 快捷开启反向
func (b *BasicPOS) ReverseOn() *BasicPOS {
	return b.SetReverse(true)
}

// ReverseOff 快捷关闭反向
func (b *BasicPOS) ReverseOff() *BasicPOS {
	return b.SetReverse(false)
}

// ================ 字体快捷方法 ================

// SetFont16 快捷设置16点阵字体
func (b *BasicPOS) SetFont16() *BasicPOS {
	return b.SetFont(posArgs.FontTSS16)
}

// SetFont20 快捷设置20点阵字体
func (b *BasicPOS) SetFont20() *BasicPOS {
	return b.SetFont(posArgs.FontTSS20)
}

// SetFont24 快捷设置24点阵字体
func (b *BasicPOS) SetFont24() *BasicPOS {
	return b.SetFont(posArgs.FontTSS24)
}

// ================ 复杂命令 - 使用参数对象构造 ================
// 这些方法用于复杂的命令，需要多个参数配置时使用

// AdvancedPageText 高级页面文本 - 使用参数对象构造
func (b *BasicPOS) AdvancedPageText(text *posArgs.PPageText) *BasicPOS {
	clause := text.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBarCode 高级条码 - 使用参数对象构造
func (b *BasicPOS) AdvancedBarCode(barCode *posArgs.PBarCode) *BasicPOS {
	clause := barCode.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedQRCode 高级二维码 - 使用参数对象构造
func (b *BasicPOS) AdvancedQRCode(qrCode *posArgs.PQRCode) *BasicPOS {
	clause := qrCode.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedFeed 高级进纸 - 使用参数对象构造
func (b *BasicPOS) AdvancedFeed(feed *posArgs.PFeed) *BasicPOS {
	clause := feed.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLineDot 高级点行进纸 - 使用参数对象构造
func (b *BasicPOS) AdvancedLineDot(lineDot *posArgs.PLineDot) *BasicPOS {
	clause := lineDot.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedBold 高级加粗 - 使用参数对象构造
func (b *BasicPOS) AdvancedBold(bold *posArgs.PBold) *BasicPOS {
	clause := bold.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedUnderline 高级下划线 - 使用参数对象构造
func (b *BasicPOS) AdvancedUnderline(underline *posArgs.PUnderline) *BasicPOS {
	clause := underline.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedDouble 高级双倍 - 使用参数对象构造
func (b *BasicPOS) AdvancedDouble(double *posArgs.PDouble) *BasicPOS {
	clause := double.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedReverse 高级反向 - 使用参数对象构造
func (b *BasicPOS) AdvancedReverse(reverse *posArgs.PReverse) *BasicPOS {
	clause := reverse.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedFont 高级字体 - 使用参数对象构造
func (b *BasicPOS) AdvancedFont(font *posArgs.PFont) *BasicPOS {
	clause := font.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedFontSize 高级字体大小 - 使用参数对象构造
func (b *BasicPOS) AdvancedFontSize(fontSize *posArgs.PFontSize) *BasicPOS {
	clause := fontSize.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedCharSpace 高级字符间距 - 使用参数对象构造
func (b *BasicPOS) AdvancedCharSpace(charSpace *posArgs.PCharSpace) *BasicPOS {
	clause := charSpace.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLineSpace 高级行间距 - 使用参数对象构造
func (b *BasicPOS) AdvancedLineSpace(lineSpace *posArgs.PLineSpace) *BasicPOS {
	clause := lineSpace.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedRotation 高级旋转 - 使用参数对象构造
func (b *BasicPOS) AdvancedRotation(rotation *posArgs.PRotation) *BasicPOS {
	clause := rotation.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedAbsPosition 高级绝对位置 - 使用参数对象构造
func (b *BasicPOS) AdvancedAbsPosition(position *posArgs.PAbsPosition) *BasicPOS {
	clause := position.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedRelPosition 高级相对位置 - 使用参数对象构造
func (b *BasicPOS) AdvancedRelPosition(position *posArgs.PRelPosition) *BasicPOS {
	clause := position.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLeftMargin 高级左边距 - 使用参数对象构造
func (b *BasicPOS) AdvancedLeftMargin(margin *posArgs.PLeftMargin) *BasicPOS {
	clause := margin.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLocation 高级位置 - 使用参数对象构造
func (b *BasicPOS) AdvancedLocation(location *posArgs.PLocation) *BasicPOS {
	clause := location.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPageBar 高级页面条码 - 使用参数对象构造
func (b *BasicPOS) AdvancedPageBar(pageBar *posArgs.PPageBar) *BasicPOS {
	clause := pageBar.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPageImage 高级页面图片 - 使用参数对象构造
func (b *BasicPOS) AdvancedPageImage(pageImage *posArgs.PPageImage) *BasicPOS {
	clause := pageImage.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPageTextBar 高级页面文本条码 - 使用参数对象构造
func (b *BasicPOS) AdvancedPageTextBar(pageTextBar *posArgs.PPageTextBar) *BasicPOS {
	clause := pageTextBar.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLineChar 高级行字符 - 使用参数对象构造
func (b *BasicPOS) AdvancedLineChar(lineChar *posArgs.PLineChar) *BasicPOS {
	clause := lineChar.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedLine 高级线条 - 使用参数对象构造
func (b *BasicPOS) AdvancedLine(line *posArgs.PLine) *BasicPOS {
	clause := line.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPicFlash 高级Flash图片 - 使用参数对象构造
func (b *BasicPOS) AdvancedPicFlash(picFlash *posArgs.PPicFlash) *BasicPOS {
	clause := picFlash.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPageAdvanced 高级页面模式 - 使用参数对象构造
func (b *BasicPOS) AdvancedPageAdvanced(page *posArgs.PPageAdvanced) *BasicPOS {
	clause := page.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedImageAdvanced 高级图片处理 - 使用参数对象构造
func (b *BasicPOS) AdvancedImageAdvanced(image *posArgs.PImageAdvanced) *BasicPOS {
	clause := image.Clause()
	b.commander.PushText(clause.String())
	return b
}

// AdvancedPageQRCodeAdvanced 高级页面二维码 - 使用参数对象构造
func (b *BasicPOS) AdvancedPageQRCodeAdvanced(qr *posArgs.PPageQRCodeAdvanced) *BasicPOS {
	clause := qr.Clause()
	b.commander.PushText(clause.String())
	return b
}

// ================ 链式调用示例方法 ================

// QuickSetup 快速设置POS打印机
func (b *BasicPOS) QuickSetup() *BasicPOS {
	return b.SetFont16(). // 设置16点阵字体
				SetFontSize(0).   // 设置字体大小0
				SetLineSpace(30). // 设置行间距30
				SetCharSpace(0)   // 设置字符间距0
}

// QuickTextStyle 快速文本样式设置
func (b *BasicPOS) QuickTextStyle(bold, underline, reverse bool) *BasicPOS {
	return b.SetBold(bold).
		SetUnderline(underline).
		SetReverse(reverse)
}

// QuickPageMode 快速页面模式设置
func (b *BasicPOS) QuickPageMode() *BasicPOS {
	return b.EnterPageMode()
}

// QuickFeedAndPrint 快速进纸并打印
func (b *BasicPOS) QuickFeedAndPrint(lines int) *BasicPOS {
	return b.FeedLines(lines).
		PrintPage()
}
