package args

import (
	"encoding/binary"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// PImage POS图片参数（增强版）
type PImageAdvanced struct {
	BasePOSArg
	X             int    // 图片起始X坐标
	Y             int    // 图片起始Y坐标
	Width         int    // 图片宽度
	Height        int    // 图片高度
	ImageData     []byte // 图片数据
	Mode          int    // 图片模式 0:正常 1:倍宽 2:倍高 3:倍宽高
	GrayThreshold int    // 二值化阈值 0-255
	Compress      bool   // 是否压缩
	Reverse       bool   // 是否反色
}

// NewPImageAdvanced 创建新的增强图片参数
func NewPImageAdvanced() *PImageAdvanced {
	return &PImageAdvanced{
		Mode:          0,
		GrayThreshold: 190,
		Compress:      false,
		Reverse:       false,
	}
}

// SetPosition 设置位置
func (p *PImageAdvanced) SetPosition(x, y int) *PImageAdvanced {
	p.X = x
	p.Y = y
	return p
}

// SetSize 设置尺寸
func (p *PImageAdvanced) SetSize(width, height int) *PImageAdvanced {
	p.Width = width
	p.Height = height
	return p
}

// SetImageData 设置图片数据
func (p *PImageAdvanced) SetImageData(data []byte) *PImageAdvanced {
	p.ImageData = data
	return p
}

// SetMode 设置图片模式
func (p *PImageAdvanced) SetMode(mode int) *PImageAdvanced {
	p.Mode = mode
	return p
}

// SetGrayThreshold 设置二值化阈值
func (p *PImageAdvanced) SetGrayThreshold(threshold int) *PImageAdvanced {
	p.GrayThreshold = threshold
	return p
}

// SetCompress 设置是否压缩
func (p *PImageAdvanced) SetCompress(compress bool) *PImageAdvanced {
	p.Compress = compress
	return p
}

// SetReverse 设置是否反色
func (p *PImageAdvanced) SetReverse(reverse bool) *PImageAdvanced {
	p.Reverse = reverse
	return p
}

// Header 获取命令头
func (p *PImageAdvanced) Header() []byte {
	if p.Compress {
		return []byte{0x1f, 0x00}
	}
	return []byte{0x1d, 0x76, 0x30}
}

// Clause 生成命令子句
func (p *PImageAdvanced) Clause() *command.Clause {
	return command.BinaryClause(p.AppendTo(nil))
}

// AppendTo appends the image command without an intermediate payload copy.
func (p *PImageAdvanced) AppendTo(dst []byte) []byte {
	byteWidth := (p.Width + 7) / 8
	if p.Compress {
		// Native compression expects caller-supplied zlib data, without its
		// two-byte wrapper header on the wire. Invert before compression.
		if len(p.ImageData) < 2 {
			return dst
		}
		dst = append(dst, p.Header()...)
		dst = binary.BigEndian.AppendUint16(dst, uint16(byteWidth))
		dst = binary.BigEndian.AppendUint16(dst, uint16(p.Height))
		dst = binary.BigEndian.AppendUint32(dst, uint32(len(p.ImageData)-2))
		return append(dst, p.ImageData[2:]...)
	}
	dst = append(dst, p.Header()...)
	dst = append(dst, byte(p.Mode))
	dst = binary.LittleEndian.AppendUint16(dst, uint16(byteWidth))
	dst = binary.LittleEndian.AppendUint16(dst, uint16(p.Height))
	if p.Reverse {
		for _, pixel := range p.ImageData {
			dst = append(dst, ^pixel)
		}
	} else {
		dst = append(dst, p.ImageData...)
	}
	return dst
}

// PPageQRCodeAdvanced POS页面二维码参数（增强版）
type PPageQRCodeAdvanced struct {
	BasePOSArg
	X         int            // 二维码起始X坐标
	Y         int            // 二维码起始Y坐标
	Level     types.Level    // 纠错等级
	CellWidth int            // 单元格宽度
	Rotation  types.Rotation // 旋转角度
	Content   string         // 二维码内容
	Model     int            // 二维码模型 1或2
	Mask      int            // 掩码模式 0-7
}

// NewPPageQRCodeAdvanced 创建新的增强页面二维码参数
func NewPPageQRCodeAdvanced() *PPageQRCodeAdvanced {
	return &PPageQRCodeAdvanced{
		Level:     types.LevelM,
		CellWidth: 4,
		Rotation:  types.Rotation0,
		Model:     2,
		Mask:      0,
	}
}

// SetPosition 设置位置
func (p *PPageQRCodeAdvanced) SetPosition(x, y int) *PPageQRCodeAdvanced {
	p.X = x
	p.Y = y
	return p
}

// SetLevel 设置纠错等级
func (p *PPageQRCodeAdvanced) SetLevel(level types.Level) *PPageQRCodeAdvanced {
	p.Level = level
	return p
}

// SetCellWidth 设置单元格宽度
func (p *PPageQRCodeAdvanced) SetCellWidth(width int) *PPageQRCodeAdvanced {
	p.CellWidth = width
	return p
}

// SetRotation 设置旋转角度
func (p *PPageQRCodeAdvanced) SetRotation(rotation types.Rotation) *PPageQRCodeAdvanced {
	p.Rotation = rotation
	return p
}

// SetContent 设置内容
func (p *PPageQRCodeAdvanced) SetContent(content string) *PPageQRCodeAdvanced {
	p.Content = content
	return p
}

// SetModel 设置二维码模型
func (p *PPageQRCodeAdvanced) SetModel(model int) *PPageQRCodeAdvanced {
	p.Model = model
	return p
}

// SetMask 设置掩码模式
func (p *PPageQRCodeAdvanced) SetMask(mask int) *PPageQRCodeAdvanced {
	p.Mask = mask
	return p
}

// Header 获取命令头
func (p *PPageQRCodeAdvanced) Header() []byte {
	return []byte{0x1C, 0x4C, 0x51}
}

// Clause 生成命令子句
func (p *PPageQRCodeAdvanced) Clause() *command.Clause {
	// 计算旋转标志
	n := byte(0)
	if p.Rotation.GetRotation() == 1 {
		n |= (0x01 << 6)
	} else if p.Rotation.GetRotation() == 2 {
		n |= (0x02 << 6)
	} else if p.Rotation.GetRotation() == 3 {
		n |= (0x03 << 6)
	}

	// 添加模型和掩码信息到n
	n |= byte(p.Model << 2) // 模型位
	n |= byte(p.Mask)       // 掩码位

	// 获取内容字节
	contentBytes := []byte(p.Content)
	contentLen := len(contentBytes)

	// 构建命令数据
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 添加坐标
	xBytes := make([]byte, 2)
	yBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(xBytes, uint16(p.X))
	binary.LittleEndian.PutUint16(yBytes, uint16(p.Y))
	data = append(data, xBytes...)
	data = append(data, yBytes...)

	// 添加纠错等级
	data = append(data, byte(p.Level))

	// 添加旋转、模型、掩码标志
	data = append(data, n)

	// 添加单元格宽度
	data = append(data, byte(p.CellWidth))

	// 添加内容长度
	data = append(data, byte(contentLen%256))
	data = append(data, byte(contentLen/256))

	// 添加内容
	data = append(data, contentBytes...)

	return command.BinaryClause(data)
}
