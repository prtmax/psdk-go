package cpcl

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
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
