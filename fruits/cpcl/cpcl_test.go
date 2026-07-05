package cpcl

import (
	"testing"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	cpclArgs "github.com/prtmax/psdk-go/fruits/cpcl/args"
	cpclTypes "github.com/prtmax/psdk-go/fruits/cpcl/types"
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

// TestCPCLCreation 测试CPCL创建
func TestCPCLCreation(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	if cpcl == nil {
		t.Fatal("CPCL instance should not be nil")
	}

	if cpcl.GetPrinter() != cpclTypes.Generic {
		t.Error("Printer type should be Generic")
	}

	if cpcl.Version() == "" {
		t.Error("Version should not be empty")
	}

	if cpcl.Author() == "" {
		t.Error("Author should not be empty")
	}
}

// TestCPCLTextCommand 测试CPCL文本命令
func TestCPCLTextCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 首先设置页面参数（这是CPCL打印的必需步骤）
	cpcl.PageHeight(200, 1)
	cpcl.PageWidth(400)

	// 创建文本命令
	text := cpclArgs.NewCText().
		SetContent("Hello CPCL").
		SetPosition(10, 20).
		SetFont(cpclTypes.TSS24).
		SetRotation(cpclTypes.Rotation0)

	// 添加文本到命令中
	cpcl.Text(text)

	// 执行打印
	cpcl.Print()

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证命令包含必要的CPCL元素
	expectedElements := []string{"! 0 200 200", "PAGE-WIDTH", "T", "Hello CPCL", "PRINT"}
	for _, element := range expectedElements {
		if !contains(cmdStr, element) {
			t.Errorf("Command should contain '%s', but got: %s", element, cmdStr)
		}
	}

	t.Logf("Generated command: %s", cmdStr)

	// 检查命令是否包含预期内容
	binary := cmd.Binary()
	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}
}

// TestCPCLLineCommand 测试CPCL线条命令
func TestCPCLLineCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建线条命令
	line := cpclArgs.NewCLine().
		SetStartPosition(0, 0).
		SetEndPosition(100, 0).
		SetLineWidth(2).
		SetSolidLine(true)

	// 添加线条到命令中
	cpcl.Line(line)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	t.Logf("Generated line command: %s", cmdStr)

	// 检查十六进制输出
	hexStr := cmd.Hex()
	if hexStr == "" {
		t.Error("Hex string should not be empty")
	}

	t.Logf("Generated hex: %s", hexStr)
}

// TestCPCLPrintCommand 测试CPCL打印命令
func TestCPCLPrintCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建打印命令

	// 添加打印命令
	cpcl.Print()

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 检查是否包含PRINT命令
	if !contains(cmdStr, "PRINT") {
		t.Error("Command should contain PRINT")
	}

	t.Logf("Generated print command: %s", cmdStr)
}

// TestCPCLComplexCommand 测试复杂CPCL命令
func TestCPCLComplexCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 添加多个命令
	text1 := cpclArgs.NewCText().
		SetContent("标题").
		SetPosition(50, 10).
		SetFont(cpclTypes.TSS24).
		SetBold(true)

	text2 := cpclArgs.NewCText().
		SetContent("内容文本").
		SetPosition(10, 50).
		SetFont(cpclTypes.TSS16).
		SetUnderline(true)

	line := cpclArgs.NewCLine().
		SetStartPosition(0, 40).
		SetEndPosition(200, 40).
		SetLineWidth(1).
		SetSolidLine(true)

	// 组合命令
	cpcl.Text(text1).
		Line(line).
		Text(text2).
		Print()

	// 检查最终命令
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	t.Logf("Generated complex command: %s", cmdStr)

	// 执行命令
	err := cpcl.Execute()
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

// TestCPCLVariables 测试CPCL变量
func TestCPCLVariables(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 设置变量
	cpcl.Variable("title", "动态标题").
		Variable("content", "动态内容")

	// 使用变量
	text := cpclArgs.NewCText().
		SetContent("${title}").
		SetPosition(10, 10).
		SetFont(cpclTypes.TSS20)

	cpcl.Text(text)

	// 检查命令
	cmdStr := cpcl.String()
	t.Logf("Command with variables: %s", cmdStr)
}

