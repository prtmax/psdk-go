package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
	"github.com/prtmax/psdk-go/internal/printertext"
)

// CBar CPCL条码参数
type CBar struct {
	BaseCPCLArg
	X            int                // 条码起始x坐标
	Y            int                // 条码起始y坐标
	Content      string             // 条码内容
	LineWidth    int                // 条码线宽度
	Height       int                // 条码高度
	CodeType     types.CodeType     // 条码类型(默认CODE128)
	CodeRotation types.CodeRotation // 条码旋转角度(默认不旋转)
	Charset      string
}

// NewCBar 创建新的条码参数
func NewCBar() *CBar {
	return &CBar{
		CodeType:     types.CODE128,
		CodeRotation: types.CodeRotation0,
	}
}

// SetPosition 设置位置
func (c *CBar) SetPosition(x, y int) *CBar {
	c.X = x
	c.Y = y
	return c
}

// SetContent 设置内容
func (c *CBar) SetContent(content string) *CBar {
	c.Content = content
	return c
}

func (c *CBar) SetCharset(charset string) *CBar {
	c.Charset = charset
	return c
}

// SetLineWidth 设置线宽度
func (c *CBar) SetLineWidth(width int) *CBar {
	c.LineWidth = width
	return c
}

// SetHeight 设置高度
func (c *CBar) SetHeight(height int) *CBar {
	c.Height = height
	return c
}

// SetCodeType 设置条码类型
func (c *CBar) SetCodeType(codeType types.CodeType) *CBar {
	c.CodeType = codeType
	return c
}

// SetCodeRotation 设置条码旋转角度
func (c *CBar) SetCodeRotation(rotation types.CodeRotation) *CBar {
	c.CodeRotation = rotation
	return c
}

// Header 获取命令头
func (c *CBar) Header() string {
	return string(c.CodeRotation)
}

// Clause 生成命令子句
func (c *CBar) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %s %d 2 %d %d %d %s",
		c.Header(),
		c.CodeType.String(),
		c.LineWidth,
		c.Height,
		c.X,
		c.Y,
		printertext.Encode(c.Content, c.Charset),
	)

	return command.TextClause(cmd)
}
