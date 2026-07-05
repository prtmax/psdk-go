package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TLine TSPL线条参数
type TLine struct {
	BaseTSPLArg
	X1 int // 起始x坐标
	Y1 int // 起始y坐标
	X2 int // 结束x坐标
	Y2 int // 结束y坐标
}

// NewTLine 创建新的线条参数
func NewTLine() *TLine {
	return &TLine{}
}

// SetLine 设置线条坐标
func (t *TLine) SetLine(x1, y1, x2, y2 int) *TLine {
	t.X1 = x1
	t.Y1 = y1
	t.X2 = x2
	t.Y2 = y2
	return t
}

// Header 获取命令头
func (t *TLine) Header() string {
	return "DIAGONAL"
}

// Clause 生成命令子句
func (t *TLine) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d,1", t.Header(), t.X1, t.Y1, t.X2, t.Y2)
	return command.TextClause(cmd)
}

// TBar TSPL矩形条参数（只能画横竖线）
type TBar struct {
	BaseTSPLArg
	X      int // 起始x坐标
	Y      int // 起始y坐标
	Width  int // 宽度
	Height int // 高度
}

// NewTBar 创建新的矩形条参数
func NewTBar() *TBar {
	return &TBar{}
}

// SetBar 设置矩形条参数
func (t *TBar) SetBar(x, y, width, height int) *TBar {
	t.X = x
	t.Y = y
	t.Width = width
	t.Height = height
	return t
}

// Header 获取命令头
func (t *TBar) Header() string {
	return "BAR"
}

// Clause 生成命令子句
func (t *TBar) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d", t.Header(), t.X, t.Y, t.Width, t.Height)
	return command.TextClause(cmd)
}

// TBox TSPL矩形框参数
type TBox struct {
	BaseTSPLArg
	X         int // 起始x坐标
	Y         int // 起始y坐标
	XEnd      int // 结束x坐标
	YEnd      int // 结束y坐标
	Thickness int // 线条粗细
}

// NewTBox 创建新的矩形框参数
func NewTBox() *TBox {
	return &TBox{
		Thickness: 1,
	}
}

// SetBox 设置矩形框参数
func (t *TBox) SetBox(x, y, xEnd, yEnd, thickness int) *TBox {
	t.X = x
	t.Y = y
	t.XEnd = xEnd
	t.YEnd = yEnd
	t.Thickness = thickness
	return t
}

// Header 获取命令头
func (t *TBox) Header() string {
	return "BOX"
}

// Clause 生成命令子句
func (t *TBox) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d,%d", t.Header(), t.X, t.Y, t.XEnd, t.YEnd, t.Thickness)
	return command.TextClause(cmd)
}

// TCircle TSPL圆形参数
type TCircle struct {
	BaseTSPLArg
	X         int // 圆心x坐标
	Y         int // 圆心y坐标
	Radius    int // 半径
	Thickness int // 线条粗细
}

// NewTCircle 创建新的圆形参数
func NewTCircle() *TCircle {
	return &TCircle{
		Thickness: 1,
	}
}

// SetCircle 设置圆形参数
func (t *TCircle) SetCircle(x, y, radius, thickness int) *TCircle {
	t.X = x
	t.Y = y
	t.Radius = radius
	t.Thickness = thickness
	return t
}

// Header 获取命令头
func (t *TCircle) Header() string {
	return "CIRCLE"
}

// Clause 生成命令子句
func (t *TCircle) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d", t.Header(), t.X, t.Y, t.Radius, t.Thickness)
	return command.TextClause(cmd)
}
