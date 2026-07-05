package esc

import (
	"bytes"
	"testing"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	escArgs "github.com/prtmax/psdk-go/fruits/esc/args"
	escTypes "github.com/prtmax/psdk-go/fruits/esc/types"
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

// TestESCCreation 测试ESC创建
func TestESCCreation(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	if esc == nil {
		t.Fatal("ESC instance should not be nil")
	}

	if esc.GetPrinter() != escTypes.Generic {
		t.Error("Printer type should be Generic")
	}

	if esc.Version() == "" {
		t.Error("Version should not be empty")
	}

	if esc.Author() == "" {
		t.Error("Author should not be empty")
	}
}

// TestESCLineDot 测试ESC进纸命令
func TestESCLineDot(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 测试走纸
	esc.LineDot(10)

	// 检查命令是否正确生成
	cmd := esc.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	// 检查十六进制输出
	hexStr := cmd.Hex()
	if hexStr == "" {
		t.Error("Hex string should not be empty")
	}

	t.Logf("Generated line dot command hex: %s", hexStr)
}

// TestESCLine 测试ESC线条命令
func TestESCLine(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 创建线条命令
	line := escArgs.NewELine().SetPosition(10, 20)

	// 添加线条到命令中
	esc.Line(line)

	// 检查命令是否正确生成
	cmd := esc.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated line command hex: %s", cmd.Hex())
}

// TestESCThickness 测试ESC粗细命令
func TestESCThickness(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 创建粗细命令
	thickness := escArgs.NewEThickness().SetThickness(3)

	// 添加粗细到命令中
	esc.Thickness(thickness)

	// 检查命令是否正确生成
	cmd := esc.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated thickness command hex: %s", cmd.Hex())
}

// TestESCControlCommands 测试ESC控制命令
func TestESCControlCommands(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 测试使能
	esc.Enable()

	// 测试切纸
	esc.Cut()

	// 检查命令是否正确生成
	cmd := esc.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated control commands hex: %s", cmd.Hex())
}

// TestESCStatusQueries 测试ESC状态查询命令
func TestESCStatusQueries(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 测试电池电量查询
	esc.BatteryVolume()

	// 测试状态查询
	esc.State()

	// 测试序列号查询
	esc.SN()

	// 测试版本查询
	esc.VersionQuery()

	// 检查命令是否正确生成
	cmd := esc.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated status queries hex: %s", cmd.Hex())
}

// TestESCComplexCommand 测试复杂ESC命令
func TestESCComplexCommand(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 组合多个命令
	thickness := escArgs.NewEThickness().SetThickness(2)
	line := escArgs.NewELine().SetPosition(10, 15)

	esc.Enable().
		Thickness(thickness).
		Line(line).
		LineDot(5).
		Cut()

	// 检查最终命令
	cmd := esc.Command()
	binary := cmd.Binary()

	if len(binary) == 0 {
		t.Error("Command binary should not be empty")
	}

	t.Logf("Generated complex command hex: %s", cmd.Hex())

	// 执行命令
	err := esc.Execute()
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

// TestESCCommandClear 测试命令清空
func TestESCCommandClear(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 添加一些命令
	esc.LineDot(10)

	// 检查命令不为空
	cmd1 := esc.Command()
	if len(cmd1.Binary()) == 0 {
		t.Error("Command should not be empty before clear")
	}

	// 清空命令
	esc.Clear()

	// 检查命令清空后应该只有包头和包尾（8字节）
	cmd2 := esc.Command()
	if len(cmd2.Binary()) != 8 {
		t.Error("Command should contain only protocol header and footer after clear")
	}
}

// TestESCProtocolFrame 测试ESC协议帧头尾与结尾去除
func TestESCProtocolFrame(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	esc := Generic(device)

	// 使用文本命令，默认会带0D0A结尾，协议层应在最终输出中去除该结尾。
	esc.QueryState()

	binary := esc.Command().Binary()
	if len(binary) < 8 {
		t.Fatalf("invalid protocol packet length: %d", len(binary))
	}

	if !bytes.HasPrefix(binary, []byte{0x10, 0xFF, 0xFE, 0x01}) {
		t.Fatalf("protocol header mismatch: % X", binary[:4])
	}

	if !bytes.HasSuffix(binary, []byte{0x10, 0xFF, 0xFE, 0x45}) {
		t.Fatalf("protocol footer mismatch: % X", binary[len(binary)-4:])
	}

	if bytes.HasSuffix(binary, []byte{0x0D, 0x0A}) {
		t.Fatal("packet should not end with 0D0A")
	}
}
