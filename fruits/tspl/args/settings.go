package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TSpeed TSPL打印速度参数
type TSpeed struct {
	BaseTSPLArg
	Speed int // 打印速度
}

// NewTSpeed 创建新的打印速度参数
func NewTSpeed() *TSpeed {
	return &TSpeed{
		Speed: 4,
	}
}

// SetSpeed 设置打印速度
func (t *TSpeed) SetSpeed(speed int) *TSpeed {
	t.Speed = speed
	return t
}

// Header 获取命令头
func (t *TSpeed) Header() string {
	return "SPEED"
}

// Clause 生成命令子句
func (t *TSpeed) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", t.Header(), t.Speed)
	return command.TextClause(cmd)
}

// TDensity TSPL浓度参数
type TDensity struct {
	BaseTSPLArg
	Density int // 浓度
}

// NewTDensity 创建新的浓度参数
func NewTDensity() *TDensity {
	return &TDensity{
		Density: 8,
	}
}

// SetDensity 设置浓度
func (t *TDensity) SetDensity(density int) *TDensity {
	t.Density = density
	return t
}

// Header 获取命令头
func (t *TDensity) Header() string {
	return "DENSITY"
}

// Clause 生成命令子句
func (t *TDensity) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", t.Header(), t.Density)
	return command.TextClause(cmd)
}

// TReverse TSPL反向打印参数
type TReverse struct {
	BaseTSPLArg
	Enable bool // 是否启用反向打印
}

// NewTReverse 创建新的反向打印参数
func NewTReverse() *TReverse {
	return &TReverse{
		Enable: false,
	}
}

// SetEnable 设置是否启用反向打印
func (t *TReverse) SetEnable(enable bool) *TReverse {
	t.Enable = enable
	return t
}

// Header 获取命令头
func (t *TReverse) Header() string {
	return "SET PRINTKEY"
}

// Clause 生成命令子句
func (t *TReverse) Clause() *command.Clause {
	status := "OFF"
	if t.Enable {
		status = "ON"
	}
	cmd := fmt.Sprintf("%s %s", t.Header(), status)
	return command.TextClause(cmd)
}

// TContinuous TSPL连续模式参数
type TContinuous struct {
	BaseTSPLArg
}

// NewTContinuous 创建新的连续模式参数
func NewTContinuous() *TContinuous {
	return &TContinuous{}
}

// Header 获取命令头
func (t *TContinuous) Header() string {
	return "SET RIBBON"
}

// Clause 生成命令子句
func (t *TContinuous) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %s", t.Header(), "CONTINUOUS")
	return command.TextClause(cmd)
}

// TAutoDot TSPL自动点参数
type TAutoDot struct {
	BaseTSPLArg
	Enable bool // 是否启用自动点
}

// NewTAutoDot 创建新的自动点参数
func NewTAutoDot() *TAutoDot {
	return &TAutoDot{
		Enable: true,
	}
}

// SetEnable 设置是否启用自动点
func (t *TAutoDot) SetEnable(enable bool) *TAutoDot {
	t.Enable = enable
	return t
}

// Header 获取命令头
func (t *TAutoDot) Header() string {
	return "SET AUTO.DOT"
}

// Clause 生成命令子句
func (t *TAutoDot) Clause() *command.Clause {
	status := "OFF"
	if t.Enable {
		status = "ON"
	}
	cmd := fmt.Sprintf("%s %s", t.Header(), status)
	return command.TextClause(cmd)
}

// TBlack TSPL黑标参数
type TBlack struct {
	BaseTSPLArg
	Height int // 黑标高度
	Offset int // 黑标偏移
}

// NewTBlack 创建新的黑标参数
func NewTBlack() *TBlack {
	return &TBlack{
		Height: 2,
		Offset: 0,
	}
}

// SetHeight 设置黑标高度
func (t *TBlack) SetHeight(height int) *TBlack {
	t.Height = height
	return t
}

// SetOffset 设置黑标偏移
func (t *TBlack) SetOffset(offset int) *TBlack {
	t.Offset = offset
	return t
}

// Header 获取命令头
func (t *TBlack) Header() string {
	return "BLINE"
}

// Clause 生成命令子句
func (t *TBlack) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d mm,%d mm", t.Header(), t.Height, t.Offset)
	return command.TextClause(cmd)
}
