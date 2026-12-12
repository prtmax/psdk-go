package manager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/interfaces"
	bluetoothTypes "github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

// BLEConnection BLE蓝牙连接实现
type BLEConnection struct {
	mutex        sync.RWMutex
	device       *bluetoothTypes.BluetoothDevice
	listener     interfaces.ConnectListener
	state        bluetoothTypes.ConnectionState
	released     bool
	done         chan struct{}
	readQueue    chan []byte
	writeQueue   chan []byte
	readTimeout  time.Duration
	writeTimeout time.Duration
}

// NewBLEConnection 创建新的BLE连接
func NewBLEConnection(device *bluetoothTypes.BluetoothDevice, listener interfaces.ConnectListener) *BLEConnection {
	return &BLEConnection{
		device:       device,
		listener:     listener,
		state:        bluetoothTypes.StateDisconnected,
		readQueue:    make(chan []byte, 100),
		writeQueue:   make(chan []byte, 100),
		readTimeout:  time.Second * 5,
		writeTimeout: time.Second * 5,
	}
}

// GetDevice 获取蓝牙设备信息
func (bc *BLEConnection) GetDevice() *bluetoothTypes.BluetoothDevice {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.device
}

// Connect 连接到指定UUID的服务
func (bc *BLEConnection) Connect(serviceUUID string) error {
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

	// 在实际实现中，这里会使用系统蓝牙API建立GATT连接
	// 由于Go没有直接的蓝牙API，这里使用模拟连接
	err := bc.simulateConnect()
	if err != nil {
		bc.setState(bluetoothTypes.StateDisconnected)
		if bc.listener != nil {
			go bc.listener.OnConnectFail(err.Error(), err)
		}
		return err
	}

	bc.done = make(chan struct{})
	bc.readQueue = make(chan []byte, 100)
	bc.writeQueue = make(chan []byte, 100)
	bc.setState(bluetoothTypes.StateConnected)
	if bc.listener != nil {
		go bc.listener.OnConnectSuccess(bc)
	}

	// 启动数据处理协程
	go simulateReads(bc.done, bc.readQueue)
	go simulateWrites(bc.done, bc.writeQueue)

	return nil
}

// Disconnect 断开连接
func (bc *BLEConnection) Disconnect() error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if bc.done != nil {
		close(bc.done)
		bc.done = nil
	}
	bc.setState(bluetoothTypes.StateDisconnected)
	return nil
}

// Release 释放连接资源
func (bc *BLEConnection) Release() error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if bc.released {
		return nil
	}

	if bc.done != nil {
		close(bc.done)
		bc.done = nil
	}
	bc.released = true
	bc.setState(bluetoothTypes.StateReleased)

	// 从管理器中移除此连接
	GetLegacyInstance().RemoveConnection(bc.device.Address)

	return nil
}

// IsConnected 是否已连接
func (bc *BLEConnection) IsConnected() bool {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.state == bluetoothTypes.StateConnected
}

// IsReleased 是否已释放
func (bc *BLEConnection) IsReleased() bool {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.released
}

// GetState 获取连接状态
func (bc *BLEConnection) GetState() bluetoothTypes.ConnectionState {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.state
}

// SetState 设置连接状态
func (bc *BLEConnection) SetState(state bluetoothTypes.ConnectionState) {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()
	bc.setState(state)
}

// Write 实现ConnectedDevice接口的写方法
func (bc *BLEConnection) Write(data []byte) (types.WriteReporter, error) {
	ctx, cancel := context.WithTimeout(context.Background(), bc.writeTimeout)
	defer cancel()
	report, err := bc.WriteContext(ctx, data)
	if errors.Is(err, context.DeadlineExceeded) {
		return types.WriteReporter{Error: "write timeout"}, fmt.Errorf("write timeout")
	}
	return report, err
}

func (bc *BLEConnection) WriteContext(ctx context.Context, data []byte) (types.WriteReporter, error) {
	if err := ctx.Err(); err != nil {
		return types.WriteReporter{}, err
	}
	bc.mutex.RLock()
	done, writes := bc.done, bc.writeQueue
	connected := bc.state == bluetoothTypes.StateConnected
	bc.mutex.RUnlock()
	if !connected || done == nil {
		return types.WriteReporter{}, fmt.Errorf("not connected")
	}

	select {
	case <-done:
		return types.WriteReporter{}, fmt.Errorf("not connected")
	case writes <- append([]byte(nil), data...):
		reporter := types.WriteReporter{
			BytesWritten: len(data),
			Success:      true,
		}
		return reporter, nil
	case <-ctx.Done():
		return types.WriteReporter{}, ctx.Err()
	}
}

// Read 实现ConnectedDevice接口的读方法
func (bc *BLEConnection) Read() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), bc.readTimeout)
	defer cancel()
	data, err := bc.ReadContext(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, fmt.Errorf("read timeout")
	}
	return data, err
}

func (bc *BLEConnection) ReadContext(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	bc.mutex.RLock()
	done, reads := bc.done, bc.readQueue
	connected := bc.state == bluetoothTypes.StateConnected
	bc.mutex.RUnlock()
	if !connected || done == nil {
		return nil, fmt.Errorf("not connected")
	}

	select {
	case <-done:
		return nil, fmt.Errorf("not connected")
	case data := <-reads:
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// DeviceName 获取设备名称
func (bc *BLEConnection) DeviceName() string {
	if bc.device == nil {
		return ""
	}
	return bc.device.Name
}

// ConnectionState 获取连接状态（适配器接口）
func (bc *BLEConnection) ConnectionState() string {
	return bc.GetState().String()
}

// setState 内部设置状态方法（需要已持有锁）
func (bc *BLEConnection) setState(state bluetoothTypes.ConnectionState) {
	bc.state = state
	if bc.listener != nil {
		go bc.listener.OnConnectionStateChanged(bc.device, state)
	}
}

// simulateConnect 模拟连接过程（实际实现中会替换为真实的BLE连接）
func (bc *BLEConnection) simulateConnect() error {
	// 模拟连接延迟
	time.Sleep(time.Millisecond * 200)

	// 在实际实现中，这里会建立真正的BLE GATT连接
	// 需要发现服务、特征值等
	// 实际项目中需要使用BLE库如 https://github.com/go-ble/ble

	return nil
}

// Each simulated connection generation has independent queues and cancellation.
func simulateReads(done <-chan struct{}, reads chan<- []byte) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			select {
			case reads <- []byte("simulated response"):
			default:
			}
		}
	}
}

func simulateWrites(done <-chan struct{}, writes <-chan []byte) {
	for {
		select {
		case <-done:
			return
		case <-writes:
			time.Sleep(10 * time.Millisecond)
		}
	}
}
