package cpcl

import (
	"psdk/frame/device/adapter/basic"
	"psdk/fruits/cpcl/types"
)

// GenericCPCL 通用CPCL实现
type GenericCPCL struct {
	*BasicCPCL
}

// NewGenericCPCL 创建新的通用CPCL实例
func NewGenericCPCL(device basic.ConnectedDevice) *GenericCPCL {
	return &GenericCPCL{
		BasicCPCL: NewBasicCPCL(device, types.Generic),
	}
}
