package manager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/prtmax/psdk-go/frame/device/bluetooth/interfaces"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"

	"github.com/saltosystems/winrt-go/windows/devices/bluetooth/genericattributeprofile"
	"tinygo.org/x/bluetooth"
)

// BluetoothManagerImpl 基于tinygo.org/x/bluetooth的蓝牙管理器实现
type BluetoothManagerImpl struct {
	mutex                  sync.RWMutex
	initialized            bool
	discovering            bool
	enabled                bool
	adapter                *bluetooth.Adapter
	connections            map[string]interfaces.Connection
	discoveryListener      interfaces.DiscoveryListener
	bluetoothStateListener interfaces.BluetoothStateListener
	scanCtx                context.Context
	scanCancel             context.CancelFunc
}

var (
	implInstance *BluetoothManagerImpl
	implOnce     sync.Once
)

// GetImplInstance 获取蓝牙管理器实现单例
func GetImplInstance() *BluetoothManagerImpl {
	implOnce.Do(func() {
		implInstance = &BluetoothManagerImpl{
			connections: make(map[string]interfaces.Connection),
		}
	})
	return implInstance
}

// Initialize 初始化蓝牙管理器
func (bm *BluetoothManagerImpl) Initialize() error {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if bm.initialized {
		return nil
	}

	// 启用蓝牙
	err := bluetooth.DefaultAdapter.Enable()
	if err != nil {
		return fmt.Errorf("failed to enable bluetooth: %w", err)
	}

	// 获取默认适配器
	bm.adapter = bluetooth.DefaultAdapter
	bm.enabled = true
	bm.initialized = true

	return nil
}

// IsInitialized 检查是否已初始化
func (bm *BluetoothManagerImpl) IsInitialized() bool {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.initialized
}

// IsEnabled 检查蓝牙是否启用
func (bm *BluetoothManagerImpl) IsEnabled() bool {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.enabled
}

// IsDiscovering 检查是否正在扫描
func (bm *BluetoothManagerImpl) IsDiscovering() bool {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.discovering
}

// StartDiscovery 开始设备扫描
func (bm *BluetoothManagerImpl) StartDiscovery() error {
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

	// 创建扫描上下文
	bm.scanCtx, bm.scanCancel = context.WithCancel(context.Background())
	bm.discovering = true

	if bm.discoveryListener != nil {
		go bm.discoveryListener.OnDiscoveryStart()
	}

	// 启动BLE扫描
	go bm.startBLEScan()

	return nil
}

// StopDiscovery 停止设备扫描
func (bm *BluetoothManagerImpl) StopDiscovery() error {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if !bm.discovering {
		return nil
	}

	// 停止适配器扫描
	if bm.adapter != nil {
		err := bm.adapter.StopScan()
		if err != nil {
			return fmt.Errorf("failed to stop scan: %w", err)
		}
	}

	// 取消扫描上下文
	if bm.scanCancel != nil {
		bm.scanCancel()
	}

	bm.discovering = false

	if bm.discoveryListener != nil {
		go bm.discoveryListener.OnDiscoveryStop()
	}

	return nil
}

// startBLEScan 启动BLE扫描
func (bm *BluetoothManagerImpl) startBLEScan() {
	defer func() {
		// 扫描结束时确保状态正确
		bm.mutex.Lock()
		if bm.discovering {
			bm.discovering = false
			if bm.discoveryListener != nil {
				go bm.discoveryListener.OnDiscoveryStop()
			}
		}
		bm.mutex.Unlock()
	}()

	err := bm.adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		// 检查扫描上下文是否已取消
		select {
		case <-bm.scanCtx.Done():
			return
		default:
		}

		// 检查是否仍在扫描
		if !bm.IsDiscovering() {
			return
		}

		// 创建设备信息 (所有发现的设备都是BLE设备)
		device := &types.BluetoothDevice{
			Name:    result.LocalName(),
			Address: result.Address.String(),
			RSSI:    int(result.RSSI),
		}

		// 通知监听器
		if bm.discoveryListener != nil {
			bm.discoveryListener.OnDeviceFound(device)
		}
	})

	if err != nil {
		fmt.Printf("BLE scan error: %v\n", err)
	}
}

