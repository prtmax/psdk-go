package args

import (
	"encoding/binary"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// PPageBar POS页面条码参数
type PPageBar struct {
	BasePOSArg
	X        int            // 条码起始X坐标
	Y        int            // 条码起始Y坐标
	CodeType int            // 条码类型
	Height   int            // 条码高度
	Readable int            // 是否显示可读文字
	Rotation types.Rotation // 旋转角度
	Narrow   int            // 窄条宽度
	Wide     int            // 宽条宽度
	Content  string         // 条码内容
}

// NewPPageBar 创建新的页面条码参数
func NewPPageBar() *PPageBar {
	return &PPageBar{
		CodeType: 1, // 默认CODE128
		Height:   50,
		Readable: 1,
		Rotation: types.Rotation0,
		Narrow:   2,
		Wide:     2,
	}
}

// SetPosition 设置位置
func (p *PPageBar) SetPosition(x, y int) *PPageBar {
	p.X = x
	p.Y = y
	return p
}

// SetCodeType 设置条码类型
func (p *PPageBar) SetCodeType(codeType int) *PPageBar {
	p.CodeType = codeType
	return p
}

// SetHeight 设置高度
func (p *PPageBar) SetHeight(height int) *PPageBar {
	p.Height = height
	return p
}

// SetReadable 设置是否显示可读文字
func (p *PPageBar) SetReadable(readable int) *PPageBar {
	p.Readable = readable
	return p
}

// SetRotation 设置旋转角度
func (p *PPageBar) SetRotation(rotation types.Rotation) *PPageBar {
	p.Rotation = rotation
	return p
}

// SetWidth 设置条码宽度
func (p *PPageBar) SetWidth(narrow, wide int) *PPageBar {
	p.Narrow = narrow
	p.Wide = wide
	return p
}

// SetContent 设置内容
func (p *PPageBar) SetContent(content string) *PPageBar {
	p.Content = content
	return p
}

// Header 获取命令头
func (p *PPageBar) Header() []byte {
	return []byte{0x1C, 0x4C, 0x42}
}

// Clause 生成命令子句
func (p *PPageBar) Clause() *command.Clause {
	// 计算旋转标志
	n := byte(0)
	if p.Rotation.GetRotation() == 1 {
		n |= (0x01 << 6)
	} else if p.Rotation.GetRotation() == 2 {
		n |= (0x02 << 6)
	} else if p.Rotation.GetRotation() == 3 {
		n |= (0x03 << 6)
	}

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

	// 添加条码参数
	data = append(data, byte(p.CodeType))
	data = append(data, n) // 旋转标志
	data = append(data, byte(p.Height))
	data = append(data, byte(p.Narrow))
	data = append(data, byte(p.Wide))
	data = append(data, byte(p.Readable))

	// 添加内容长度和内容
	data = append(data, byte(contentLen%256))
	data = append(data, byte(contentLen/256))
	data = append(data, contentBytes...)

	return command.BinaryClause(data)
}

// PPageImage POS页面图片参数
type PPageImage struct {
	BasePOSArg
	X         int            // 图片起始X坐标
	Y         int            // 图片起始Y坐标
	Width     int            // 图片宽度
	Height    int            // 图片高度
	Rotation  types.Rotation // 旋转角度
	ImageData []byte         // 图片数据
}

// NewPPageImage 创建新的页面图片参数
func NewPPageImage() *PPageImage {
	return &PPageImage{
		Rotation: types.Rotation0,
	}
}

// SetPosition 设置位置
func (p *PPageImage) SetPosition(x, y int) *PPageImage {
	p.X = x
	p.Y = y
	return p
}

// SetSize 设置尺寸
func (p *PPageImage) SetSize(width, height int) *PPageImage {
	p.Width = width
	p.Height = height
	return p
}

// SetRotation 设置旋转角度
func (p *PPageImage) SetRotation(rotation types.Rotation) *PPageImage {
	p.Rotation = rotation
	return p
}

// SetImageData 设置图片数据
func (p *PPageImage) SetImageData(data []byte) *PPageImage {
	p.ImageData = data
	return p
}

// Header 获取命令头
func (p *PPageImage) Header() []byte {
	return []byte{0x1C, 0x4C, 0x49}
}

// Clause 生成命令子句
func (p *PPageImage) Clause() *command.Clause {
	// 计算旋转标志
	n := byte(0)
	if p.Rotation.GetRotation() == 1 {
		n |= (0x01 << 6)
	} else if p.Rotation.GetRotation() == 2 {
		n |= (0x02 << 6)
	} else if p.Rotation.GetRotation() == 3 {
		n |= (0x03 << 6)
	}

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

	// 添加旋转标志
	data = append(data, 0) // 保留字节
	data = append(data, n) // 旋转标志

	// 添加图片尺寸
	data = append(data, byte(p.Width%256))
	data = append(data, byte(p.Width/256))
	data = append(data, byte(p.Height%256))
	data = append(data, byte(p.Height/256))

	// 添加图片数据长度和数据
	dataLen := len(p.ImageData)
	data = append(data, byte(dataLen%256))
	data = append(data, byte(dataLen/256))
	data = append(data, p.ImageData...)

	return command.BinaryClause(data)
}

// PPageTextBar POS页面文本条码参数
type PPageTextBar struct {
	BasePOSArg
	X        int            // 起始X坐标
	Y        int            // 起始Y坐标
	Text     string         // 文本内容
	BarCode  string         // 条码内容
	Rotation types.Rotation // 旋转角度
}

// NewPPageTextBar 创建新的页面文本条码参数
func NewPPageTextBar() *PPageTextBar {
	return &PPageTextBar{
		Rotation: types.Rotation0,
	}
}

// SetPosition 设置位置
func (p *PPageTextBar) SetPosition(x, y int) *PPageTextBar {
	p.X = x
	p.Y = y
	return p
}

// SetText 设置文本内容
func (p *PPageTextBar) SetText(text string) *PPageTextBar {
	p.Text = text
	return p
}

// SetBarCode 设置条码内容
func (p *PPageTextBar) SetBarCode(barCode string) *PPageTextBar {
	p.BarCode = barCode
	return p
}

// SetRotation 设置旋转角度
func (p *PPageTextBar) SetRotation(rotation types.Rotation) *PPageTextBar {
	p.Rotation = rotation
	return p
}

// Header 获取命令头
func (p *PPageTextBar) Header() []byte {
	return []byte{0x1C, 0x4C, 0x54, 0x42}
}

// Clause 生成命令子句
func (p *PPageTextBar) Clause() *command.Clause {
	// 计算旋转标志
	n := byte(0)
	if p.Rotation.GetRotation() == 1 {
		n |= (0x01 << 6)
	} else if p.Rotation.GetRotation() == 2 {
		n |= (0x02 << 6)
	} else if p.Rotation.GetRotation() == 3 {
		n |= (0x03 << 6)
	}

	// 组合文本和条码内容
	combinedContent := p.Text + "\x00" + p.BarCode
	contentBytes := []byte(combinedContent)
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

	// 添加旋转标志
	data = append(data, 0) // 保留字节
	data = append(data, n) // 旋转标志

	// 添加内容长度和内容
	data = append(data, byte(contentLen%256))
	data = append(data, byte(contentLen/256))
	data = append(data, contentBytes...)

	return command.BinaryClause(data)
}
