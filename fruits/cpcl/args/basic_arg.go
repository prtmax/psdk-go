package args

import "github.com/prtmax/psdk-go/frame/father/command"

// BasicCPCLArg CPCL基础参数接口
type BasicCPCLArg interface {
	// Header 获取命令头
	Header() string

	// Clause 生成命令子句
	Clause() *command.Clause

	// Newline 是否需要换行
	Newline() bool
}

// BaseCPCLArg CPCL基础参数实现
type BaseCPCLArg struct {
	prependArgs []BasicCPCLArg
	appendArgs  []BasicCPCLArg
}

// Prepend 前置参数
func (b *BaseCPCLArg) Prepend(arg BasicCPCLArg) {
	b.prependArgs = append(b.prependArgs, arg)
}

// Append 后置参数
func (b *BaseCPCLArg) Append(arg BasicCPCLArg) {
	b.appendArgs = append(b.appendArgs, arg)
}

// Newline 默认需要换行
func (b *BaseCPCLArg) Newline() bool {
	return true
}
