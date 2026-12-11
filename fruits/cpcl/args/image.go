package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// CImage CPCL图片参数
type CImage struct {
	BaseCPCLArg
	StartX        int    // 图片起始x坐标
	StartY        int    // 图片起始y坐标
	Image         []byte // 图片数据 (已处理的位图数据)
	Width         int    // 图片宽度(像素)
	Height        int    // 图片高度(像素)
	GrayThreshold int    // 二值化阈值0-255(默认190)
	Compress      bool   // 图片是否压缩(默认不压缩)
	Reverse       bool   // 图片是否反色(默认不反色)
}

// NewCImage 创建新的图片参数
func NewCImage() *CImage {
	return &CImage{
		GrayThreshold: 190,
		Compress:      false,
		Reverse:       false,
	}
}

// SetPosition 设置位置
func (c *CImage) SetPosition(x, y int) *CImage {
	c.StartX = x
	c.StartY = y
	return c
}

// SetImage 设置图片数据
func (c *CImage) SetImage(data []byte, width, height int) *CImage {
	c.Image = data
	c.Width = width
	c.Height = height
	return c
}

// SetGrayThreshold 设置二值化阈值
func (c *CImage) SetGrayThreshold(threshold int) *CImage {
	c.GrayThreshold = threshold
	return c
}

// SetCompress 设置是否压缩
func (c *CImage) SetCompress(compress bool) *CImage {
	c.Compress = compress
	return c
}

// SetReverse 设置是否反色
func (c *CImage) SetReverse(reverse bool) *CImage {
	c.Reverse = reverse
	return c
}

// Header 获取命令头
func (c *CImage) Header() string {
	if c.Compress {
		return "ZG"
	}
	return "CG"
}

// Clause 生成命令子句
func (c *CImage) Clause() *command.Clause {
	return command.BinaryClause(c.AppendTo(nil))
}

// AppendTo appends the command and payload without a trailing CRLF.
func (c *CImage) AppendTo(dst []byte) []byte {
	// 计算字节宽度
	var byteWidth int
	if c.Width%8 == 0 {
		byteWidth = c.Width / 8
	} else {
		byteWidth = c.Width/8 + 1
	}

	// 构建命令
	var cmd string
	if c.Compress {
		cmd = fmt.Sprintf("%s %d %d %d %d %d",
			c.Header(),
			byteWidth,
			c.Height,
			c.StartX/8,
			c.StartY,
			len(c.Image),
		)
	} else {
		cmd = fmt.Sprintf("%s %d %d %d %d",
			c.Header(),
			byteWidth,
			c.Height,
			c.StartX,
			c.StartY,
		)
	}

	// 添加图片数据
	dst = append(dst, cmd...)
	dst = append(dst, ' ')
	return append(dst, c.Image...)
}
