package esc

import "github.com/prtmax/psdk-go/frame/device/adapter/basic"

// ESC ESC打印命令SDK主入口
type ESC struct{}

// Generic 创建通用ESC实例
func Generic(connectedDevice basic.ConnectedDevice) *GenericESC {
	return NewGenericESC(connectedDevice)
}
