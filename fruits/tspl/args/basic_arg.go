package args

import "github.com/prtmax/psdk-go/frame/father/command"

// BasicTSPLArg TSPL基础参数接口
type BasicTSPLArg interface {
	// Header 获取命令头
	Header() string

	// Clause 生成命令子句
	Clause() *command.Clause

	// Newline 是否需要换行
	Newline() bool
}

// BaseTSPLArg TSPL基础参数实现
type BaseTSPLArg struct {
	prependArgs []BasicTSPLArg
	appendArgs  []BasicTSPLArg
}

// Prepend 前置参数
func (b *BaseTSPLArg) Prepend(arg BasicTSPLArg) {
	b.prependArgs = append(b.prependArgs, arg)
}

// Append 后置参数
func (b *BaseTSPLArg) Append(arg BasicTSPLArg) {
	b.appendArgs = append(b.appendArgs, arg)
}

// Newline 默认需要换行
func (b *BaseTSPLArg) Newline() bool {
	return true
}
