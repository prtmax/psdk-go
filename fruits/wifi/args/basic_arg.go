package args

import "github.com/prtmax/psdk-go/frame/father/command"

// BasicWIFIArg WiFi基础参数接口
type BasicWIFIArg interface {
	// Header 获取命令头
	Header() string

	// Clause 生成命令子句
	Clause() *command.Clause

	// Newline 是否需要换行
	Newline() bool
}

// BaseWIFIArg WiFi基础参数实现
type BaseWIFIArg struct {
	prependArgs []BasicWIFIArg
	appendArgs  []BasicWIFIArg
}

// Prepend 前置参数
func (b *BaseWIFIArg) Prepend(arg BasicWIFIArg) {
	b.prependArgs = append(b.prependArgs, arg)
}

// Append 后置参数
func (b *BaseWIFIArg) Append(arg BasicWIFIArg) {
	b.appendArgs = append(b.appendArgs, arg)
}

// Newline 默认需要换行
func (b *BaseWIFIArg) Newline() bool {
	return true
}
