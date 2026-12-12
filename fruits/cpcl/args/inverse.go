package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

// CInverse CPCL反色文本参数
type CInverse struct {
	BaseCPCLArg
	X        int            // 文字反色起始x坐标
	Y        int            // 文字反色起始y坐标
	Font     types.Font     // 反色文字字体
	Content  string         // 文本内容
	Rotation types.Rotation // 旋转角度(默认不旋转)
}

// NewCInverse 创建新的反色文本参数
func NewCInverse() *CInverse {
	return &CInverse{
		Font:     types.TSS16,
		Rotation: types.Rotation0,
	}
}

// SetPosition 设置位置
func (c *CInverse) SetPosition(x, y int) *CInverse {
	c.X = x
	c.Y = y
	return c
}

// SetFont 设置字体
func (c *CInverse) SetFont(font types.Font) *CInverse {
	c.Font = font
	return c
}

// SetContent 设置内容
func (c *CInverse) SetContent(content string) *CInverse {
	c.Content = content
	return c
}

// SetRotation 设置旋转角度
func (c *CInverse) SetRotation(rotation types.Rotation) *CInverse {
	c.Rotation = rotation
	return c
}

// Header 获取命令头
func (c *CInverse) Header() string {
	return "INVERSE-LINE"
}

// Clause 生成命令子句
func (c *CInverse) Clause() *command.Clause {
	// The device font layout uses the reference SDK's UTF-16 code-unit count.
	var textLength int
	for _, r := range c.Content {
		textLength++
		if r > 0xffff {
			textLength++
		}
	}

	var startx, starty, endx, endy, height int

	switch c.Rotation {
	case types.Rotation90:
		startx = c.X
		starty = c.Y - textLength*(c.Font.Height/2)
		endx = c.X + c.Font.Height
		endy = c.Y - textLength*(c.Font.Height/2)
		height = textLength * (c.Font.Height / 2)
	case types.Rotation180:
		startx = c.X - textLength*(c.Font.Height/2)
		starty = c.Y - c.Font.Height
		endx = c.X
		endy = c.Y - c.Font.Height
		height = c.Font.Height
	case types.Rotation270:
		startx = c.X - c.Font.Height
		starty = c.Y
		endx = c.X
		endy = c.Y
		height = textLength * (c.Font.Height / 2)
	default: // Rotation0
		startx = c.X
		starty = c.Y
		endx = c.X + textLength*(c.Font.Height/2)
		endy = c.Y
		height = c.Font.Height
	}

	cmd := fmt.Sprintf("%s %d %d %d %d %d",
		c.Header(),
		startx,
		starty,
		endx,
		endy,
		height,
	)

	return command.TextClause(cmd)
}