// TestCPCLTypes 测试CPCL类型
func TestCPCLTypes(t *testing.T) {
	// 测试字体
	font := cpclTypes.TSS16
	if font.Family != 55 || font.Size != 0 || font.Height != 16 {
		t.Error("TSS16 font properties are incorrect")
	}

	// 测试旋转
	if cpclTypes.Rotation90 != "90" {
		t.Error("Rotation90 should be '90'")
	}

	// 测试打印模式
	if cpclTypes.PrintModeNormal.String() != "PRINT" {
		t.Error("PrintModeNormal should return 'PRINT'")
	}

	if cpclTypes.PrintModeHorizontal.String() != "ZVPRINT" {
		t.Error("PrintModeHorizontal should return 'ZVPRINT'")
	}

	// 测试打印机类型
	if cpclTypes.Generic.String() != "GENERIC" {
		t.Error("Generic printer should return 'GENERIC'")
	}
}

// TestCPCLCommandClear 测试命令清空
func TestCPCLCommandClear(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 添加一些命令
	text := cpclArgs.NewCText().
		SetContent("Test").
		SetPosition(0, 0)

	cpcl.Text(text)

	// 检查命令不为空
	cmd1 := cpcl.Command()
	if len(cmd1.Binary()) == 0 {
		t.Error("Command should not be empty before clear")
	}

	// 清空命令
	cpcl.Clear()

	// 检查命令是否已清空
	cmd2 := cpcl.Command()
	if len(cmd2.Binary()) != 0 {
		t.Error("Command should be empty after clear")
	}
}

// TestCPCLBoxCommand 测试CPCL矩形框命令
func TestCPCLBoxCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建矩形框命令
	box := cpclArgs.NewCBox().
		SetRect(10, 10, 100, 100).
		SetLineWidth(2)

	// 添加矩形框到命令中
	cpcl.Box(box)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 检查是否包含BOX命令
	if !contains(cmdStr, "BOX") {
		t.Error("Command should contain BOX")
	}

	t.Logf("Generated box command: %s", cmdStr)
}

// TestCPCLBarcodeCommand 测试CPCL条码命令
func TestCPCLBarcodeCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建条码命令
	bar := cpclArgs.NewCBar().
		SetPosition(50, 50).
		SetContent("1234567890").
		SetLineWidth(2).
		SetHeight(60).
		SetCodeType(cpclTypes.CODE128)

	// 添加条码到命令中
	cpcl.Bar(bar)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	t.Logf("Generated barcode command: %s", cmdStr)
}

// TestCPCLQRCodeCommand 测试CPCL二维码命令
func TestCPCLQRCodeCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建二维码命令
	qr := cpclArgs.NewCQRCode().
		SetPosition(30, 30).
		SetContent("Hello QR Code").
		SetWidth(5).
		SetCorrectLevel(cpclTypes.CorrectLevelM)

	// 添加二维码到命令中
	cpcl.QRCode(qr)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 检查是否包含SETQRVER命令
	if !contains(cmdStr, "SETQRVER") {
		t.Error("Command should contain SETQRVER")
	}

	t.Logf("Generated QR code command: %s", cmdStr)
}

// TestCPCLPageCommand 测试CPCL页面命令
func TestCPCLPageCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建页面命令
	page := cpclArgs.NewCPage().
		SetSize(400, 600).
		SetCopies(1)

	// 添加页面到命令中
	cpcl.Page(page)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 检查是否包含页面设置命令
	if !contains(cmdStr, "PAGE-WIDTH") {
		t.Error("Command should contain PAGE-WIDTH")
	}

	t.Logf("Generated page command: %s", cmdStr)
}

