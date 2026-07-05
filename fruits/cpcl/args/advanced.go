package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// LocationMode 位置模式枚举
type LocationMode int

const (
	// NoLocation 打印结束后不定位，直接停止
	NoLocation LocationMode = 0
	// Skip 打印结束后定位到标签分割线，如果无缝隙，最大进纸skip个dot后停止(1mm==8dot)
	Skip LocationMode = 1
)

// CPageMode CPCL页面模式参数
type CPageMode struct {
	BaseCPCLArg
	Location LocationMode // 位置模式
}

// NewCPageMode 创建新的页面模式参数
func NewCPageMode() *CPageMode {
	return &CPageMode{
		Location: NoLocation,
	}
}

// SetLocation 设置位置模式
func (c *CPageMode) SetLocation(location LocationMode) *CPageMode {
	c.Location = location
	return c
}

// Header 获取命令头
func (c *CPageMode) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CPageMode) Clause() *command.Clause {
	// 页面模式的特殊处理逻辑
	// 如果location > 0，需要预先添加GAP和FORM命令
	if c.Location > 0 {
		// 这里简化处理，实际应该通过命令链处理
		return command.TextClause("")
	}
	return command.TextClause("")
}

// CWaterMark CPCL水印参数
type CWaterMark struct {
	BaseCPCLArg
	Type  int // 水印类型 (0就正常 打印没水印)
	Value int // 水印浓度值(0-255)
}

// NewCWaterMark 创建新的水印参数
func NewCWaterMark() *CWaterMark {
	return &CWaterMark{
		Type:  9,
		Value: 0,
	}
}

// SetType 设置水印类型
func (c *CWaterMark) SetType(t int) *CWaterMark {
	c.Type = t
	return c
}

// SetValue 设置水印浓度值
func (c *CWaterMark) SetValue(value int) *CWaterMark {
	c.Value = value
	return c
}

// Header 获取命令头
func (c *CWaterMark) Header() string {
	return "WAT"
}

// Clause 生成命令子句
func (c *CWaterMark) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d %d", c.Header(), c.Type, c.Value)
	return command.TextClause(cmd)
}
