package args

import "github.com/prtmax/psdk-go/frame/father/command"

// BasicESCArg ESC基础参数接口
type BasicESCArg interface {
	// Header 获取命令头
	Header() []byte

	// Clause 生成命令子句
	Clause() *command.Clause

	// Newline 是否需要换行
	Newline() bool
}

// BaseESCArg ESC基础参数实现
type BaseESCArg struct {
	prependArgs []BasicESCArg
	appendArgs  []BasicESCArg
}

// Prepend 前置参数
func (b *BaseESCArg) Prepend(arg BasicESCArg) {
	b.prependArgs = append(b.prependArgs, arg)
}

// Append 后置参数
func (b *BaseESCArg) Append(arg BasicESCArg) {
	b.appendArgs = append(b.appendArgs, arg)
}

// Newline ESC命令不需要自动换行（与Java版本保持一致）
func (b *BaseESCArg) Newline() bool {
	return false
}
