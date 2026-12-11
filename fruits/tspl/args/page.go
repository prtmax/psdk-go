package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TSize TSPL页面尺寸参数
type TSize struct {
	BaseTSPLArg
	Width       float64 // 页面宽度(英寸)
	Height      float64 // 页面高度(英寸)
	millimeters bool
}

// NewTSize 创建新的页面尺寸参数
func NewTSize() *TSize {
	return &TSize{
		Width:  4.0,
		Height: 6.0,
	}
}

// SetSize 设置页面尺寸
func (t *TSize) SetSize(width, height float64) *TSize {
	t.Width = width
	t.Height = height
	t.millimeters = false
	return t
}

// SetSizeMM sets paper dimensions in millimeters rather than inches.
func (t *TSize) SetSizeMM(width, height float64) *TSize {
	t.Width = width
	t.Height = height
	t.millimeters = true
	return t
}

// Header 获取命令头
func (t *TSize) Header() string {
	return "SIZE"
}

// Clause 生成命令子句
func (t *TSize) Clause() *command.Clause {
	if t.millimeters {
		return command.TextClause(fmt.Sprintf("%s %.3f mm,%.3f mm", t.Header(), t.Width, t.Height))
	}
	cmd := fmt.Sprintf("%s %.1f,%.1f", t.Header(), t.Width, t.Height)
	return command.TextClause(cmd)
}

// TGap TSPL间隙参数
type TGap struct {
	BaseTSPLArg
	Gap    float64 // 间隙距离(英寸)
	Offset float64 // 偏移距离(英寸)
}

// NewTGap 创建新的间隙参数
func NewTGap() *TGap {
	return &TGap{
		Gap:    0.2,
		Offset: 0.0,
	}
}

// SetGap 设置间隙
func (t *TGap) SetGap(gap, offset float64) *TGap {
	t.Gap = gap
	t.Offset = offset
	return t
}

// Header 获取命令头
func (t *TGap) Header() string {
	return "GAP"
}

// Clause 生成命令子句
func (t *TGap) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %.1f,%.1f", t.Header(), t.Gap, t.Offset)
	return command.TextClause(cmd)
}

// TDirection TSPL打印方向参数
type TDirection struct {
	BaseTSPLArg
	Direction int // 打印方向 0:正向 1:反向
}

// NewTDirection 创建新的方向参数
func NewTDirection() *TDirection {
	return &TDirection{
		Direction: 0,
	}
}

// SetDirection 设置方向
func (t *TDirection) SetDirection(direction int) *TDirection {
	t.Direction = direction
	return t
}

// Header 获取命令头
func (t *TDirection) Header() string {
	return "DIRECTION"
}

// Clause 生成命令子句
func (t *TDirection) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", t.Header(), t.Direction)
	return command.TextClause(cmd)
}

// TClear TSPL清空缓冲区参数
type TClear struct {
	BaseTSPLArg
}

// NewTClear 创建新的清空参数
func NewTClear() *TClear {
	return &TClear{}
}

// Header 获取命令头
func (t *TClear) Header() string {
	return "CLS"
}

// Clause 生成命令子句
func (t *TClear) Clause() *command.Clause {
	return command.TextClause(t.Header())
}
