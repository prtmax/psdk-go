package cpcl

import "github.com/prtmax/psdk-go/frame/device/adapter/basic"

// CPCL CPCL打印命令SDK主入口
type CPCL struct{}

// Generic 创建通用CPCL实例
func Generic(connectedDevice basic.ConnectedDevice) *GenericCPCL {
	return NewGenericCPCL(connectedDevice)
}
