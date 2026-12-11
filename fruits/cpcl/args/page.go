package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// CPage CPCL页面参数
type CPage struct {
	BaseCPCLArg
	Height int // 打印区域高度(单位dot)
	Width  int // 打印区域宽度(单位dot)
	Copies int // 打印份数(默认一份)
}

// NewCPage 创建新的页面参数
func NewCPage() *CPage {
	return &CPage{
		Copies: 1,
	}
}

// SetHeight 设置页面高度
func (c *CPage) SetHeight(height int) *CPage {
	c.Height = height
	return c
}

// SetWidth 设置页面宽度
func (c *CPage) SetWidth(width int) *CPage {
	c.Width = width
	return c
}

// SetCopies 设置打印份数
func (c *CPage) SetCopies(copies int) *CPage {
	c.Copies = copies
	return c
}

// SetSize 设置页面尺寸
func (c *CPage) SetSize(width, height int) *CPage {
	c.Width = width
	c.Height = height
	return c
}

// Header 获取命令头
func (c *CPage) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CPage) Clause() *command.Clause {
	// 组合页面高度和宽度命令
	pageHeightCmd := fmt.Sprintf("! 0 200 200 %d %d", c.Height, c.Copies)
	pageWidthCmd := fmt.Sprintf("PAGE-WIDTH %d", c.Width)

	cmd := pageHeightCmd + "\r\n" + pageWidthCmd
	return command.TextClause(cmd)
}

// CPageHeight CPCL页面高度参数
type CPageHeight struct {
	BaseCPCLArg
	PageHeight int // 打印区域高度
	Num        int // 打印份数(默认一份)
}

// NewCPageHeight 创建新的页面高度参数
func NewCPageHeight() *CPageHeight {
	return &CPageHeight{
		Num: 1,
	}
}

// SetPageHeight 设置页面高度
func (c *CPageHeight) SetPageHeight(height int) *CPageHeight {
	c.PageHeight = height
	return c
}

// SetNum 设置打印份数
func (c *CPageHeight) SetNum(num int) *CPageHeight {
	c.Num = num
	return c
}

// Header 获取命令头
func (c *CPageHeight) Header() string {
	return "! 0 200 200"
}

// Clause 生成命令子句
func (c *CPageHeight) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d %d", c.Header(), c.PageHeight, c.Num)
	return command.TextClause(cmd)
}

// CPageWidth CPCL页面宽度参数
type CPageWidth struct {
	BaseCPCLArg
	PageWidth int // 打印区域宽度(单位dot)
}

// NewCPageWidth 创建新的页面宽度参数
func NewCPageWidth() *CPageWidth {
	return &CPageWidth{}
}

// SetPageWidth 设置页面宽度
func (c *CPageWidth) SetPageWidth(width int) *CPageWidth {
	c.PageWidth = width
	return c
}

// Header 获取命令头
func (c *CPageWidth) Header() string {
	return "PAGE-WIDTH"
}

// Clause 生成命令子句
func (c *CPageWidth) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", c.Header(), c.PageWidth)
	return command.TextClause(cmd)
}
