package manager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/interfaces"
	bluetoothTypes "github.com/prtmax/psdk-go/frame/device/bluetooth/types"

	"tinygo.org/x/bluetooth"
)

// BluetoothConnection 基于tinygo.org/x/bluetooth的蓝牙连接实现
type BluetoothConnection struct {
	mutex               sync.RWMutex
	writeGate           chan struct{}
	session             context.Context
	cancel              context.CancelFunc
	open                channelOpener
	channel             packetChannel
	adapter             *bluetooth.Adapter
	device              *bluetoothTypes.BluetoothDevice
	listener            interfaces.ConnectListener
	state               bluetoothTypes.ConnectionState
	released            bool
	bluetoothDevice     *bluetooth.Device
	writeCharacteristic *bluetooth.DeviceCharacteristic
	readCharacteristic  *bluetooth.DeviceCharacteristic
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
		writeGate:      make(chan struct{}, 1),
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

	if bc.state == bluetoothTypes.StateConnected || bc.session != nil {
		err := fmt.Errorf("already connected")
		if bc.listener != nil {
			go bc.listener.OnConnectFail(err.Error(), err)
		}
		return err
	}

	bc.setState(bluetoothTypes.StateConnecting)
	bc.session, bc.cancel = context.WithCancel(context.Background())
	bc.readQueue = make(chan []byte, 100)
	if bc.open != nil && (serviceUUID == "" || strings.EqualFold(serviceUUID, bluetoothTypes.ServiceUUID)) {
		return bc.connectChannel()
	}

	// 解析设备地址
	addr, err := parseAddress(bc.device.Address)
	if err != nil {
		bc.closeTransport()
		bc.setState(bluetoothTypes.StateDisconnected)
		if bc.listener != nil {
			go bc.listener.OnConnectFail(fmt.Sprintf("invalid address: %v", err), err)
		}
		return err
	}

	// 连接到设备
	bleDevice, err := bc.adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		bc.closeTransport()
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
		bc.closeTransport()
		bc.setState(bluetoothTypes.StateDisconnected)
		if bc.listener != nil {
			go bc.listener.OnConnectFail(fmt.Sprintf("service discovery failed: %v", err), err)
		}
		return err
	}

	bc.connectedState()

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

	for i := range characteristics {
		char := &characteristics[i]
		properties := characteristicProperties(*char)

		if properties&propRead != 0 {
			bc.readCharacteristic = char
		}

		if properties&propWrite != 0 ||
			properties&propWriteWithoutResponse != 0 {
			bc.writeCharacteristic = char
		}

		if properties&propNotify != 0 ||
			properties&propIndicate != 0 {
			bc.readCharacteristic = char
			// 启用通知
			queue := bc.readQueue
			err = char.EnableNotifications(func(buf []byte) {
				select {
				case queue <- append([]byte(nil), buf...):
				default:
				}
			})
			if err != nil {
				bc.readCharacteristic = nil
				continue
			}
		}

		// 如果已经找到读写特征，可以提前退出
		if bc.writeCharacteristic != nil && bc.readCharacteristic != nil {
			break
		}
	}

	if bc.writeCharacteristic == nil {
		return fmt.Errorf("write characteristic not found")
	}

	if bc.readCharacteristic == nil {
		return fmt.Errorf("read characteristic not found")
	}

	return nil
}

// closeTransport runs with the connection locked. Each session owns its
// notification queue so callbacks from a previous connection cannot leak in.
func (bc *BluetoothConnection) closeTransport() error {
	if bc.cancel != nil {
		bc.cancel()
		bc.cancel = nil
		bc.session = nil
	}
	if bc.channel != nil {
		ch := bc.channel
		bc.channel = nil
		return ch.Close()
	}
	bc.writeCharacteristic = nil
	bc.readCharacteristic = nil
	if bc.bluetoothDevice != nil {
		d := bc.bluetoothDevice
		bc.bluetoothDevice = nil
		return d.Disconnect()
	}
	return nil
}

func (bc *BluetoothConnection) Disconnect() error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()
	if bc.released {
		return nil
	}
	err := bc.closeTransport()
	bc.setState(bluetoothTypes.StateDisconnected)
	return err
}