// GetConnection 获取指定设备的连接
func (bm *BluetoothManagerImpl) GetConnection(address string) interfaces.Connection {
	bm.mutex.RLock()
	defer bm.mutex.RUnlock()
	return bm.connections[address]
}

// CreateConnection 创建新的连接
func (bm *BluetoothManagerImpl) CreateConnection(device *types.BluetoothDevice, listener interfaces.ConnectListener) (interfaces.Connection, error) {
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
	conn := NewBluetoothConnection(bm.adapter, device, listener)

	bm.connections[device.Address] = conn
	return conn, nil
}

// RemoveConnection 移除连接
func (bm *BluetoothManagerImpl) RemoveConnection(address string) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()
	delete(bm.connections, address)
}

// SetDiscoveryListener 设置扫描监听器
func (bm *BluetoothManagerImpl) SetDiscoveryListener(listener interfaces.DiscoveryListener) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()
	bm.discoveryListener = listener
}

// SetBluetoothStateListener 设置蓝牙状态监听器
func (bm *BluetoothManagerImpl) SetBluetoothStateListener(listener interfaces.BluetoothStateListener) {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()
	bm.bluetoothStateListener = listener
}

// ConnectToDevice 连接到BLE设备
func (bm *BluetoothManagerImpl) ConnectToDevice(address string, timeout time.Duration) (*bluetooth.Device, error) {
	if !bm.initialized {
		return nil, errors.New("bluetooth manager not initialized")
	}

	// 解析地址
	mac, err := bluetooth.ParseMAC(address)
	if err != nil {
		return nil, fmt.Errorf("invalid address format: %w", err)
	}

	// 创建Address结构
	addr := bluetooth.Address{MACAddress: bluetooth.MACAddress{MAC: mac}}

	// 连接到设备
	device, err := bm.adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to device: %w", err)
	}

	return &device, nil
}

// GetAdapter 获取蓝牙适配器
func (bm *BluetoothManagerImpl) GetAdapter() *bluetooth.Adapter {
	return bm.adapter
}

// ScanServiceCharacteristics 扫描指定设备的所有服务特征
func (bm *BluetoothManagerImpl) ScanServiceCharacteristics(deviceAddress string) (*types.ServiceScanResult, error) {
	if !bm.initialized {
		return nil, errors.New("bluetooth manager not initialized")
	}

	// 连接到设备
	device, err := bm.ConnectToDevice(deviceAddress, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to device: %w", err)
	}
	defer device.Disconnect()

	// 发现所有服务
	services, err := device.DiscoverServices(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to discover services: %w", err)
	}

	result := &types.ServiceScanResult{
		DeviceAddress:    deviceAddress,
		Services:         make([]types.ServiceInfo, 0),
		TotalServices:    len(services),
		WritableServices: 0,
	}

	// 遍历每个服务
	for _, service := range services {
		serviceInfo := types.ServiceInfo{
			UUID:            service.UUID().String(),
			Characteristics: make([]types.CharacteristicInfo, 0),
			WritableChars:   make([]string, 0),
		}

		// 发现服务的特征
		characteristics, err := service.DiscoverCharacteristics(nil)
		if err != nil {
			fmt.Printf("Warning: failed to discover characteristics for service %s: %v\n", serviceInfo.UUID, err)
			continue
		}

		hasWritableChar := false

		// 分析每个特征
		for _, char := range characteristics {
			charInfo := bm.analyzeCharacteristic(char)
			serviceInfo.Characteristics = append(serviceInfo.Characteristics, charInfo)

			// 如果特征支持写入，添加到可写特征列表
			if charInfo.CanWrite {
				serviceInfo.WritableChars = append(serviceInfo.WritableChars, charInfo.UUID)
				hasWritableChar = true
			}
		}

		// 如果服务包含可写特征，增加计数
		if hasWritableChar {
			result.WritableServices++
		}

		result.Services = append(result.Services, serviceInfo)
	}

	return result, nil
}

