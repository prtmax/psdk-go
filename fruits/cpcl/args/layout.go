package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

// CFeed CPCL进纸参数
type CFeed struct {
	BaseCPCLArg
}

// NewCFeed 创建新的进纸参数
func NewCFeed() *CFeed {
	return &CFeed{}
}

// Header 获取命令头
func (c *CFeed) Header() string {
	return "! 0 200 200 0 1"
}

// Clause 生成命令子句
func (c *CFeed) Clause() *command.Clause {
	// CFeed 组合多个命令
	pageWidth := NewCPageWidth().SetPageWidth(576)
	gap := NewCGap()
	form := NewCForm()
	print := NewCPrint().SetMode(types.PrintModeNormal)

	cmd := c.Header() + "\n" +
		pageWidth.Clause().String() + "\n" +
		gap.Clause().String() + "\n" +
		form.Clause().String() + "\n" +
		print.Clause().String()

	return command.TextClause(cmd)
}

// CForm CPCL表单参数
type CForm struct {
	BaseCPCLArg
}

// NewCForm 创建新的表单参数
func NewCForm() *CForm {
	return &CForm{}
}

// Header 获取命令头
func (c *CForm) Header() string {
	return "FORM"
}

// Clause 生成命令子句
func (c *CForm) Clause() *command.Clause {
	return command.TextClause(c.Header())
}

// CGap CPCL间隙感应参数
type CGap struct {
	BaseCPCLArg
}

// NewCGap 创建新的间隙感应参数
func NewCGap() *CGap {
	return &CGap{}
}

// Header 获取命令头
func (c *CGap) Header() string {
	return "GAP-SENSE"
}

// Clause 生成命令子句
func (c *CGap) Clause() *command.Clause {
	return command.TextClause(c.Header())
}
