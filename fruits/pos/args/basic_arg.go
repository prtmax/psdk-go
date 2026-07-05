package args

import "github.com/prtmax/psdk-go/frame/father/command"

// BasicPOSArg POS基础参数接口
type BasicPOSArg interface {
	// Header 获取命令头
	Header() []byte

	// Clause 生成命令子句
	Clause() *command.Clause

	// Newline 是否需要换行
	Newline() bool
}

// BasePOSArg POS基础参数实现
type BasePOSArg struct {
	prependArgs []BasicPOSArg
	appendArgs  []BasicPOSArg
}

// Prepend 前置参数
func (b *BasePOSArg) Prepend(arg BasicPOSArg) {
	b.prependArgs = append(b.prependArgs, arg)
}

// Append 后置参数
func (b *BasePOSArg) Append(arg BasicPOSArg) {
	b.appendArgs = append(b.appendArgs, arg)
}

// Newline 默认需要换行
func (b *BasePOSArg) Newline() bool {
	return true
}
