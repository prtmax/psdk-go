package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// PaperType 纸张类型枚举
type PaperType int

const (
	// PaperTypeNormal 普通纸
	PaperTypeNormal PaperType = 0
	// PaperTypeLabel 标签纸
	PaperTypeLabel PaperType = 1
	// PaperTypeBlack 黑标纸
	PaperTypeBlack PaperType = 2
)

// EPaperType ESC纸张类型参数
type EPaperType struct {
	BaseESCArg
	PaperType PaperType // 纸张类型
}

// NewEPaperType 创建新的纸张类型参数
func NewEPaperType() *EPaperType {
	return &EPaperType{
		PaperType: PaperTypeNormal,
	}
}

// SetPaperType 设置纸张类型
func (e *EPaperType) SetPaperType(paperType PaperType) *EPaperType {
	e.PaperType = paperType
	return e
}

// Header 获取命令头
func (e *EPaperType) Header() []byte {
	return []byte{0x10, 0xff, 0x10, 0x03}
}

// Clause 生成命令子句
func (e *EPaperType) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, byte(e.PaperType))
	return command.BinaryClause(data)
}

// Newline 不需要换行
func (e *EPaperType) Newline() bool {
	return false
}

type PaperTypeQ3 byte

const (
	Q3AdhesiveGap PaperTypeQ3 = iota
	Q3TransparentBlackMark
	Q3Continuous
)

// EPaperTypeQ3 sets media type. Use EGetPaperTypeQ3 to query it.
type EPaperTypeQ3 struct {
	BaseESCArg
	PaperType PaperTypeQ3
}

// NewEPaperTypeQ3 创建新的Q3纸张类型查询参数
func NewEPaperTypeQ3() *EPaperTypeQ3 {
	return &EPaperTypeQ3{PaperType: Q3Continuous}
}

// Header 获取命令头
func (e *EPaperTypeQ3) Header() []byte {
	return []byte{0x10, 0xff, 0x84}
}

// Clause 生成命令子句
func (e *EPaperTypeQ3) Clause() *command.Clause {
	return command.BinaryClause([]byte{0x10, 0xff, 0x84, byte(e.PaperType)})
}

// Newline 不需要换行
func (e *EPaperTypeQ3) Newline() bool {
	return false
}

// EGetPaperTypeQ3 ESC获取Q3纸张类型参数
type EGetPaperTypeQ3 struct {
	BaseESCArg
}

// NewEGetPaperTypeQ3 创建新的获取Q3纸张类型参数
func NewEGetPaperTypeQ3() *EGetPaperTypeQ3 {
	return &EGetPaperTypeQ3{}
}

// Header 获取命令头
func (e *EGetPaperTypeQ3) Header() []byte {
	return []byte{0x10, 0xff, 0x85}
}

// Clause 生成命令子句
func (e *EGetPaperTypeQ3) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EGetPaperTypeQ3) Newline() bool {
	return false
}

// ELearnLabelGap ESC学习标签间隙参数
type ELearnLabelGap struct {
	BaseESCArg
}

// NewELearnLabelGap 创建新的学习标签间隙参数
func NewELearnLabelGap() *ELearnLabelGap {
	return &ELearnLabelGap{}
}

// Header 获取命令头
func (e *ELearnLabelGap) Header() []byte {
	return []byte{0x10, 0xFF, 0x03}
}

// Clause 生成命令子句
func (e *ELearnLabelGap) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}
