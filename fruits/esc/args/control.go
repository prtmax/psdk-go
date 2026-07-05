package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// EThickness ESC线条粗细参数
type EThickness struct {
	BaseESCArg
	Thickness int // 线条粗细 1-8
}

// NewEThickness 创建新的粗细参数
func NewEThickness() *EThickness {
	return &EThickness{
		Thickness: 1,
	}
}

// SetThickness 设置粗细
func (e *EThickness) SetThickness(thickness int) *EThickness {
	e.Thickness = thickness
	return e
}

// Header 获取命令头
func (e *EThickness) Header() []byte {
	return []byte{0x10, 0xFF, 0x10, 0x00}
}

// Clause 生成命令子句
func (e *EThickness) Clause() *command.Clause {
	data := make([]byte, 5)
	copy(data[0:4], e.Header())
	data[4] = byte(e.Thickness)
	return command.BinaryClause(data)
}

// EEnable ESC使能打印机参数
type EEnable struct {
	BaseESCArg
}

// NewEEnable 创建新的使能参数
func NewEEnable() *EEnable {
	return &EEnable{}
}

// Header 获取命令头
func (e *EEnable) Header() []byte {
	return []byte{0x10, 0xFF, 0xFE, 0x01}
}

// Clause 生成命令子句
func (e *EEnable) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EEnable) Newline() bool {
	return false
}

// EFooter ESC包尾参数
type EFooter struct {
	BaseESCArg
}

// NewEFooter 创建新的包尾参数
func NewEFooter() *EFooter {
	return &EFooter{}
}

// Header 获取包尾
func (e *EFooter) Header() []byte {
	return []byte{0x10, 0xFF, 0xFE, 0x45}
}

// Clause 生成命令子句
func (e *EFooter) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EFooter) Newline() bool {
	return false
}

// ECut ESC切纸参数
type ECut struct {
	BaseESCArg
}

// NewECut 创建新的切纸参数
func NewECut() *ECut {
	return &ECut{}
}

// Header 获取命令头
func (e *ECut) Header() []byte {
	return []byte{0x1d, 0x56, 0x00}
}

// Clause 生成命令子句
func (e *ECut) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}
