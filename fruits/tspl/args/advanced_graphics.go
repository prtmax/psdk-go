package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TEllipse TSPL椭圆参数
type TEllipse struct {
	BaseTSPLArg
	X      int // 椭圆中心X坐标
	Y      int // 椭圆中心Y坐标
	Width  int // 椭圆宽度
	Height int // 椭圆高度
}

// NewTEllipse 创建新的椭圆参数
func NewTEllipse() *TEllipse {
	return &TEllipse{}
}

// SetEllipse 设置椭圆参数
func (t *TEllipse) SetEllipse(x, y, width, height int) *TEllipse {
	t.X = x
	t.Y = y
	t.Width = width
	t.Height = height
	return t
}

// Header 获取命令头
func (t *TEllipse) Header() string {
	return "ELLIPSE"
}

// Clause 生成命令子句
func (t *TEllipse) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d", t.Header(), t.X, t.Y, t.Width, t.Height)
	return command.TextClause(cmd)
}

// TBline TSPL黑线参数
type TBline struct {
	BaseTSPLArg
	Height int // 黑线高度
	Offset int // 黑线偏移
}

// NewTBline 创建新的黑线参数
func NewTBline() *TBline {
	return &TBline{
		Height: 2,
		Offset: 0,
	}
}

// SetBline 设置黑线参数
func (t *TBline) SetBline(height, offset int) *TBline {
	t.Height = height
	t.Offset = offset
	return t
}

// Header 获取命令头
func (t *TBline) Header() string {
	return "BLINE"
}

// Clause 生成命令子句
func (t *TBline) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d mm,%d mm", t.Header(), t.Height, t.Offset)
	return command.TextClause(cmd)
}

// TTextBox TSPL文本框参数
type TTextBox struct {
	BaseTSPLArg
	X       int    // 文本框起始X坐标
	Y       int    // 文本框起始Y坐标
	Width   int    // 文本框宽度
	Height  int    // 文本框高度
	Content string // 文本框内容
	Size    int    // 字体大小
}

// NewTTextBox 创建新的文本框参数
func NewTTextBox() *TTextBox {
	return &TTextBox{
		Size: 1,
	}
}

// SetTextBox 设置文本框参数
func (t *TTextBox) SetTextBox(x, y, width, height int) *TTextBox {
	t.X = x
	t.Y = y
	t.Width = width
	t.Height = height
	return t
}

// SetContent 设置文本框内容
func (t *TTextBox) SetContent(content string) *TTextBox {
	t.Content = content
	return t
}

// SetSize 设置字体大小
func (t *TTextBox) SetSize(size int) *TTextBox {
	t.Size = size
	return t
}

// Header 获取命令头
func (t *TTextBox) Header() string {
	return "BLOCK"
}

// Clause 生成命令子句
func (t *TTextBox) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d,\"%d\",0,\"%s\"",
		t.Header(), t.X, t.Y, t.Width, t.Height, t.Size, t.Content)
	return command.TextClause(cmd)
}

// TDmatrix TSPL点阵参数
type TDmatrix struct {
	BaseTSPLArg
	X       int    // 点阵起始X坐标
	Y       int    // 点阵起始Y坐标
	Width   int    // 点阵宽度
	Height  int    // 点阵高度
	Content string // 点阵内容
}

// NewTDmatrix 创建新的点阵参数
func NewTDmatrix() *TDmatrix {
	return &TDmatrix{}
}

// SetDmatrix 设置点阵参数
func (t *TDmatrix) SetDmatrix(x, y, width, height int) *TDmatrix {
	t.X = x
	t.Y = y
	t.Width = width
	t.Height = height
	return t
}

// SetContent 设置点阵内容
func (t *TDmatrix) SetContent(content string) *TDmatrix {
	t.Content = content
	return t
}

// Header 获取命令头
func (t *TDmatrix) Header() string {
	return "DMATRIX"
}

// Clause 生成命令子句
func (t *TDmatrix) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,%d,%d,x%d,s%d,c%d,r%d,\"%s\"",
		t.Header(), t.X, t.Y, t.Width, t.Height, 1, 7, 1, 0, t.Content)
	return command.TextClause(cmd)
}

// TMddle TSPL中间参数
type TMddle struct {
	BaseTSPLArg
	Value int // 中间值
}

// NewTMddle 创建新的中间参数
func NewTMddle() *TMddle {
	return &TMddle{
		Value: 0,
	}
}

// SetValue 设置中间值
func (t *TMddle) SetValue(value int) *TMddle {
	t.Value = value
	return t
}

// Header 获取命令头
func (t *TMddle) Header() string {
	return "SET MIDDLE"
}

// Clause 生成命令子句
func (t *TMddle) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d", t.Header(), t.Value)
	return command.TextClause(cmd)
}
