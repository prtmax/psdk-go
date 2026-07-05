package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// ImageMode 图片模式枚举
type ImageMode int

const (
	// ModeNormal 正常模式
	ModeNormal ImageMode = iota
	// ModeDoubleWidth 倍宽模式
	ModeDoubleWidth
	// ModeDoubleHeight 倍高模式
	ModeDoubleHeight
	// ModeDoubleWidthHeight 倍宽高模式
	ModeDoubleWidthHeight
)

// GetMode 获取模式值
func (m ImageMode) GetMode() int {
	return int(m)
}

// EImage ESC图片参数
type EImage struct {
	BaseESCArg
	ImageData     []byte    // 图片数据
	Mode          ImageMode // 图片模式
	Compress      bool      // 图片是否压缩(默认不压缩)
	Reverse       bool      // 图片是否反色(默认不反色)
	GrayThreshold int       // 二值化0-255(默认190)
	Width         int       // 图片宽度
	Height        int       // 图片高度
}

// NewEImage 创建新的图片参数
func NewEImage() *EImage {
	return &EImage{
		Mode:          ModeNormal,
		Compress:      false,
		Reverse:       false,
		GrayThreshold: 190,
	}
}

// SetImageData 设置图片数据
func (e *EImage) SetImageData(data []byte) *EImage {
	e.ImageData = data
	return e
}

// SetMode 设置图片模式
func (e *EImage) SetMode(mode ImageMode) *EImage {
	e.Mode = mode
	return e
}

// SetCompress 设置是否压缩
func (e *EImage) SetCompress(compress bool) *EImage {
	e.Compress = compress
	return e
}

// SetReverse 设置是否反色
func (e *EImage) SetReverse(reverse bool) *EImage {
	e.Reverse = reverse
	return e
}

// SetGrayThreshold 设置二值化阈值
func (e *EImage) SetGrayThreshold(threshold int) *EImage {
	e.GrayThreshold = threshold
	return e
}

// SetSize 设置图片尺寸
func (e *EImage) SetSize(width, height int) *EImage {
	e.Width = width
	e.Height = height
	return e
}

// Header 获取命令头
func (e *EImage) Header() []byte {
	if e.Compress {
		return []byte{0x1F, 0x00}
	}
	return []byte{0x1D, 0x76, 0x30}
}

// Clause 生成命令子句
func (e *EImage) Clause() *command.Clause {
	// 计算字节宽度
	var byteWidth int
	if e.Width%8 != 0 {
		byteWidth = e.Width/8 + 1
	} else {
		byteWidth = e.Width / 8
	}

	data := make([]byte, 0)
	data = append(data, e.Header()...)

	if e.Compress {
		// 压缩模式
		data = append(data, byte(byteWidth/256))
		data = append(data, byte(byteWidth%256))
		data = append(data, byte(e.Height/256))
		data = append(data, byte(e.Height%256))

		// 压缩数据长度
		compressedLen := len(e.ImageData) - 2
		data = append(data, byte((compressedLen>>24)&0xff))
		data = append(data, byte((compressedLen>>16)&0xff))
		data = append(data, byte((compressedLen>>8)&0xff))
		data = append(data, byte(compressedLen&0xff))

		// 添加压缩后的图片数据（跳过前2字节）
		if len(e.ImageData) > 2 {
			data = append(data, e.ImageData[2:]...)
		}
	} else {
		// 普通模式
		data = append(data, byte(e.Mode.GetMode()))
		data = append(data, byte(byteWidth%256))
		data = append(data, byte(byteWidth/256))
		data = append(data, byte(e.Height%256))
		data = append(data, byte(e.Height/256))
		data = append(data, e.ImageData...)
	}

	return command.BinaryClause(data)
}

// EImageGray ESC灰度图片参数
type EImageGray struct {
	BaseESCArg
	ImageData []byte // 图片数据
	Width     int    // 图片宽度
	Height    int    // 图片高度
}

// NewEImageGray 创建新的灰度图片参数
func NewEImageGray() *EImageGray {
	return &EImageGray{}
}

// SetImageData 设置图片数据
func (e *EImageGray) SetImageData(data []byte) *EImageGray {
	e.ImageData = data
	return e
}

// SetSize 设置图片尺寸
func (e *EImageGray) SetSize(width, height int) *EImageGray {
	e.Width = width
	e.Height = height
	return e
}

// Header 获取命令头
func (e *EImageGray) Header() []byte {
	return []byte{0x1D, 0x76, 0x30, 0x02}
}

// Clause 生成命令子句
func (e *EImageGray) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, byte(e.Width%256))
	data = append(data, byte(e.Width/256))
	data = append(data, byte(e.Height%256))
	data = append(data, byte(e.Height/256))
	data = append(data, e.ImageData...)

	return command.BinaryClause(data)
}