// Release 释放连接资源
func (bc *BluetoothConnection) Release() error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if bc.released {
		return nil
	}

	bc.closeTransport()
	bc.released = true
	bc.setState(bluetoothTypes.StateReleased)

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
	bc.mutex.RLock()
	timeout := bc.writeTimeout
	bc.mutex.RUnlock()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return bc.WriteContext(ctx, data)
}

// WriteContext uses ctx for the complete write. The native characteristic
// implementation can only observe cancellation between platform GATT calls.
func (bc *BluetoothConnection) WriteContext(ctx context.Context, data []byte) (types.WriteReporter, error) {
	select {
	case <-ctx.Done():
		return types.WriteReporter{}, ctx.Err()
	case bc.writeGate <- struct{}{}:
		defer func() { <-bc.writeGate }()
	}
	if err := ctx.Err(); err != nil {
		return types.WriteReporter{}, err
	}
	bc.mutex.RLock()
	if bc.state != bluetoothTypes.StateConnected {
		bc.mutex.RUnlock()
		return types.WriteReporter{}, fmt.Errorf("not connected")
	}
	if ch := bc.channel; ch != nil {
		bc.mutex.RUnlock()
		return writePacket(ctx, ch, data)
	}
	defer bc.mutex.RUnlock()
	if bc.writeCharacteristic == nil {
		return types.WriteReporter{}, fmt.Errorf("write characteristic not available")
	}

	// 通常有MTU限制，需要分包发送
	const maxMTU = 20 // 默认MTU大小
	totalBytes := len(data)
	sentBytes := 0
	var pacing *time.Timer

	for sentBytes < totalBytes {
		if err := ctx.Err(); err != nil {
			return types.WriteReporter{BytesWritten: sentBytes, Error: err.Error()}, err
		}
		end := sentBytes + maxMTU
		if end > totalBytes {
			end = totalBytes
		}

		chunk := data[sentBytes:end]

		// 先尝试WriteWithoutResponse，如果不支持则使用Write
		written, err := bc.writeCharacteristic.WriteWithoutResponse(chunk)
		if err != nil {
			// 如果WriteWithoutResponse失败，尝试使用Write
			if writer, ok := interface{}(bc.writeCharacteristic).(interface{ Write([]byte) (int, error) }); ok && written == 0 {
				written, err = writer.Write(chunk)
			}
			if err != nil {
				return types.WriteReporter{
					BytesWritten: sentBytes + written,
					Success:      false,
					Error:        err.Error(),
				}, err
			}
		}

		sentBytes += written
		if written != len(chunk) {
			return types.WriteReporter{BytesWritten: sentBytes, Error: io.ErrShortWrite.Error()}, io.ErrShortWrite
		}

		if pacing == nil {
			pacing = time.NewTimer(10 * time.Millisecond)
			defer pacing.Stop()
		} else {
			pacing.Reset(10 * time.Millisecond)
		}
		select {
		case <-pacing.C:
		case <-ctx.Done():
			err := ctx.Err()
			return types.WriteReporter{BytesWritten: sentBytes, Error: err.Error()}, err
		}
	}

	reporter := types.WriteReporter{
		BytesWritten: sentBytes,
		Success:      true,
	}

	return reporter, nil
}

// Read 实现ConnectedDevice接口的读方法
func (bc *BluetoothConnection) Read() ([]byte, error) {
	bc.mutex.RLock()
	timeout := bc.readTimeout
	bc.mutex.RUnlock()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	data, err := bc.ReadContext(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, fmt.Errorf("read timeout")
	}
	return data, err
}

// ReadContext reads one notification and leaves the queue untouched if the
// operation was already canceled.
func (bc *BluetoothConnection) ReadContext(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	bc.mutex.RLock()
	if bc.state != bluetoothTypes.StateConnected || bc.session == nil {
		bc.mutex.RUnlock()
		return nil, fmt.Errorf("not connected")
	}
	queue, session := bc.readQueue, bc.session
	bc.mutex.RUnlock()
	select {
	case <-session.Done():
		return nil, fmt.Errorf("not connected")
	case data := <-queue:
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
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
