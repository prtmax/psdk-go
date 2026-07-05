package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

// CBold CPCL加粗参数
type CBold struct {
	BaseCPCLArg
	Bold bool // 是否加粗
}

// NewCBold 创建新的加粗参数
func NewCBold() *CBold {
	return &CBold{}
}

// SetBold 设置加粗
func (c *CBold) SetBold(bold bool) *CBold {
	c.Bold = bold
	return c
}

// Header 获取命令头
func (c *CBold) Header() string {
	if c.Bold {
		return "SETBOLD"
	}
	return "SETBOLD"
}

// Clause 生成命令子句
func (c *CBold) Clause() *command.Clause {
	var value int
	if c.Bold {
		value = 1
	} else {
		value = 0
	}
	cmd := fmt.Sprintf("%s %d", c.Header(), value)
	return command.TextClause(cmd)
}

// CUnderline CPCL下划线参数
type CUnderline struct {
	BaseCPCLArg
	Underline bool // 是否下划线
}

// NewCUnderline 创建新的下划线参数
func NewCUnderline() *CUnderline {
	return &CUnderline{}
}

// SetUnderline 设置下划线
func (c *CUnderline) SetUnderline(underline bool) *CUnderline {
	c.Underline = underline
	return c
}

// Header 获取命令头
func (c *CUnderline) Header() string {
	return "UNDERLINE"
}

// Clause 生成命令子句
func (c *CUnderline) Clause() *command.Clause {
	var value int
	if c.Underline {
		value = 1
	} else {
		value = 0
	}
	cmd := fmt.Sprintf("%s %d", c.Header(), value)
	return command.TextClause(cmd)
}

// CMag CPCL放大参数
type CMag struct {
	BaseCPCLArg
	Font types.Font // 字体
}

// NewCMag 创建新的放大参数
func NewCMag() *CMag {
	return &CMag{}
}

// SetFont 设置字体
func (c *CMag) SetFont(font types.Font) *CMag {
	c.Font = font
	return c
}

// Header 获取命令头
func (c *CMag) Header() string {
	return "SETMAG"
}

// Clause 生成命令子句
func (c *CMag) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d %d", c.Header(), c.Font.Ex, c.Font.Ey)
	return command.TextClause(cmd)
}
