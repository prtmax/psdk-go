package wifi

import "github.com/prtmax/psdk-go/frame/device/adapter/basic"

// WIFI WiFi配置命令SDK主入口
type WIFI struct{}

// Generic 创建通用WiFi实例
func Generic(connectedDevice basic.ConnectedDevice) *GenericWIFI {
	return NewGenericWIFI(connectedDevice)
}