// ScanSpecificServiceCharacteristics 扫描指定设备指定服务的特征
func (bm *BluetoothManagerImpl) ScanSpecificServiceCharacteristics(deviceAddress, serviceUUID string) (*types.ServiceInfo, error) {
	if !bm.initialized {
		return nil, errors.New("bluetooth manager not initialized")
	}

	// 连接到设备
	device, err := bm.ConnectToDevice(deviceAddress, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to device: %w", err)
	}
	defer device.Disconnect()

	// 解析目标服务UUID
	targetUUID, err := bluetooth.ParseUUID(serviceUUID)
	if err != nil {
		return nil, fmt.Errorf("invalid service UUID: %w", err)
	}

	// 发现所有服务
	services, err := device.DiscoverServices(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to discover services: %w", err)
	}

	// 查找目标服务
	var targetService bluetooth.DeviceService
	var serviceFound bool

	for _, service := range services {
		if service.UUID().String() == targetUUID.String() {
			targetService = service
			serviceFound = true
			break
		}
	}

	if !serviceFound {
		return nil, fmt.Errorf("service not found: %s", serviceUUID)
	}

	// 创建服务信息
	serviceInfo := &types.ServiceInfo{
		UUID:            targetService.UUID().String(),
		Characteristics: make([]types.CharacteristicInfo, 0),
		WritableChars:   make([]string, 0),
	}

	// 发现服务的特征
	characteristics, err := targetService.DiscoverCharacteristics(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to discover characteristics: %w", err)
	}

	// 分析每个特征
	for _, char := range characteristics {
		charInfo := bm.analyzeCharacteristic(char)
		serviceInfo.Characteristics = append(serviceInfo.Characteristics, charInfo)

		// 如果特征支持写入，添加到可写特征列表
		if charInfo.CanWrite {
			serviceInfo.WritableChars = append(serviceInfo.WritableChars, charInfo.UUID)
		}
	}

	return serviceInfo, nil
}

// analyzeCharacteristic 分析特征属性
func (bm *BluetoothManagerImpl) analyzeCharacteristic(char bluetooth.DeviceCharacteristic) types.CharacteristicInfo {
	properties := char.Properties()
	charInfo := types.CharacteristicInfo{
		UUID:       char.UUID().String(),
		Properties: make([]string, 0),
		CanWrite:   false,
		CanRead:    false,
		CanNotify:  false,
	}

	// 检查各种属性
	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesRead) != 0 {
		charInfo.Properties = append(charInfo.Properties, "READ")
		charInfo.CanRead = true
	}

	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesWrite) != 0 {
		charInfo.Properties = append(charInfo.Properties, "WRITE")
		charInfo.CanWrite = true
	}

	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesWriteWithoutResponse) != 0 {
		charInfo.Properties = append(charInfo.Properties, "WRITE_WITHOUT_RESPONSE")
		charInfo.CanWrite = true
	}

	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesNotify) != 0 {
		charInfo.Properties = append(charInfo.Properties, "NOTIFY")
		charInfo.CanNotify = true
	}

	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesIndicate) != 0 {
		charInfo.Properties = append(charInfo.Properties, "INDICATE")
		charInfo.CanNotify = true
	}

	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesBroadcast) != 0 {
		charInfo.Properties = append(charInfo.Properties, "BROADCAST")
	}

	if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesAuthenticatedSignedWrites) != 0 {
		charInfo.Properties = append(charInfo.Properties, "AUTHENTICATED_SIGNED_WRITES")
		charInfo.CanWrite = true
	}

	return charInfo
}
