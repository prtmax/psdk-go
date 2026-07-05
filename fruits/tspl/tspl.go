package tspl

import "github.com/prtmax/psdk-go/frame/device/adapter/basic"

// TSPL TSPL打印命令SDK主入口
type TSPL struct{}

// Generic 创建通用TSPL实例
func Generic(connectedDevice basic.ConnectedDevice) *GenericTSPL {
	return NewGenericTSPL(connectedDevice)
}
