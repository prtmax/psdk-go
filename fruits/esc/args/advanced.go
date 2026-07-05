package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// EEnableGray ESC启用灰度参数
type EEnableGray struct {
	BaseESCArg
	Enable bool // 是否启用灰度
}

// NewEEnableGray 创建新的启用灰度参数
func NewEEnableGray() *EEnableGray {
	return &EEnableGray{
		Enable: true,
	}
}

// SetEnable 设置是否启用
func (e *EEnableGray) SetEnable(enable bool) *EEnableGray {
	e.Enable = enable
	return e
}

// Header 获取命令头
func (e *EEnableGray) Header() []byte {
	return []byte{0x10, 0xFF, 0xBD, 0x02}
}

// Clause 生成命令子句
func (e *EEnableGray) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	if e.Enable {
		data = append(data, 0x01)
	} else {
		data = append(data, 0x00)
	}
	return command.BinaryClause(data)
}

// EStopJob ESC停止作业参数
type EStopJob struct {
	BaseESCArg
}

// NewEStopJob 创建新的停止作业参数
func NewEStopJob() *EStopJob {
	return &EStopJob{}
}

// Header 获取命令头
func (e *EStopJob) Header() []byte {
	return []byte{0x10, 0xFF, 0xFE, 0x45}
}

// Clause 生成命令子句
func (e *EStopJob) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// ELineDotCut ESC点行进纸并切纸参数
type ELineDotCut struct {
	BaseESCArg
	Dot int // 进纸点数
}

// NewELineDotCut 创建新的点行进纸并切纸参数
func NewELineDotCut() *ELineDotCut {
	return &ELineDotCut{
		Dot: 0,
	}
}

// SetDot 设置进纸点数
func (e *ELineDotCut) SetDot(dot int) *ELineDotCut {
	e.Dot = dot
	return e
}

// Header 获取命令头
func (e *ELineDotCut) Header() []byte {
	return []byte{0x1d, 0x56, 0x42, 0x01}
}

// Clause 生成命令子句
func (e *ELineDotCut) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, byte(e.Dot))
	return command.BinaryClause(data)
}

// EBTType ESC蓝牙类型参数
type EBTType struct {
	BaseESCArg
	BTType int // 蓝牙类型
}

// NewEBTType 创建新的蓝牙类型参数
func NewEBTType() *EBTType {
	return &EBTType{
		BTType: 0,
	}
}

// SetBTType 设置蓝牙类型
func (e *EBTType) SetBTType(btType int) *EBTType {
	e.BTType = btType
	return e
}

// Header 获取命令头
func (e *EBTType) Header() []byte {
	return []byte{0x1F, 0xB2, 0x10}
}

// Clause 生成命令子句
func (e *EBTType) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, byte(e.BTType))
	return command.BinaryClause(data)
}

// ENN ESC NN参数
type ENN struct {
	BaseESCArg
	Value int // NN值
}

// NewENN 创建新的NN参数
func NewENN() *ENN {
	return &ENN{
		Value: 0,
	}
}

// SetValue 设置NN值
func (e *ENN) SetValue(value int) *ENN {
	e.Value = value
	return e
}

// Header 获取命令头
func (e *ENN) Header() []byte {
	return []byte{0x10, 0xFF, 0x20, 0xF9}
}

// Clause 生成命令子句
func (e *ENN) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, byte(e.Value))
	return command.BinaryClause(data)
}
