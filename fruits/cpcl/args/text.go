package args

import (
	"fmt"
	"strings"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
	"github.com/prtmax/psdk-go/internal/printertext"
)

// CText CPCL文本参数
type CText struct {
	BaseCPCLArg
	Font      types.Font     // 文字字体(默认TSS16)
	Rotation  types.Rotation // 文字旋转角度(默认不旋转)
	TextX     int            // 文字起始x坐标
	TextY     int            // 文字起始y坐标
	Content   string         // 打印的文本内容
	Bold      *bool          // 是否加粗(默认不加粗)
	Underline *bool          // 是否加下划线(默认不加下划线)
	Mag       *bool          // 是否字体倍数放大(默认不放大)
	Charset   string         // 文本内容编码(默认GBK)
}

// NewCText 创建新的文本参数
func NewCText() *CText {
	return &CText{
		Font:     types.TSS16,
		Rotation: types.Rotation0,
		Charset:  "GBK",
	}
}

// SetFont 设置字体
func (c *CText) SetFont(font types.Font) *CText {
	c.Font = font
	return c
}

// SetRotation 设置旋转角度
func (c *CText) SetRotation(rotation types.Rotation) *CText {
	c.Rotation = rotation
	return c
}

// SetPosition 设置位置
func (c *CText) SetPosition(x, y int) *CText {
	c.TextX = x
	c.TextY = y
	return c
}

// SetContent 设置内容
func (c *CText) SetContent(content string) *CText {
	c.Content = content
	return c
}

// SetBold 设置加粗
func (c *CText) SetBold(bold bool) *CText {
	c.Bold = &bold
	return c
}

// SetUnderline 设置下划线
func (c *CText) SetUnderline(underline bool) *CText {
	c.Underline = &underline
	return c
}

// SetMag 设置放大
func (c *CText) SetMag(mag bool) *CText {
	c.Mag = &mag
	return c
}

// SetCharset 设置字符编码
func (c *CText) SetCharset(charset string) *CText {
	c.Charset = charset
	return c
}

// Header 获取命令头
func (c *CText) Header() string {
	return "T" + string(c.Rotation)
}

// Clause 生成命令子句
func (c *CText) Clause() *command.Clause {
	var text strings.Builder
	write := func(arg BasicCPCLArg) {
		text.WriteString(arg.Clause().String())
		if arg.Newline() {
			text.WriteString("\r\n")
		}
	}
	for _, arg := range c.prependArgs {
		write(arg)
	}
	if c.Bold != nil {
		write(NewCBold().SetBold(*c.Bold))
	}
	if c.Underline != nil {
		write(NewCUnderline().SetUnderline(*c.Underline))
	}
	if c.Mag != nil {
		font := c.Font
		if !*c.Mag {
			font.Ex, font.Ey = 1, 1
		}
		write(NewCMag().SetFont(font))
	}

	fmt.Fprintf(&text, "%s %d %d %d %d %s",
		c.Header(),
		c.Font.Family,
		c.Font.Size,
		c.TextX,
		c.TextY,
		printertext.Encode(c.Content, c.Charset),
	)
	for _, arg := range c.appendArgs {
		text.WriteString("\r\n")
		text.WriteString(arg.Clause().String())
	}
	return command.TextClause(text.String())
}
