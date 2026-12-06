package bluetooth

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/manager"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

func requireBluetoothHardware(t *testing.T) {
	t.Helper()
	if os.Getenv("PSDK_GO_TEST_BLUETOOTH_HARDWARE") != "1" {
		t.Skip("set PSDK_GO_TEST_BLUETOOTH_HARDWARE=1 to run with Bluetooth hardware")
	}
}

// MockConnectListener 模拟连接监听器
type MockConnectListener struct {
	connected    bool
	failed       bool
	errorMessage string
	device       *types.BluetoothDevice
	state        types.ConnectionState
}

func (m *MockConnectListener) OnConnectSuccess(device basic.ConnectedDevice) {
	m.connected = true
}

func (m *MockConnectListener) OnConnectFail(errMsg string, err error) {
	m.failed = true
	m.errorMessage = errMsg
}

func (m *MockConnectListener) OnConnectionStateChanged(device *types.BluetoothDevice, state types.ConnectionState) {
	m.device = device
	m.state = state
}

// MockDiscoveryListener 模拟发现监听器
type MockDiscoveryListener struct {
	started         bool
	stopped         bool
	devicesFoundMap map[string]*types.BluetoothDevice
}

func (m *MockDiscoveryListener) OnDiscoveryStart() {
	m.started = true
}

func (m *MockDiscoveryListener) OnDiscoveryStop() {
	m.stopped = true
}

func (m *MockDiscoveryListener) OnDeviceFound(device *types.BluetoothDevice) {
	if _, ok := m.devicesFoundMap[device.Address]; !ok {
		m.devicesFoundMap[device.Address] = device
	}
	if strings.Contains(device.Address, "40:33") {
		fmt.Printf("device: %v\n", device)
	}
}

// TestBluetoothManager 测试蓝牙管理器
func TestBluetoothManager(t *testing.T) {
	requireBluetoothHardware(t)

	bm := manager.GetInstance()

	// 测试初始化
	err := bm.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize bluetooth manager: %v", err)
	}

	if !bm.IsInitialized() {
		t.Error("Bluetooth manager should be initialized")
	}

	if !bm.IsEnabled() {
		t.Error("Bluetooth should be enabled")
	}
}

// TestDeviceDiscovery 测试设备扫描
func TestDeviceDiscovery(t *testing.T) {
	requireBluetoothHardware(t)

	bm := manager.GetInstance()
	err := bm.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize bluetooth manager: %v", err)
	}

	listener := &MockDiscoveryListener{
		devicesFoundMap: make(map[string]*types.BluetoothDevice),
	}
	bm.SetDiscoveryListener(listener)

	// 开始扫描
	err = bm.StartDiscovery()
	if err != nil {
		t.Fatalf("Failed to start discovery: %v", err)
	}

	if !bm.IsDiscovering() {
		t.Error("Should be discovering")
	}

	// 等待一段时间让扫描运行
	time.Sleep(time.Millisecond * 5000)

	// 停止扫描
	err = bm.StopDiscovery()
	if err != nil {
		t.Fatalf("Failed to stop discovery: %v", err)
	}

	if bm.IsDiscovering() {
		t.Error("Should not be discovering")
	}

	// 给一点时间让异步事件处理完成
	time.Sleep(time.Millisecond * 50)

	// 检查事件是否被触发
	if !listener.started {
		t.Error("Discovery start event should be triggered")
	}

	if !listener.stopped {
		t.Error("Discovery stop event should be triggered")
	}

	fmt.Printf("devicesFoundMap: %v\n", listener.devicesFoundMap)
}

// TestBluetoothConnection 测试蓝牙连接 (现在只支持BLE)
func TestBluetoothConnection(t *testing.T) {
	requireBluetoothHardware(t)

	bm := manager.GetInstance()
	err := bm.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize bluetooth manager: %v", err)
	}

	device := &types.BluetoothDevice{
		Name:    "Test BLE Device",
		Address: "00:11:22:33:44:55",
		RSSI:    -50,
	}

	listener := &MockConnectListener{}
	conn, err := bm.CreateConnection(device, listener)
	if err != nil {
		t.Fatalf("Failed to create connection: %v", err)
	}

	if conn == nil {
		t.Fatal("Connection should not be nil")
	}

	// 测试连接属性
	if conn.GetDevice().Address != device.Address {
		t.Error("Device address should match")
	}

	if conn.IsConnected() {
		t.Error("Should not be connected initially")
	}

	if conn.IsReleased() {
		t.Error("Should not be released initially")
	}

	// 测试连接（在测试环境中预期失败）
	err = conn.Connect(types.ServiceUUID)
	if err != nil {
		t.Logf("Connect failed as expected in test environment: %v", err)
	}

	// 测试释放
	err = conn.Release()
	if err != nil {
		t.Fatalf("Failed to release: %v", err)
	}

	if !conn.IsReleased() {
		t.Error("Should be released")
	}
}

// TestBLEConnection 测试BLE连接
func TestBLEConnection(t *testing.T) {
	requireBluetoothHardware(t)

	bm := manager.GetInstance()
	err := bm.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize bluetooth manager: %v", err)
	}

	device := &types.BluetoothDevice{
		Name:    "Test BLE Device",
		Address: "AA:BB:CC:DD:EE:FF",
		RSSI:    -60,
	}

	listener := &MockConnectListener{}
	conn, err := bm.CreateConnection(device, listener)
	if err != nil {
		t.Fatalf("Failed to create connection: %v", err)
	}

	if conn == nil {
		t.Fatal("Connection should not be nil")
	}

	// 测试连接属性
	if conn.GetDevice().Address != device.Address {
		t.Error("Device address should match")
	}

	if conn.IsConnected() {
		t.Error("Should not be connected initially")
	}

	// 测试连接（在测试环境中预期失败）
	err = conn.Connect(types.ServiceUUID)
	if err != nil {
		t.Logf("Connect failed as expected in test environment: %v", err)
	}

	// 等待连接完成
	time.Sleep(time.Millisecond * 300)

	// 测试数据传输
	testData := []byte("Hello, Bluetooth!")
	_, err = conn.Write(testData)
	if err != nil {
		t.Logf("Write failed (expected in simulation): %v", err)
	}

	// 测试断开连接
	err = conn.Disconnect()
	if err != nil {
		t.Fatalf("Failed to disconnect: %v", err)
	}

	// 测试释放
	err = conn.Release()
	if err != nil {
		t.Fatalf("Failed to release: %v", err)
	}
}

// TestConnectionStates 测试连接状态
func TestConnectionStates(t *testing.T) {
	states := []types.ConnectionState{
		types.StateDisconnected,
		types.StateConnecting,
		types.StatePairing,
		types.StatePaired,
		types.StateConnected,
		types.StateReleased,
	}

	expectedStrings := []string{
		"DISCONNECTED",
		"CONNECTING",
		"PAIRING",
		"PAIRED",
		"CONNECTED",
		"RELEASED",
	}

	for i, state := range states {
		if state.String() != expectedStrings[i] {
			t.Errorf("State %d string should be %s, got %s", state, expectedStrings[i], state.String())
		}
	}
}
