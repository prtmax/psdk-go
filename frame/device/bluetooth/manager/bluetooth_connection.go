package manager

import (
	"fmt"
	"sync"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/interfaces"
	bluetoothTypes "github.com/prtmax/psdk-go/frame/device/bluetooth/types"

	"github.com/saltosystems/winrt-go/windows/devices/bluetooth/genericattributeprofile"
	"tinygo.org/x/bluetooth"
)

// BluetoothConnection 基于tinygo.org/x/bluetooth的蓝牙连接实现
type BluetoothConnection struct {
	mutex               sync.RWMutex
	adapter             *bluetooth.Adapter
	device              *bluetoothTypes.BluetoothDevice
	listener            interfaces.ConnectListener
	state               bluetoothTypes.ConnectionState
	released            bool
	bluetoothDevice     *bluetooth.Device
	writeCharacteristic bluetooth.DeviceCharacteristic
	readCharacteristic  bluetooth.DeviceCharacteristic
	readQueue           chan []byte
	writeTimeout        time.Duration
	readTimeout         time.Duration
	connectTimeout      time.Duration
}

// NewBluetoothConnection 创建新的蓝牙连接
func NewBluetoothConnection(adapter *bluetooth.Adapter, device *bluetoothTypes.BluetoothDevice, listener interfaces.ConnectListener) *BluetoothConnection {
	return &BluetoothConnection{
		adapter:        adapter,
		device:         device,
		listener:       listener,
		state:          bluetoothTypes.StateDisconnected,
		readQueue:      make(chan []byte, 100),
		writeTimeout:   time.Second * 5,
		readTimeout:    time.Second * 5,
		connectTimeout: time.Second * 10,
	}
}

// GetDevice 获取蓝牙设备信息
func (bc *BluetoothConnection) GetDevice() *bluetoothTypes.BluetoothDevice {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.device
}

// Connect 连接到指定UUID的服务
func (bc *BluetoothConnection) Connect(serviceUUID string) error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if bc.released {
		err := fmt.Errorf("connection already released")
		if bc.listener != nil {
			go bc.listener.OnConnectFail(err.Error(), err)
		}
		return err
	}

	if bc.state == bluetoothTypes.StateConnected {
		err := fmt.Errorf("already connected")
		if bc.listener != nil {
			go bc.listener.OnConnectFail(err.Error(), err)
		}
		return err
	}

	bc.setState(bluetoothTypes.StateConnecting)

	// 解析设备地址
	mac, err := bluetooth.ParseMAC(bc.device.Address)
	if err != nil {
		bc.setState(bluetoothTypes.StateDisconnected)
		if bc.listener != nil {
			go bc.listener.OnConnectFail(fmt.Sprintf("invalid address: %v", err), err)
		}
		return err
	}

	// 创建Address结构
	addr := bluetooth.Address{MACAddress: bluetooth.MACAddress{MAC: mac}}

	// 连接到设备
	bleDevice, err := bc.adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		bc.setState(bluetoothTypes.StateDisconnected)
		if bc.listener != nil {
			go bc.listener.OnConnectFail(fmt.Sprintf("connect failed: %v", err), err)
		}
		return err
	}

	bc.bluetoothDevice = &bleDevice

	// 发现服务和特征值
	err = bc.discoverServices(serviceUUID)
	if err != nil {
		bc.setState(bluetoothTypes.StateDisconnected)
		if bc.listener != nil {
			go bc.listener.OnConnectFail(fmt.Sprintf("service discovery failed: %v", err), err)
		}
		return err
	}

	bc.setState(bluetoothTypes.StateConnected)
	if bc.listener != nil {
		go bc.listener.OnConnectSuccess(bc)
	}

	return nil
}

// discoverServices 发现服务和特征值
func (bc *BluetoothConnection) discoverServices(serviceUUID string) error {
	// 发现服务
	services, err := bc.bluetoothDevice.DiscoverServices(nil)
	if err != nil {
		return fmt.Errorf("failed to discover services: %w", err)
	}

	// 查找目标服务
	var targetService bluetooth.DeviceService
	var serviceFound bool

	// 如果没有指定服务UUID，使用默认的服务UUID
	if serviceUUID == "" {
		serviceUUID = bluetoothTypes.ServiceUUID
	}

	targetServiceUUID, err := bluetooth.ParseUUID(serviceUUID)
	if err != nil {
		return fmt.Errorf("invalid service UUID: %w", err)
	}

	for _, service := range services {
		if service.UUID().String() == targetServiceUUID.String() {
			targetService = service
			serviceFound = true
			break
		}
	}

	if !serviceFound {
		return fmt.Errorf("target service not found: %s", serviceUUID)
	}

	// 发现特征值
	characteristics, err := targetService.DiscoverCharacteristics(nil)
	if err != nil {
		return fmt.Errorf("failed to discover characteristics: %w", err)
	}

	for _, char := range characteristics {
		properties := char.Properties()

		if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesRead) != 0 {
			bc.readCharacteristic = char
		}

		if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesWrite) != 0 ||
			properties&uint32(genericattributeprofile.GattCharacteristicPropertiesWriteWithoutResponse) != 0 {
			bc.writeCharacteristic = char
		}

		if properties&uint32(genericattributeprofile.GattCharacteristicPropertiesNotify) != 0 ||
			properties&uint32(genericattributeprofile.GattCharacteristicPropertiesIndicate) != 0 {
			bc.readCharacteristic = char
			// 启用通知
			err = char.EnableNotifications(bc.handleNotification)
			if err != nil {
				bc.readCharacteristic = bluetooth.DeviceCharacteristic{}
				continue
			}
		}

		// 如果已经找到读写特征，可以提前退出
		if bc.writeCharacteristic.UUID().String() != "" && bc.readCharacteristic.UUID().String() != "" {
			break
		}
	}

	if bc.writeCharacteristic.UUID().String() == "" {
		return fmt.Errorf("write characteristic not found")
	}

	if bc.readCharacteristic.UUID().String() == "" {
		return fmt.Errorf("read characteristic not found")
	}

	return nil
}

