package interfaces

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

// Connection 蓝牙连接接口
type Connection interface {
	basic.ConnectedDevice

	// GetDevice 获取蓝牙设备信息
	GetDevice() *types.BluetoothDevice

	// Connect 连接到指定UUID的服务
	Connect(serviceUUID string) error

	// Disconnect 断开连接
	Disconnect() error

	// Release 释放连接资源
	Release() error

	// IsConnected 是否已连接
	IsConnected() bool

	// IsReleased 是否已释放
	IsReleased() bool

	// GetState 获取连接状态
	GetState() types.ConnectionState

	// SetState 设置连接状态
	SetState(state types.ConnectionState)
}
