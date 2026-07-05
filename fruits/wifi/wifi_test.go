package wifi

import (
	"testing"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	wifiArgs "github.com/prtmax/psdk-go/fruits/wifi/args"
	wifiTypes "github.com/prtmax/psdk-go/fruits/wifi/types"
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

// TestWIFICreation 测试WiFi创建
func TestWIFICreation(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	wifi := Generic(device)

	if wifi == nil {
		t.Fatal("WiFi instance should not be nil")
	}

	if wifi.GetPrinter() != wifiTypes.Generic {
		t.Error("Printer type should be Generic")
	}

	if wifi.Version() == "" {
		t.Error("Version should not be empty")
	}

	if wifi.Author() == "" {
		t.Error("Author should not be empty")
	}
}

// TestWIFISetSSID 测试WiFi设置SSID命令
func TestWIFISetSSID(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	wifi := Generic(device)

	// 创建设置SSID命令
	setSSID := wifiArgs.NewWSetSSID().
		SetName("TestWiFi").
		SetPassword("12345678")

	// 添加到命令中
	wifi.SetSSID(setSSID)

	// 检查命令是否正确生成
	cmd := wifi.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	if !contains(cmdStr, "BLUETOOTH SETSSID") {
		t.Error("Command should contain BLUETOOTH SETSSID")
	}

	if !contains(cmdStr, "TestWiFi") {
		t.Error("Command should contain WiFi name")
	}

	if !contains(cmdStr, "12345678") {
		t.Error("Command should contain WiFi password")
	}

	t.Logf("Generated WiFi set SSID command: %s", cmdStr)
}

// TestWIFIQueryCommands 测试WiFi查询命令
func TestWIFIQueryCommands(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	wifi := Generic(device)

	// 测试获取SSID
	wifi.GetSSID()

	// 测试获取密码
	wifi.GetPassword()

	// 测试状态查询
	wifi.State()

	// 检查命令是否正确生成
	cmd := wifi.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证包含查询命令
	expectedCommands := []string{"BLUETOOTH GETSSID", "BLUETOOTH GETPASSWORD", "BLUETOOTH GETLINKSTATE"}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated WiFi query commands: %s", cmdStr)
}

// TestWIFICompleteExample 测试完整WiFi示例
func TestWIFICompleteExample(t *testing.T) {
	device := NewMockConnectedDevice("Test Printer")
	wifi := Generic(device)

	// 完整的WiFi配置流程
	setSSID := wifiArgs.NewWSetSSID().
		SetName("MyWiFi").
		SetPassword("password123")

	// 组合所有命令
	wifi.SetSSID(setSSID).
		GetSSID().
		GetPassword().
		State()

	// 检查最终命令
	cmd := wifi.Command()
	cmdStr := cmd.String()

	if cmdStr == "" {
		t.Error("Command string should not be empty")
	}

	// 验证完整流程
	expectedCommands := []string{
		"BLUETOOTH SETSSID", "BLUETOOTH GETSSID",
		"BLUETOOTH GETPASSWORD", "BLUETOOTH GETLINKSTATE",
	}
	for _, expected := range expectedCommands {
		if !contains(cmdStr, expected) {
			t.Errorf("Command should contain %s", expected)
		}
	}

	t.Logf("Generated complete WiFi command: %s", cmdStr)

	// 执行命令
	err := wifi.Execute()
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
