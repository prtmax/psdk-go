package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// EInfo ESC信息查询参数
type EInfo struct {
	BaseESCArg
}

// NewEInfo 创建新的信息查询参数
func NewEInfo() *EInfo {
	return &EInfo{}
}

// Header 获取命令头
func (e *EInfo) Header() []byte {
	return []byte{0x10, 0xFF, 0x70}
}

// Clause 生成命令子句
func (e *EInfo) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EInfo) Newline() bool {
	return false
}

// EMac ESC MAC地址查询参数
type EMac struct {
	BaseESCArg
}

// NewEMac 创建新的MAC地址查询参数
func NewEMac() *EMac {
	return &EMac{}
}

// Header 获取命令头
func (e *EMac) Header() []byte {
	return []byte{0x10, 0xFF, 0x30, 0x12}
}

// Clause 生成命令子句
func (e *EMac) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EMac) Newline() bool {
	return false
}

// EName ESC名称查询参数
type EName struct {
	BaseESCArg
}

// NewEName 创建新的名称查询参数
func NewEName() *EName {
	return &EName{}
}

// Header 获取命令头
func (e *EName) Header() []byte {
	return []byte{0x10, 0xFF, 0x30, 0x11}
}

// Clause 生成命令子句
func (e *EName) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EName) Newline() bool {
	return false
}

// EModel ESC型号查询参数
type EModel struct {
	BaseESCArg
}

// NewEModel 创建新的型号查询参数
func NewEModel() *EModel {
	return &EModel{}
}

// Header 获取命令头
func (e *EModel) Header() []byte {
	return []byte{0x10, 0xFF, 0x20, 0xF0}
}

// Clause 生成命令子句
func (e *EModel) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EModel) Newline() bool {
	return false
}

// EPrinterVersion ESC打印机版本查询参数
type EPrinterVersion struct {
	BaseESCArg
}

// NewEPrinterVersion 创建新的打印机版本查询参数
func NewEPrinterVersion() *EPrinterVersion {
	return &EPrinterVersion{}
}

// Header 获取命令头
func (e *EPrinterVersion) Header() []byte {
	return []byte{0x10, 0xFF, 0x20, 0xF1}
}

// Clause 生成命令子句
func (e *EPrinterVersion) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EPrinterVersion) Newline() bool {
	return false
}
