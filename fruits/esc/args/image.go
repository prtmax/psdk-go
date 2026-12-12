package args

import (
	"encoding/binary"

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
	ModelA        bool      // QR-285A uses 1F 10 and preserves the ZLIB header.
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
		if e.ModelA {
			return []byte{0x1F, 0x10}
		}
		return []byte{0x1F, 0x00}
	}
	return []byte{0x1D, 0x76, 0x30}
}

// Clause 生成命令子句
func (e *EImage) Clause() *command.Clause {
	return command.BinaryClause(e.AppendTo(nil))
}

// AppendTo appends a raster command for caller-supplied packed pixels or a
// full ZLIB stream when Compress is set.
func (e *EImage) AppendTo(dst []byte) []byte {
	// 计算字节宽度
	var byteWidth int
	if e.Width%8 != 0 {
		byteWidth = e.Width/8 + 1
	} else {
		byteWidth = e.Width / 8
	}

	if e.Compress {
		if len(e.ImageData) <= 2 {
			return dst
		}
		payload := e.ImageData
		if !e.ModelA {
			payload = payload[2:]
		}
		dst = append(dst, e.Header()...)
		dst = binary.BigEndian.AppendUint16(dst, uint16(byteWidth))
		dst = binary.BigEndian.AppendUint16(dst, uint16(e.Height))
		dst = binary.BigEndian.AppendUint32(dst, uint32(len(payload)))
		return append(dst, payload...)
	}
	dst = append(dst, e.Header()...)
	dst = append(dst, byte(e.Mode.GetMode()))
	dst = binary.LittleEndian.AppendUint16(dst, uint16(byteWidth))
	dst = binary.LittleEndian.AppendUint16(dst, uint16(e.Height))
	return append(dst, e.ImageData...)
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
	return []byte{0x1D, 0x76, 0x30, 0x00}
}

// Clause 生成命令子句
func (e *EImageGray) Clause() *command.Clause {
	return command.BinaryClause(e.AppendTo(nil))
}

func (e *EImageGray) AppendTo(dst []byte) []byte {
	dst = append(dst, e.Header()...)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(e.Width))
	dst = binary.LittleEndian.AppendUint16(dst, uint16(e.Height))
	return append(dst, e.ImageData...)
}
