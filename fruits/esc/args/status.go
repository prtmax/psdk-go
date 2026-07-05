package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// EBatteryVolume ESC查询电池电量参数
type EBatteryVolume struct {
	BaseESCArg
}

// NewEBatteryVolume 创建新的电池电量查询参数
func NewEBatteryVolume() *EBatteryVolume {
	return &EBatteryVolume{}
}

// Header 获取命令头
func (e *EBatteryVolume) Header() []byte {
	return []byte{0x10, 0xFF, 0x50, 0xF1}
}

// Clause 生成命令子句
func (e *EBatteryVolume) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EBatteryVolume) Newline() bool {
	return false
}

// EState ESC查询状态参数
type EState struct {
	BaseESCArg
}

// NewEState 创建新的状态查询参数
func NewEState() *EState {
	return &EState{}
}

// Header 获取命令头
func (e *EState) Header() []byte {
	return []byte{0x10, 0xFF, 0x40}
}

// Clause 生成命令子句
func (e *EState) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EState) Newline() bool {
	return false
}

// ESN ESC查询序列号参数
type ESN struct {
	BaseESCArg
}

// NewESN 创建新的序列号查询参数
func NewESN() *ESN {
	return &ESN{}
}

// Header 获取命令头
func (e *ESN) Header() []byte {
	return []byte{0x10, 0xFF, 0x20, 0xF2}
}

// Clause 生成命令子句
func (e *ESN) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *ESN) Newline() bool {
	return false
}

// EVersion ESC查询版本参数
type EVersion struct {
	BaseESCArg
}

// NewEVersion 创建新的版本查询参数
func NewEVersion() *EVersion {
	return &EVersion{}
}

// Header 获取命令头
func (e *EVersion) Header() []byte {
	return []byte{0x10, 0xFF, 0x30, 0x10}
}

// Clause 生成命令子句
func (e *EVersion) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EVersion) Newline() bool {
	return false
}