// TestCPCLInverseCommand 测试CPCL反色文本命令
func TestCPCLInverseCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 创建反色文本命令
	inverse := cpclArgs.NewCInverse().
		SetPosition(20, 20).
		SetContent("反色文本").
		SetFont(cpclTypes.TSS20)

	// 添加反色文本到命令中
	cpcl.Inverse(inverse)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 检查是否包含INVERSE-LINE命令
	if !contains(cmdStr, "INVERSE-LINE") {
		t.Error("Command should contain INVERSE-LINE")
	}

	t.Logf("Generated inverse command: %s", cmdStr)
}

// TestCPCLStatusQueries 测试CPCL状态查询命令
func TestCPCLStatusQueries(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 测试状态查询
	status := cpclArgs.NewCStatus()
	cpcl.Status(status)

	// 测试序列号查询
	sn := cpclArgs.NewCSN()
	cpcl.SN(sn)

	// 测试版本查询
	version := cpclArgs.NewCVersion()
	cpcl.VersionQuery(version)

	// 测试电池电量查询
	battery := cpclArgs.NewCBatteryVolume()
	cpcl.BatteryVolume(battery)

	// 测试型号查询
	model := cpclArgs.NewCModel()
	cpcl.Model(model)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdBytes := cmd.Binary()

	if len(cmdBytes) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated status queries command length: %d bytes", len(cmdBytes))
}

// TestCPCLConvenienceMethods 测试CPCL便捷方法
func TestCPCLConvenienceMethods(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 测试便捷方法（无参数版本）
	cpcl.StatusQuery().
		SNQuery().
		VersionQueryShort().
		BatteryVolumeQuery().
		ModelQuery()

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdBytes := cmd.Binary()

	if len(cmdBytes) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated convenience methods command length: %d bytes", len(cmdBytes))
}