// handleNotification 处理通知
func (bc *BluetoothConnection) handleNotification(buf []byte) {
	if bc.released {
		return
	}

	select {
	case bc.readQueue <- buf:
		// 数据放入队列成功
	default:
		// 队列满，丢弃数据
	}
}

// Disconnect 断开连接
func (bc *BluetoothConnection) Disconnect() error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if bc.bluetoothDevice != nil {
		err := bc.bluetoothDevice.Disconnect()
		bc.bluetoothDevice = nil
		bc.setState(bluetoothTypes.StateDisconnected)
		return err
	}

	bc.setState(bluetoothTypes.StateDisconnected)
	return nil
}

// Release 释放连接资源
func (bc *BluetoothConnection) Release() error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if bc.released {
		return nil
	}

	if bc.bluetoothDevice != nil {
		bc.bluetoothDevice.Disconnect()
		bc.bluetoothDevice = nil
	}

	bc.released = true
	bc.setState(bluetoothTypes.StateReleased)

	// 关闭队列
	close(bc.readQueue)

	// 从管理器中移除此连接
	GetInstance().RemoveConnection(bc.device.Address)

	return nil
}

// IsConnected 是否已连接
func (bc *BluetoothConnection) IsConnected() bool {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.state == bluetoothTypes.StateConnected
}

// IsReleased 是否已释放
func (bc *BluetoothConnection) IsReleased() bool {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.released
}

// GetState 获取连接状态
func (bc *BluetoothConnection) GetState() bluetoothTypes.ConnectionState {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.state
}

// SetState 设置连接状态
func (bc *BluetoothConnection) SetState(state bluetoothTypes.ConnectionState) {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()
	bc.setState(state)
}

// Write 实现ConnectedDevice接口的写方法
func (bc *BluetoothConnection) Write(data []byte) (types.WriteReporter, error) {
	if !bc.IsConnected() {
		return types.WriteReporter{}, fmt.Errorf("not connected")
	}

	if bc.writeCharacteristic.UUID().String() == "" {
		return types.WriteReporter{}, fmt.Errorf("write characteristic not available")
	}

	// 通常有MTU限制，需要分包发送
	const maxMTU = 20 // 默认MTU大小
	totalBytes := len(data)
	sentBytes := 0

	for sentBytes < totalBytes {
		end := sentBytes + maxMTU
		if end > totalBytes {
			end = totalBytes
		}

		chunk := data[sentBytes:end]

		// 先尝试WriteWithoutResponse，如果不支持则使用Write
		_, err := bc.writeCharacteristic.WriteWithoutResponse(chunk)
		if err != nil {
			// 如果WriteWithoutResponse失败，尝试使用Write
			_, err = bc.writeCharacteristic.Write(chunk)
			if err != nil {
				return types.WriteReporter{
					BytesWritten: sentBytes,
					Success:      false,
					Error:        err.Error(),
				}, err
			}
		}

		sentBytes += len(chunk)

		// 短暂延迟，避免发送过快
		time.Sleep(time.Millisecond * 10)
	}

	reporter := types.WriteReporter{
		BytesWritten: sentBytes,
		Success:      true,
	}

	return reporter, nil
}

// Read 实现ConnectedDevice接口的读方法
func (bc *BluetoothConnection) Read() ([]byte, error) {
	if !bc.IsConnected() {
		return nil, fmt.Errorf("not connected")
	}

	select {
	case data := <-bc.readQueue:
		return data, nil
	case <-time.After(bc.readTimeout):
		return nil, fmt.Errorf("read timeout")
	}
}

// DeviceName 获取设备名称
func (bc *BluetoothConnection) DeviceName() string {
	if bc.device == nil {
		return ""
	}
	return bc.device.Name
}

// ConnectionState 获取连接状态（适配器接口）
func (bc *BluetoothConnection) ConnectionState() string {
	return bc.GetState().String()
}

// setState 内部设置状态方法（需要已持有锁）
func (bc *BluetoothConnection) setState(state bluetoothTypes.ConnectionState) {
	bc.state = state
	if bc.listener != nil {
		go bc.listener.OnConnectionStateChanged(bc.device, state)
	}
}

// SetWriteTimeout 设置写超时
func (bc *BluetoothConnection) SetWriteTimeout(timeout time.Duration) {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()
	bc.writeTimeout = timeout
}

// SetReadTimeout 设置读超时
func (bc *BluetoothConnection) SetReadTimeout(timeout time.Duration) {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()
	bc.readTimeout = timeout
}

// SetConnectTimeout 设置连接超时
func (bc *BluetoothConnection) SetConnectTimeout(timeout time.Duration) {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()
	bc.connectTimeout = timeout
}
