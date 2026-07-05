package tspl

import (
	"testing"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	tsplArgs "github.com/prtmax/psdk-go/fruits/tspl/args"
	tsplTypes "github.com/prtmax/psdk-go/fruits/tspl/types"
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

// TestTSPLCreation 测试TSPL创建
func TestTSPLCreation(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	if tspl == nil {
		t.Fatal("TSPL instance should not be nil")
	}

	if tspl.GetPrinter() != tsplTypes.Generic {
		t.Error("Printer type should be Generic")
	}

	if tspl.Version() == "" {
		t.Error("Version should not be empty")
	}

	if tspl.Author() == "" {
		t.Error("Author should not be empty")
	}
}

// TestTSPLPageSetup 测试TSPL页面设置
func TestTSPLPageSetup(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	// 设置页面尺寸
	size := tsplArgs.NewTSize().SetSize(4.0, 6.0)
	tspl.Size(size)

	// 设置间隙
	gap := tsplArgs.NewTGap().SetGap(0.2, 0.0)
	tspl.Gap(gap)

	// 设置方向
	direction := tsplArgs.NewTDirection().SetDirection(0)
	tspl.Direction(direction)

	// 清空缓冲区
	tspl.CLS()

	// 检查命令是否正确生成
	cmd := tspl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证包含必要命令
	expectedCommands := []string{"SIZE", "GAP", "DIRECTION", "CLS"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated page setup command: %s", cmdStr)
}

// TestTSPLTextCommand 测试TSPL文本命令
func TestTSPLTextCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	// 创建文本命令
	text := tsplArgs.NewTText().
		SetPosition(50, 50).
		SetContent("Hello TSPL!").
		SetFont(tsplTypes.TSS24).
		SetRotation(tsplTypes.Rotation0).
		SetMulti(1, 1)

	// 添加文本到命令中
	tspl.Text(text)

	// 检查命令是否正确生成
	cmd := tspl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	if !contains(cmdStr, "TEXT") {
		t.Error("Command should contain TEXT")
	}

	if !contains(cmdStr, "Hello TSPL!") {
		t.Error("Command should contain text content")
	}

	t.Logf("Generated text command: %s", cmdStr)
}

// TestTSPLGraphicsCommand 测试TSPL图形命令
func TestTSPLGraphicsCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	// 创建线条命令
	line := tsplArgs.NewTLine().SetLine(10, 10, 100, 100)
	tspl.Line(line)

	// 创建矩形条命令
	bar := tsplArgs.NewTBar().SetBar(20, 20, 80, 5)
	tspl.Bar(bar)

	// 创建矩形框命令
	box := tsplArgs.NewTBox().SetBox(30, 30, 120, 80, 2)
	tspl.Box(box)

	// 创建圆形命令
	circle := tsplArgs.NewTCircle().SetCircle(150, 150, 30, 1)
	tspl.Circle(circle)

	// 检查命令是否正确生成
	cmd := tspl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证包含图形命令
	expectedCommands := []string{"DIAGONAL", "BAR", "BOX", "CIRCLE"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated graphics command: %s", cmdStr)
}

// TestTSPLBarcodeCommand 测试TSPL条码命令
func TestTSPLBarcodeCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	// 创建条码命令
	barcode := tsplArgs.NewTBarCode().
		SetPosition(50, 100).
		SetContent("123456789").
		SetCodeType("128").
		SetHeight(60).
		SetRotation(tsplTypes.Rotation0)

	tspl.BarCode(barcode)

	// 创建二维码命令
	qrcode := tsplArgs.NewTQRCode().
		SetPosition(200, 100).
		SetContent("Hello QR Code").
		SetCellWidth(4).
		SetECCLevel("M")

	tspl.QRCode(qrcode)

	// 检查命令是否正确生成
	cmd := tspl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证包含条码命令
	expectedCommands := []string{"BARCODE", "QRCODE"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated barcode command: %s", cmdStr)
}

// TestTSPLCompleteExample 测试完整TSPL示例
func TestTSPLCompleteExample(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	// 完整的TSPL打印流程
	size := tsplArgs.NewTSize().SetSize(4.0, 3.0)
	gap := tsplArgs.NewTGap().SetGap(0.1, 0.0)
	direction := tsplArgs.NewTDirection().SetDirection(0)

	title := tsplArgs.NewTText().
		SetPosition(50, 30).
		SetContent("TSPL Test Page").
		SetFont(tsplTypes.TSS24)

	line := tsplArgs.NewTLine().SetLine(20, 70, 380, 70)

	barcode := tsplArgs.NewTBarCode().
		SetPosition(50, 100).
		SetContent("TST123456").
		SetHeight(50)

	qrcode := tsplArgs.NewTQRCode().
		SetPosition(250, 100).
		SetContent("TSPL Print Test").
		SetCellWidth(3)

	print := tsplArgs.NewTPrint().SetCopies(1)

	// 组合所有命令
	tspl.Size(size).
		Gap(gap).
		Direction(direction).
		CLS().
		Text(title).
		Line(line).
		BarCode(barcode).
		QRCode(qrcode).
		Print(print)

	// 检查最终命令
	cmd := tspl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证完整流程
	expectedCommands := []string{
		"SIZE", "GAP", "DIRECTION", "CLS", "TEXT",
		"DIAGONAL", "BARCODE", "QRCODE", "PRINT",
	}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated complete TSPL command: %s", cmdStr)

	// 执行命令
	err := tspl.Execute()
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

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsInMiddle(s, substr)))
}

func containsInMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestTSPLStatusQueries 测试TSPL状态查询
func TestTSPLStatusQueries(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	tspl := Generic(device)

	// 测试所有状态查询命令
	tspl.StatusQuery().
		SNQuery().
		VersionQueryShort().
		VersionsQuery().
		ModelsQuery().
		BatteryVolumeQuery().
		ReadStateQuery().
		SelfTestRun()

	// 检查命令是否正确生成
	cmd := tspl.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证包含预期的查询命令
	expectedCommands := []string{"~!T", "~!SN", "~!@", "~!@@", "~!I", "~!B", "~!?", "SELFTEST"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated TSPL status queries: %s", cmdStr)
}
