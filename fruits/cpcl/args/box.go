package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// CBox CPCL矩形框参数
type CBox struct {
	BaseCPCLArg
	LineWidth    int // 矩形框框线条宽度
	TopLeftX     int // 矩形框左上角x坐标
	TopLeftY     int // 矩形框左上角y坐标
	BottomRightX int // 矩形框右下角x坐标
	BottomRightY int // 矩形框右下角y坐标
}

// NewCBox 创建新的矩形框参数
func NewCBox() *CBox {
	return &CBox{}
}

// SetLineWidth 设置线条宽度
func (c *CBox) SetLineWidth(width int) *CBox {
	c.LineWidth = width
	return c
}

// SetTopLeft 设置左上角坐标
func (c *CBox) SetTopLeft(x, y int) *CBox {
	c.TopLeftX = x
	c.TopLeftY = y
	return c
}

// SetBottomRight 设置右下角坐标
func (c *CBox) SetBottomRight(x, y int) *CBox {
	c.BottomRightX = x
	c.BottomRightY = y
	return c
}

// SetRect 设置矩形区域
func (c *CBox) SetRect(x1, y1, x2, y2 int) *CBox {
	c.TopLeftX = x1
	c.TopLeftY = y1
	c.BottomRightX = x2
	c.BottomRightY = y2
	return c
}

// Header 获取命令头
func (c *CBox) Header() string {
	return "BOX"
}

// Clause 生成命令子句
func (c *CBox) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d %d %d %d %d",
		c.Header(),
		c.TopLeftX,
		c.TopLeftY,
		c.BottomRightX,
		c.BottomRightY,
		c.LineWidth,
	)

	return command.TextClause(cmd)
}
