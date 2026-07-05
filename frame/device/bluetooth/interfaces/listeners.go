package interfaces

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

// ConnectListener 连接监听器接口
type ConnectListener interface {
	// OnConnectSuccess 连接成功回调
	OnConnectSuccess(device basic.ConnectedDevice)

	// OnConnectFail 连接失败回调
	OnConnectFail(errMsg string, err error)

	// OnConnectionStateChanged 连接状态变化回调
	OnConnectionStateChanged(device *types.BluetoothDevice, state types.ConnectionState)
}

// DiscoveryListener 设备发现监听器接口
type DiscoveryListener interface {
	// OnDiscoveryStart 开始扫描回调
	OnDiscoveryStart()

	// OnDiscoveryStop 扫描结束回调
	OnDiscoveryStop()

	// OnDeviceFound 发现设备回调
	OnDeviceFound(device *types.BluetoothDevice)
}

// BluetoothStateListener 蓝牙状态监听器接口
type BluetoothStateListener interface {
	// OnBluetoothAdapterStateChanged 蓝牙适配器状态变化回调
	OnBluetoothAdapterStateChanged(enabled bool)
}
