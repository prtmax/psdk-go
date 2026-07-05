package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TLabel TSPL标签参数（等同于GAP）
type TLabel struct {
	BaseTSPLArg
	Height int // 间隙高度(mm)
	Offset int // 偏移量(mm)
}

// NewTLabel 创建新的标签参数
func NewTLabel() *TLabel {
	return &TLabel{
		Height: 3,
		Offset: 0,
	}
}

// SetHeight 设置间隙高度
func (t *TLabel) SetHeight(height int) *TLabel {
	t.Height = height
	return t
}

// SetOffset 设置偏移量
func (t *TLabel) SetOffset(offset int) *TLabel {
	t.Offset = offset
	return t
}

// Header 获取命令头
func (t *TLabel) Header() string {
	return "GAP"
}

// Clause 生成命令子句
func (t *TLabel) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d mm,%d mm", t.Header(), t.Height, t.Offset)
	return command.TextClause(cmd)
}

// TRibbon TSPL色带参数
type TRibbon struct {
	BaseTSPLArg
	Enable bool // 是否启用色带
}

// NewTRibbon 创建新的色带参数
func NewTRibbon() *TRibbon {
	return &TRibbon{
		Enable: false,
	}
}

// SetEnable 设置是否启用色带
func (t *TRibbon) SetEnable(enable bool) *TRibbon {
	t.Enable = enable
	return t
}

// Header 获取命令头
func (t *TRibbon) Header() string {
	return "SET RIBBON"
}

// Clause 生成命令子句
func (t *TRibbon) Clause() *command.Clause {
	status := "OFF"
	if t.Enable {
		status = "ON"
	}
	cmd := fmt.Sprintf("%s %s", t.Header(), status)
	return command.TextClause(cmd)
}

// TOffset TSPL偏移参数
type TOffset struct {
	BaseTSPLArg
	Offset float64 // 偏移量(英寸)
}

// NewTOffset 创建新的偏移参数
func NewTOffset() *TOffset {
	return &TOffset{
		Offset: 0.0,
	}
}

// SetOffset 设置偏移量
func (t *TOffset) SetOffset(offset float64) *TOffset {
	t.Offset = offset
	return t
}

// Header 获取命令头
func (t *TOffset) Header() string {
	return "OFFSET"
}

// Clause 生成命令子句
func (t *TOffset) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %.2f", t.Header(), t.Offset)
	return command.TextClause(cmd)
}

// TShift TSPL移位参数
type TShift struct {
	BaseTSPLArg
	Shift int // 移位值
}

// NewTShift 创建新的移位参数
func NewTShift() *TShift {
	return &TShift{
		Shift: 0,
	}
}

// SetShift 设置移位值
func (t *TShift) SetShift(shift int) *TShift {
	t.Shift = shift
	return t
}

// Header 获取命令头
func (t *TShift) Header() string {
	return "SHIFT"
}

// Clause 生成命令子句
func (t *TShift) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", t.Header(), t.Shift)
	return command.TextClause(cmd)
}

// TReference TSPL参考点参数
type TReference struct {
	BaseTSPLArg
	X int // 参考点X坐标
	Y int // 参考点Y坐标
}

// NewTReference 创建新的参考点参数
func NewTReference() *TReference {
	return &TReference{
		X: 0,
		Y: 0,
	}
}

// SetReference 设置参考点
func (t *TReference) SetReference(x, y int) *TReference {
	t.X = x
	t.Y = y
	return t
}

// Header 获取命令头
func (t *TReference) Header() string {
	return "REFERENCE"
}

// Clause 生成命令子句
func (t *TReference) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d", t.Header(), t.X, t.Y)
	return command.TextClause(cmd)
}