// TestCPCLAdvancedFeatures 测试CPCL高级功能
func TestCPCLAdvancedFeatures(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 测试样式设置
	cpcl.Bold(true).
		Underline(true).
		Mag(2, 2)

	// 测试水印（使用高级方法）
	waterMark := cpclArgs.NewCWaterMark().SetType(9).SetValue(128)
	cpcl.WaterMark(waterMark)

	// 检查命令是否正确生成
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证包含预期的命令
	expectedCommands := []string{"SETBOLD", "UNDERLINE", "SETMAG", "WAT"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated advanced features command: %s", cmdStr)
}

// TestCPCLComprehensiveExample 测试综合CPCL命令
func TestCPCLComprehensiveExample(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 设置页面（必须的CPCL命令序列）
	page := cpclArgs.NewCPage().SetSize(400, 600)
	cpcl.Page(page)

	// 添加标题（使用英文以确保打印兼容性）
	title := cpclArgs.NewCText().
		SetContent("PRINTER TEST").
		SetPosition(100, 50).
		SetFont(cpclTypes.TSS24).
		SetBold(true)

	// 添加分割线
	line := cpclArgs.NewCLine().
		SetStartPosition(20, 100).
		SetEndPosition(380, 100).
		SetLineWidth(2)

	// 添加条码
	barcode := cpclArgs.NewCBar().
		SetPosition(50, 150).
		SetContent("ABC123456789").
		SetHeight(50).
		SetLineWidth(2).
		SetCodeType(cpclTypes.CODE128)

	// 添加二维码
	qrcode := cpclArgs.NewCQRCode().
		SetPosition(250, 150).
		SetContent("https://example.com").
		SetWidth(4)

	// 添加矩形框
	box := cpclArgs.NewCBox().
		SetRect(30, 250, 370, 350).
		SetLineWidth(1)

	// 添加框内文本（使用英文）
	content := cpclArgs.NewCText().
		SetContent("Content Area Text").
		SetPosition(50, 300).
		SetFont(cpclTypes.TSS16)

	// 执行打印

	// 组合所有命令
	cpcl.Text(title).
		Line(line).
		Bar(barcode).
		QRCode(qrcode).
		Box(box).
		Text(content).
		Print()

	// 检查最终命令
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 检查是否包含各种命令
	expectedCommands := []string{"PAGE-WIDTH", "T", "L", "B", "SETQRVER", "BOX", "PRINT"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated comprehensive command: %s", cmdStr)

	// 执行命令
	err := cpcl.Execute()
	if err != nil {
		t.Fatalf("Failed to execute command: %v", err)
	}

	// 检查是否有数据写入设备
	writtenData := device.GetWrittenData()
	if len(writtenData) == 0 {
		t.Error("Should have written data to device")
	}

	totalBytes := 0
	for _, data := range writtenData {
		totalBytes += len(data)
	}
	t.Logf("Written %d bytes to device across %d writes", totalBytes, len(writtenData))
}

// TestCPCLSimplePrint 测试简单的英文打印（推荐用于实际打印机测试）
func TestCPCLSimplePrint(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 正确的CPCL命令序列：
	// 1. 设置页面高度和打印份数
	cpcl.PageHeight(400, 1)

	// 2. 设置页面宽度
	cpcl.PageWidth(400)

	// 3. 添加文本内容
	text1 := cpclArgs.NewCText().
		SetContent("Hello World!").
		SetPosition(50, 50).
		SetFont(cpclTypes.TSS20)
	cpcl.Text(text1)

	text2 := cpclArgs.NewCText().
		SetContent("CPCL Printing Test").
		SetPosition(50, 100).
		SetFont(cpclTypes.TSS16)
	cpcl.Text(text2)

	text3 := cpclArgs.NewCText().
		SetContent("Line 3: 123456789").
		SetPosition(50, 150).
		SetFont(cpclTypes.TSS16)
	cpcl.Text(text3)

	// 4. 添加一条线
	line := cpclArgs.NewCLine().
		SetStartPosition(50, 200).
		SetEndPosition(350, 200).
		SetLineWidth(1)
	cpcl.Line(line)

	// 5. 执行打印
	cpcl.Print()

	// 检查生成的命令
	cmd := cpcl.Command()
	cmdStr := cmd.String()

	t.Logf("Simple print command: %s", cmdStr)

	// 验证关键元素
	if !contains(cmdStr, "! 0 200 200 400 1") {
		t.Error("Missing page height command")
	}
	if !contains(cmdStr, "PAGE-WIDTH 400") {
		t.Error("Missing page width command")
	}
	if !contains(cmdStr, "Hello World!") {
		t.Error("Missing text content")
	}
	if !contains(cmdStr, "PRINT") {
		t.Error("Missing PRINT command")
	}

	// 执行命令
	err := cpcl.Execute()
	if err != nil {
		t.Fatalf("Failed to execute command: %v", err)
	}

	// 输出实际要发送给打印机的数据
	writtenData := device.GetWrittenData()
	if len(writtenData) > 0 {
		t.Logf("Data to send to printer (%d bytes):", len(writtenData[0]))
		t.Logf("Raw command:\n%s", string(writtenData[0]))
	}
}

// TestCPCLMinimalPrint 测试最小化的CPCL打印命令
func TestCPCLMinimalPrint(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	cpcl := Generic(device)

	// 最简化的CPCL命令
	cpcl.PageHeight(200, 1)
	cpcl.PageWidth(400)

	text := cpclArgs.NewCText().
		SetContent("TEST").
		SetPosition(50, 50).
		SetFont(cpclTypes.TSS16)
	cpcl.Text(text)

	cpcl.Print()

	// 获取完整命令
	cmd := cpcl.Command()
	t.Logf("Minimal CPCL command:\n%s", cmd.String())

	// 执行并输出原始数据
	err := cpcl.Execute()
	if err != nil {
		t.Fatalf("Failed to execute: %v", err)
	}

	writtenData := device.GetWrittenData()
	if len(writtenData) > 0 {
		t.Logf("Raw bytes to printer: %q", writtenData[0])
	}
}

// 辅助函数
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsInMiddle(s, substr))))
}

func containsInMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
