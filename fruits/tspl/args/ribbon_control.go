package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TPeel TSPL撕纸参数
type TPeel struct {
	BaseTSPLArg
	Enable bool // 是否启用撕纸
}

// NewTPeel 创建新的撕纸参数
func NewTPeel() *TPeel {
	return &TPeel{
		Enable: false,
	}
}

// SetEnable 设置是否启用撕纸
func (t *TPeel) SetEnable(enable bool) *TPeel {
	t.Enable = enable
	return t
}

// Header 获取命令头
func (t *TPeel) Header() string {
	return "SET PEEL"
}

// Clause 生成命令子句
func (t *TPeel) Clause() *command.Clause {
	status := "OFF"
	if t.Enable {
		status = "ON"
	}
	cmd := fmt.Sprintf("%s %s", t.Header(), status)
	return command.TextClause(cmd)
}

// TTear TSPL撕裂参数
type TTear struct {
	BaseTSPLArg
	Enable bool // 是否启用撕裂
}

// NewTTear 创建新的撕裂参数
func NewTTear() *TTear {
	return &TTear{
		Enable: false,
	}
}

// SetEnable 设置是否启用撕裂
func (t *TTear) SetEnable(enable bool) *TTear {
	t.Enable = enable
	return t
}

// Header 获取命令头
func (t *TTear) Header() string {
	return "SET TEAR"
}

// Clause 生成命令子句
func (t *TTear) Clause() *command.Clause {
	status := "OFF"
	if t.Enable {
		status = "ON"
	}
	cmd := fmt.Sprintf("%s %s", t.Header(), status)
	return command.TextClause(cmd)
}

// TSetRibbonEnd TSPL设置色带结束参数
type TSetRibbonEnd struct {
	BaseTSPLArg
	Action string // 动作 "BACKFEED", "STOP"
}

// NewTSetRibbonEnd 创建新的设置色带结束参数
func NewTSetRibbonEnd() *TSetRibbonEnd {
	return &TSetRibbonEnd{
		Action: "STOP",
	}
}

// SetAction 设置动作
func (t *TSetRibbonEnd) SetAction(action string) *TSetRibbonEnd {
	t.Action = action
	return t
}

// Header 获取命令头
func (t *TSetRibbonEnd) Header() string {
	return "SET RIBBONEND"
}

// Clause 生成命令子句
func (t *TSetRibbonEnd) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %s", t.Header(), t.Action)
	return command.TextClause(cmd)
}

// TGetRibbonEnd TSPL获取色带结束参数
type TGetRibbonEnd struct {
	BaseTSPLArg
}

// NewTGetRibbonEnd 创建新的获取色带结束参数
func NewTGetRibbonEnd() *TGetRibbonEnd {
	return &TGetRibbonEnd{}
}

// Header 获取命令头
func (t *TGetRibbonEnd) Header() string {
	return "~!RIBBONEND"
}

// Clause 生成命令子句
func (t *TGetRibbonEnd) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TSetOffTime TSPL设置关机时间参数
type TSetOffTime struct {
	BaseTSPLArg
	Minutes int // 关机延迟分钟数
}

// NewTSetOffTime 创建新的设置关机时间参数
func NewTSetOffTime() *TSetOffTime {
	return &TSetOffTime{
		Minutes: 0,
	}
}

// SetMinutes 设置关机延迟分钟数
func (t *TSetOffTime) SetMinutes(minutes int) *TSetOffTime {
	t.Minutes = minutes
	return t
}

// Header 获取命令头
func (t *TSetOffTime) Header() string {
	return "SET OFFTIME"
}

// Clause 生成命令子句
func (t *TSetOffTime) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", t.Header(), t.Minutes)
	return command.TextClause(cmd)
}

// TGetOffTime TSPL获取关机时间参数
type TGetOffTime struct {
	BaseTSPLArg
}

// NewTGetOffTime 创建新的获取关机时间参数
func NewTGetOffTime() *TGetOffTime {
	return &TGetOffTime{}
}

// Header 获取命令头
func (t *TGetOffTime) Header() string {
	return "~!OFFTIME"
}

// Clause 生成命令子句
func (t *TGetOffTime) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TRed TSPL红色设置参数
type TRed struct {
	BaseTSPLArg
	Enable bool // 是否启用红色
}

// NewTRed 创建新的红色设置参数
func NewTRed() *TRed {
	return &TRed{
		Enable: false,
	}
}

// SetEnable 设置是否启用红色
func (t *TRed) SetEnable(enable bool) *TRed {
	t.Enable = enable
	return t
}

// Header 获取命令头
func (t *TRed) Header() string {
	return "SET RED"
}

// Clause 生成命令子句
func (t *TRed) Clause() *command.Clause {
	status := "OFF"
	if t.Enable {
		status = "ON"
	}
	cmd := fmt.Sprintf("%s %s", t.Header(), status)
	return command.TextClause(cmd)
}
