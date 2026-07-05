package args

import (
	"encoding/binary"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// PAbsPosition POS绝对位置参数
type PAbsPosition struct {
	BasePOSArg
	Value int // 绝对位置值
}

// NewPAbsPosition 创建新的绝对位置参数
func NewPAbsPosition() *PAbsPosition {
	return &PAbsPosition{
		Value: 0,
	}
}

// SetValue 设置绝对位置值
func (p *PAbsPosition) SetValue(value int) *PAbsPosition {
	p.Value = value
	return p
}

// Header 获取命令头
func (p *PAbsPosition) Header() []byte {
	return []byte{0x1B, 0x24}
}

// Clause 生成命令子句
func (p *PAbsPosition) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Value%256))
	data = append(data, byte(p.Value/256))
	return command.BinaryClause(data)
}

// PRelPosition POS相对位置参数
type PRelPosition struct {
	BasePOSArg
	Value int // 相对位置值
}

// NewPRelPosition 创建新的相对位置参数
func NewPRelPosition() *PRelPosition {
	return &PRelPosition{
		Value: 0,
	}
}

// SetValue 设置相对位置值
func (p *PRelPosition) SetValue(value int) *PRelPosition {
	p.Value = value
	return p
}

// Header 获取命令头
func (p *PRelPosition) Header() []byte {
	return []byte{0x1B, 0x5C}
}

// Clause 生成命令子句
func (p *PRelPosition) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 处理负数的相对位置
	if p.Value >= 0 {
		data = append(data, byte(p.Value%256))
		data = append(data, byte(p.Value/256))
	} else {
		// 负数使用补码表示
		absValue := uint16(-p.Value)
		complement := ^absValue + 1
		data = append(data, byte(complement%256))
		data = append(data, byte(complement/256))
	}

	return command.BinaryClause(data)
}

// PLeftMargin POS左边距参数
type PLeftMargin struct {
	BasePOSArg
	Margin int // 左边距值
}

// NewPLeftMargin 创建新的左边距参数
func NewPLeftMargin() *PLeftMargin {
	return &PLeftMargin{
		Margin: 0,
	}
}

// SetMargin 设置左边距值
func (p *PLeftMargin) SetMargin(margin int) *PLeftMargin {
	p.Margin = margin
	return p
}

// Header 获取命令头
func (p *PLeftMargin) Header() []byte {
	return []byte{0x1D, 0x4C}
}

// Clause 生成命令子句
func (p *PLeftMargin) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Margin%256))
	data = append(data, byte(p.Margin/256))
	return command.BinaryClause(data)
}

// PLocation POS打印位置参数
type PLocation struct {
	BasePOSArg
	X int // X坐标
	Y int // Y坐标
}

// NewPLocation 创建新的打印位置参数
func NewPLocation() *PLocation {
	return &PLocation{
		X: 0,
		Y: 0,
	}
}

// SetLocation 设置打印位置
func (p *PLocation) SetLocation(x, y int) *PLocation {
	p.X = x
	p.Y = y
	return p
}

// Header 获取命令头
func (p *PLocation) Header() []byte {
	return []byte{0x1B, 0x24}
}

// Clause 生成命令子句
func (p *PLocation) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 添加X坐标
	xBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(xBytes, uint16(p.X))
	data = append(data, xBytes...)

	// 添加Y坐标命令
	data = append(data, 0x1B, 0x5C)
	yBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(yBytes, uint16(p.Y))
	data = append(data, yBytes...)

	return command.BinaryClause(data)
}
