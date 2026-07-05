package pos

import (
	"testing"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	posArgs "github.com/prtmax/psdk-go/fruits/pos/args"
	posTypes "github.com/prtmax/psdk-go/fruits/pos/types"
)

// MockConnectedDevice 模拟连接设备
type MockConnectedDevice struct {
	name         string
	state        string
	writeData    [][]byte
	readData     []byte
	writeResults []types.WriteReporter
}

func NewMockConnectedDevice(name string) *MockConnectedDevice {
	return &MockConnectedDevice{
		name:  name,
		state: "CONNECTED",
	}
}

func (m *MockConnectedDevice) Write(data []byte) (types.WriteReporter, error) {
	m.writeData = append(m.writeData, data)
	reporter := types.WriteReporter{
		BytesWritten: len(data),
		Success:      true,
	}
	m.writeResults = append(m.writeResults, reporter)
	return reporter, nil
}

func (m *MockConnectedDevice) Read() ([]byte, error) {
	return m.readData, nil
}

func (m *MockConnectedDevice) DeviceName() string {
	return m.name
}

func (m *MockConnectedDevice) ConnectionState() string {
	return m.state
}

func (m *MockConnectedDevice) SetReadData(data []byte) {
	m.readData = data
}

func (m *MockConnectedDevice) GetWrittenData() [][]byte {
	return m.writeData
}

// TestPOSCreation 测试POS创建
func TestPOSCreation(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	if pos == nil {
		t.Fatal("POS instance should not be nil")
	}

	if pos.GetPrinter() != posTypes.Generic {
		t.Error("Printer type should be Generic")
	}

	if pos.Version() == "" {
		t.Error("Version should not be empty")
	}

	if pos.Author() == "" {
		t.Error("Author should not be empty")
	}
}

// TestPOSPageText 测试POS页面文本命令
func TestPOSPageText(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 进入页面模式
	pos.Page()

	// 创建页面文本命令
	text := posArgs.NewPPageText().
		SetPosition(50, 50).
		SetContent("Hello POS!").
		SetRotation(posTypes.Rotation0)

	// 添加文本到命令中
	pos.PageText(text)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated page text command hex: %s", cmd.Hex())
}

// TestPOSBarCode 测试POS条码命令
func TestPOSBarCode(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 创建条码命令
	barcode := posArgs.NewPBarCode().
		SetPosition(100, 100).
		SetContent("123456789").
		SetCodeType(1).
		SetHeight(60)

	pos.BarCode(barcode)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated barcode command hex: %s", cmd.Hex())
}

// TestPOSQRCode 测试POS二维码命令
func TestPOSQRCode(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 创建二维码命令
	qrcode := posArgs.NewPQRCode().
		SetPosition(200, 100).
		SetContent("POS QR Test").
		SetLevel(posTypes.LevelM).
		SetCellWidth(4)

	pos.QRCode(qrcode)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated QR code command hex: %s", cmd.Hex())
}

// TestPOSControlCommands 测试POS控制命令
func TestPOSControlCommands(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 测试换行
	pos.LF()

	// 测试回车
	pos.CR()

	// 测试进纸
	feed := posArgs.NewPFeed().SetLines(3)
	pos.Feed(feed)

	// 测试点行进纸
	lineDot := posArgs.NewPLineDot().SetDots(24)
	pos.LineDot(lineDot)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated control commands hex: %s", cmd.Hex())
}

// TestPOSCompleteExample 测试完整POS示例
func TestPOSCompleteExample(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 完整的POS打印流程
	title := posArgs.NewPPageText().
		SetPosition(50, 20).
		SetContent("POS Print Test").
		SetRotation(posTypes.Rotation0)

	barcode := posArgs.NewPBarCode().
		SetPosition(50, 80).
		SetContent("POS123456").
		SetHeight(50)

	qrcode := posArgs.NewPQRCode().
		SetPosition(250, 80).
		SetContent("POS QR Code Test").
		SetLevel(posTypes.LevelM)

	feed := posArgs.NewPFeed().SetLines(2)

	// 组合所有命令
	pos.Page().
		PageText(title).
		BarCode(barcode).
		QRCode(qrcode).
		Feed(feed).
		Print()

	// 检查最终命令
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated complete POS command hex: %s", cmd.Hex())

	// 执行命令
	err := pos.Execute()
	if err != nil {
		t.Fatalf("Failed to execute command: %v", err)
	}

	// 检查是否有数据写入设备
	writtenData := device.GetWrittenData()
	if len(writtenData) == 0 {
		t.Error("Should have written data to device")
	}

	t.Logf("Written %d bytes to device", len(writtenData[0]))
}

// TestPOSStyleCommands 测试POS样式命令
func TestPOSStyleCommands(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 测试文字样式
	bold := posArgs.NewPBold().SetBold(true)
	underline := posArgs.NewPUnderline().SetUnderline(true)
	double := posArgs.NewPDouble().SetDoubleWidth(true).SetDoubleHeight(false)
	reverse := posArgs.NewPReverse().SetReverse(true)

	pos.Bold(bold).
		Underline(underline).
		Double(double).
		Reverse(reverse)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated style commands hex: %s", cmd.Hex())
}

// TestPOSFontCommands 测试POS字体命令
func TestPOSFontCommands(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 测试字体设置
	font := posArgs.NewPFont().SetFont(posArgs.FontTSS24)
	fontSize := posArgs.NewPFontSize().SetSize(2)
	charSpace := posArgs.NewPCharSpace().SetSpace(5)
	lineSpace := posArgs.NewPLineSpace().SetSpace(40)

	pos.Font(font).
		FontSize(fontSize).
		CharSpace(charSpace).
		LineSpace(lineSpace)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated font commands hex: %s", cmd.Hex())
}

// TestPOSPositionCommands 测试POS位置命令
func TestPOSPositionCommands(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 测试位置设置
	absPos := posArgs.NewPAbsPosition().SetValue(100)
	relPos := posArgs.NewPRelPosition().SetValue(50)
	leftMargin := posArgs.NewPLeftMargin().SetMargin(20)
	location := posArgs.NewPLocation().SetLocation(150, 200)

	pos.AbsPosition(absPos).
		RelPosition(relPos).
		LeftMargin(leftMargin).
		Location(location)

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated position commands hex: %s", cmd.Hex())
}

// TestPOSAdvancedFeatures 测试POS高级功能
func TestPOSAdvancedFeatures(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	pos := Generic(device)

	// 测试高级功能
	pageBar := posArgs.NewPPageBar().
		SetPosition(50, 100).
		SetContent("ADV123456").
		SetHeight(60)

	picFlash := posArgs.NewPPicFlash().
		SetPicName("logo.bmp").
		SetPosition(200, 100)

	lineChar := posArgs.NewPLineChar().SetChar('=')
	line := posArgs.NewPLine().SetLength(40)

	pos.PageBar(pageBar).
		PicFlash(picFlash).
		LineChar(lineChar).
		Line(line).
		BatteryVolume()

	// 检查命令是否正确生成
	cmd := pos.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated advanced features hex: %s", cmd.Hex())
}
