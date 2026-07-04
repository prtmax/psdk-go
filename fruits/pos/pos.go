package pos

import "psdk/frame/device/adapter/basic"

// POS POS打印命令SDK主入口
type POS struct{}

// Generic 创建通用POS实例
func Generic(connectedDevice basic.ConnectedDevice) *GenericPOS {
	return NewGenericPOS(connectedDevice)
}
