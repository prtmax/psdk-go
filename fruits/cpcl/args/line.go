package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// CLine CPCL线条参数
type CLine struct {
	BaseCPCLArg
	LineWidth   int  // 线条宽度
	StartX      int  // 线条左上角x坐标
	StartY      int  // 线条左上角y坐标
	EndX        int  // 线条右下角x坐标
	EndY        int  // 线条右下角y坐标
	IsSolidLine bool // 实线:true  虚线:false(默认实线)
}

// NewCLine 创建新的线条参数
func NewCLine() *CLine {
	return &CLine{
		IsSolidLine: true,
	}
}

// SetLineWidth 设置线条宽度
func (c *CLine) SetLineWidth(width int) *CLine {
	c.LineWidth = width
	return c
}

// SetStartPosition 设置起始位置
func (c *CLine) SetStartPosition(x, y int) *CLine {
	c.StartX = x
	c.StartY = y
	return c
}

// SetEndPosition 设置结束位置
func (c *CLine) SetEndPosition(x, y int) *CLine {
	c.EndX = x
	c.EndY = y
	return c
}

// SetSolidLine 设置是否为实线
func (c *CLine) SetSolidLine(solid bool) *CLine {
	c.IsSolidLine = solid
	return c
}

// Header 获取命令头
func (c *CLine) Header() string {
	if c.IsSolidLine {
		return "L"
	}
	return "LP"
}

// Clause 生成命令子句
func (c *CLine) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d %d %d %d %d",
		c.Header(),
		c.StartX,
		c.StartY,
		c.EndX,
		c.EndY,
		c.LineWidth+1,
	)

	return command.TextClause(cmd)
}
