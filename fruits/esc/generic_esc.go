package esc

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/fruits/esc/types"
)

// GenericESC 通用ESC实现
type GenericESC struct {
	*BasicESC
}

// NewGenericESC 创建新的通用ESC实例
func NewGenericESC(device basic.ConnectedDevice) *GenericESC {
	return &GenericESC{
		BasicESC: NewBasicESC(device, types.Generic),
	}
}
