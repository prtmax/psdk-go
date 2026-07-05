package args

import (
	"encoding/binary"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// PBarCode POS条码参数
type PBarCode struct {
	BasePOSArg
	X        int            // x坐标
	Y        int            // y坐标
	CodeType int            // 条码类型
	Height   int            // 条码高度
	Readable int            // 是否显示可读文字
	Rotation types.Rotation // 旋转角度
	Narrow   int            // 窄条宽度
	Wide     int            // 宽条宽度
	Content  string         // 条码内容
}

// NewPBarCode 创建新的条码参数
func NewPBarCode() *PBarCode {
	return &PBarCode{
		CodeType: 1, // 默认CODE128
		Height:   50,
		Readable: 1,
		Rotation: types.Rotation0,
		Narrow:   2,
		Wide:     2,
	}
}

// SetPosition 设置位置
func (p *PBarCode) SetPosition(x, y int) *PBarCode {
	p.X = x
	p.Y = y
	return p
}

// SetCodeType 设置条码类型
func (p *PBarCode) SetCodeType(codeType int) *PBarCode {
	p.CodeType = codeType
	return p
}

// SetHeight 设置高度
func (p *PBarCode) SetHeight(height int) *PBarCode {
	p.Height = height
	return p
}

// SetReadable 设置是否显示可读文字
func (p *PBarCode) SetReadable(readable int) *PBarCode {
	p.Readable = readable
	return p
}

// SetRotation 设置旋转角度
func (p *PBarCode) SetRotation(rotation types.Rotation) *PBarCode {
	p.Rotation = rotation
	return p
}

// SetWidth 设置条码宽度
func (p *PBarCode) SetWidth(narrow, wide int) *PBarCode {
	p.Narrow = narrow
	p.Wide = wide
	return p
}

// SetContent 设置内容
func (p *PBarCode) SetContent(content string) *PBarCode {
	p.Content = content
	return p
}

// Header 获取命令头
func (p *PBarCode) Header() []byte {
	return []byte{0x1B, 0x4D}
}

// Clause 生成命令子句
func (p *PBarCode) Clause() *command.Clause {
	// 获取内容字节
	contentBytes := []byte(p.Content)

	// 构建命令数据
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 根据条码类型处理
	if p.CodeType == 1 { // CODE128
		// CODE128特殊处理
		codeData := p.processCode128(contentBytes)
		data = append(data, codeData...)
	} else {
		// 其他条码类型的简化处理
		data = append(data, contentBytes...)
	}

	return command.BinaryClause(data)
}

// processCode128 处理CODE128条码
func (p *PBarCode) processCode128(content []byte) []byte {
	// 简化的CODE128处理，实际应该实现完整的CODE128编码逻辑
	result := make([]byte, 0)

	// 添加起始码 (集合A)
	result = append(result, 123, 65)

	// 添加数据
	result = append(result, content...)

	return result
}

// PQRCode POS二维码参数
type PQRCode struct {
	BasePOSArg
	X         int            // x坐标
	Y         int            // y坐标
	Level     types.Level    // 纠错等级
	CellWidth int            // 单元格宽度
	Rotation  types.Rotation // 旋转角度
	Content   string         // 二维码内容
}

// NewPQRCode 创建新的二维码参数
func NewPQRCode() *PQRCode {
	return &PQRCode{
		Level:     types.LevelM,
		CellWidth: 4,
		Rotation:  types.Rotation0,
	}
}

// SetPosition 设置位置
func (p *PQRCode) SetPosition(x, y int) *PQRCode {
	p.X = x
	p.Y = y
	return p
}

// SetLevel 设置纠错等级
func (p *PQRCode) SetLevel(level types.Level) *PQRCode {
	p.Level = level
	return p
}

// SetCellWidth 设置单元格宽度
func (p *PQRCode) SetCellWidth(width int) *PQRCode {
	p.CellWidth = width
	return p
}

// SetRotation 设置旋转角度
func (p *PQRCode) SetRotation(rotation types.Rotation) *PQRCode {
	p.Rotation = rotation
	return p
}

// SetContent 设置内容
func (p *PQRCode) SetContent(content string) *PQRCode {
	p.Content = content
	return p
}

// Header 获取命令头
func (p *PQRCode) Header() []byte {
	return []byte{0x1C, 0x4C, 0x51}
}

// Clause 生成命令子句
func (p *PQRCode) Clause() *command.Clause {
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

	// 添加纠错等级
	data = append(data, byte(p.Level))

	// 添加旋转和单元格宽度
	data = append(data, n)
	data = append(data, byte(p.CellWidth))

	// 添加内容长度
	data = append(data, byte(contentLen%256))
	data = append(data, byte(contentLen/256))

	// 添加内容
	data = append(data, contentBytes...)

	return command.BinaryClause(data)
}
