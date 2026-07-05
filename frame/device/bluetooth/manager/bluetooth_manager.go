package manager

import (
	"fmt"
	"sync"

	"github.com/prtmax/psdk-go/frame/device/bluetooth/interfaces"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

// BluetoothManager 蓝牙管理器
type BluetoothManager struct {
	mutex                  sync.RWMutex
	initialized            bool
	discovering            bool
	enabled                bool
	connections            map[string]interfaces.Connection
	discoveryListener      interfaces.DiscoveryListener
	bluetoothStateListener interfaces.BluetoothStateListener
}

var (
	instance *BluetoothManager
	once     sync.Once
)

// GetInstance 获取蓝牙管理器单例 (使用新的实现)
func GetInstance() *BluetoothManagerImpl {
	return GetImplInstance()
}

// GetLegacyInstance 获取传统蓝牙管理器单例
func GetLegacyInstance() *BluetoothManager {
	once.Do(func() {
		instance = &BluetoothManager{
			connections: make(map[string]interfaces.Connection),
		}
	})
	return instance
}

// Initialize 初始化蓝牙管理器
func (bm *BluetoothManager) Initialize() error {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if bm.initialized {
		return nil
	}

	// 这里在实际实现中会初始化具体的蓝牙适配器
	// 由于Go没有直接的系统蓝牙API，需要根据具体平台实现
	// 可以使用CGO调用系统API或者第三方库

	bm.initialized = true
	bm.enabled = true // 假设蓝牙已启用

	return nil
}

// IsInitialized 检查是否已初始化
func (bm *BluetoothManager) IsInitialized() bool {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.initialized
}

// IsEnabled 检查蓝牙是否启用
func (bm *BluetoothManager) IsEnabled() bool {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.enabled
}

// IsDiscovering 检查是否正在扫描
func (bm *BluetoothManager) IsDiscovering() bool {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.discovering
}

// StartDiscovery 开始设备扫描
func (bm *BluetoothManager) StartDiscovery() error {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if !bm.initialized {
		return fmt.Errorf("bluetooth manager not initialized")
	}

	if !bm.enabled {
		return fmt.Errorf("bluetooth not enabled")
	}

	if bm.discovering {
		return fmt.Errorf("already discovering")
	}

	// 实际实现中会调用系统API开始扫描
	bm.discovering = true

	if bm.discoveryListener != nil {
		go bm.discoveryListener.OnDiscoveryStart()
	}

	// 模拟扫描过程
	go bm.simulateDiscovery()

	return nil
}

// StopDiscovery 停止设备扫描
func (bm *BluetoothManager) StopDiscovery() error {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if !bm.discovering {
		return nil
	}

	// 实际实现中会调用系统API停止扫描
	bm.discovering = false

	if bm.discoveryListener != nil {
		go bm.discoveryListener.OnDiscoveryStop()
	}

	return nil
}

// GetConnection 获取指定设备的连接
func (bm *BluetoothManager) GetConnection(address string) interfaces.Connection {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.connections[address]
}

// CreateConnection 创建新的连接
func (bm *BluetoothManager) CreateConnection(device *types.BluetoothDevice, listener interfaces.ConnectListener) (interfaces.Connection, error) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if !bm.initialized {
		return nil, fmt.Errorf("bluetooth manager not initialized")
	}

	// 检查是否已存在连接
	if conn, exists := bm.connections[device.Address]; exists {
		return conn, nil
	}

	// 创建BLE连接 (现在只支持BLE设备)
	conn := NewBLEConnection(device, listener)

	bm.connections[device.Address] = conn
	return conn, nil
}

// RemoveConnection 移除连接
func (bm *BluetoothManager) RemoveConnection(address string) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()
	delete(bm.connections, address)
}

// SetDiscoveryListener 设置扫描监听器
func (bm *BluetoothManager) SetDiscoveryListener(listener interfaces.DiscoveryListener) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()
	bm.discoveryListener = listener
}

// SetBluetoothStateListener 设置蓝牙状态监听器
func (bm *BluetoothManager) SetBluetoothStateListener(listener interfaces.BluetoothStateListener) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()
	bm.bluetoothStateListener = listener
}

// simulateDiscovery 模拟扫描过程（实际实现中会替换为真实的蓝牙扫描）
func (bm *BluetoothManager) simulateDiscovery() {
	// 这里是模拟的扫描过程，实际实现中会调用系统蓝牙API
	devices := []*types.BluetoothDevice{
		{
			Name:    "BLE Printer 1",
			Address: "00:11:22:33:44:55",
			RSSI:    -50,
		},
		{
			Name:    "BLE Printer 2",
			Address: "AA:BB:CC:DD:EE:FF",
			RSSI:    -60,
		},
	}

	for _, device := range devices {
		if !bm.IsDiscovering() {
			break
		}

		if bm.discoveryListener != nil {
			bm.discoveryListener.OnDeviceFound(device)
		}
	}
}
