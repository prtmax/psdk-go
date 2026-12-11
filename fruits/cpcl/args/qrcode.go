package args

import (
	"fmt"
	"strings"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
	"github.com/prtmax/psdk-go/internal/printertext"
)

var qrLineBreaks = strings.NewReplacer("\r", " ", "\n", " ")

// CQRCode CPCL二维码参数
type CQRCode struct {
	BaseCPCLArg
	X            int                // 二维码起始x坐标
	Y            int                // 二维码起始y坐标
	Content      string             // 二维码内容
	CodeRotation types.CodeRotation // 二维码旋转角度(默认不旋转)
	Width        int                // 二维码小黑点宽度(2-20)
	Level        types.CorrectLevel // 二维码纠错等级(默认L)
	Charset      string             // UTF-8 by default.
}

// NewCQRCode 创建新的二维码参数
func NewCQRCode() *CQRCode {
	return &CQRCode{
		CodeRotation: types.CodeRotation0,
		Level:        types.CorrectLevelL,
		Charset:      "UTF-8",
	}
}

// SetPosition 设置位置
func (c *CQRCode) SetPosition(x, y int) *CQRCode {
	c.X = x
	c.Y = y
	return c
}

// SetContent 设置内容
func (c *CQRCode) SetContent(content string) *CQRCode {
	c.Content = content
	return c
}

// SetCodeRotation 设置旋转角度
func (c *CQRCode) SetCodeRotation(rotation types.CodeRotation) *CQRCode {
	c.CodeRotation = rotation
	return c
}

// SetWidth 设置小黑点宽度
func (c *CQRCode) SetWidth(width int) *CQRCode {
	c.Width = width
	return c
}

// SetCorrectLevel 设置纠错等级
func (c *CQRCode) SetCorrectLevel(level types.CorrectLevel) *CQRCode {
	c.Level = level
	return c
}

// SetCharset 设置字符编码
func (c *CQRCode) SetCharset(charset string) *CQRCode {
	c.Charset = charset
	return c
}

// Header 获取命令头
func (c *CQRCode) Header() string {
	return "SETQRVER"
}

// Clause 生成命令子句
func (c *CQRCode) Clause() *command.Clause {
	content := qrLineBreaks.Replace(c.Content)
	if c.Charset != "" {
		content = printertext.Encode(content, c.Charset)
	}
	cmd := fmt.Sprintf("%s %d\n%s QR %d %d M 2 U %d\n%sA,%s\nENDQR",
		c.Header(),
		c.Level.LevelNum(),
		c.CodeRotation,
		c.X,
		c.Y,
		c.Width,
		c.Level.String(),
		content,
	)

	return command.TextClause(cmd)
}
