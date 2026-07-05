package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// PLineChar POS行字符参数
type PLineChar struct {
	BasePOSArg
	Char byte // 行字符
}

// NewPLineChar 创建新的行字符参数
func NewPLineChar() *PLineChar {
	return &PLineChar{
		Char: '-',
	}
}

// SetChar 设置行字符
func (p *PLineChar) SetChar(char byte) *PLineChar {
	p.Char = char
	return p
}

// Header 获取命令头
func (p *PLineChar) Header() []byte {
	return []byte{0x1B, 0x2D}
}

// Clause 生成命令子句
func (p *PLineChar) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, p.Char)
	return command.BinaryClause(data)
}

// PLine POS线条参数
type PLine struct {
	BasePOSArg
	Length int // 线条长度
}

// NewPLine 创建新的线条参数
func NewPLine() *PLine {
	return &PLine{
		Length: 0,
	}
}

// SetLength 设置线条长度
func (p *PLine) SetLength(length int) *PLine {
	p.Length = length
	return p
}

// Header 获取命令头
func (p *PLine) Header() []byte {
	return []byte{0x1B, 0x2D}
}

// Clause 生成命令子句
func (p *PLine) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 重复绘制指定长度的线条字符
	for i := 0; i < p.Length; i++ {
		data = append(data, '-')
	}

	return command.BinaryClause(data)
}

// PPicFlash POS Flash图片参数
type PPicFlash struct {
	BasePOSArg
	PicName string // 图片名称
	X       int    // X坐标
	Y       int    // Y坐标
}

// NewPPicFlash 创建新的Flash图片参数
func NewPPicFlash() *PPicFlash {
	return &PPicFlash{}
}

// SetPicName 设置图片名称
func (p *PPicFlash) SetPicName(name string) *PPicFlash {
	p.PicName = name
	return p
}

// SetPosition 设置位置
func (p *PPicFlash) SetPosition(x, y int) *PPicFlash {
	p.X = x
	p.Y = y
	return p
}

// Header 获取命令头
func (p *PPicFlash) Header() []byte {
	return []byte{0x1C, 0x70}
}

// Clause 生成命令子句
func (p *PPicFlash) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 添加坐标
	data = append(data, byte(p.X%256))
	data = append(data, byte(p.X/256))
	data = append(data, byte(p.Y%256))
	data = append(data, byte(p.Y/256))

	// 添加图片名称
	nameBytes := []byte(p.PicName)
	nameLen := len(nameBytes)
	data = append(data, byte(nameLen))
	data = append(data, nameBytes...)

	return command.BinaryClause(data)
}

// PBatteryVolume POS电池电量查询参数
type PBatteryVolume struct {
	BasePOSArg
}

// NewPBatteryVolume 创建新的电池电量查询参数
func NewPBatteryVolume() *PBatteryVolume {
	return &PBatteryVolume{}
}

// Header 获取命令头
func (p *PBatteryVolume) Header() []byte {
	return []byte{0x10, 0xFF, 0xEF, 0xF3}
}

// Clause 生成命令子句
func (p *PBatteryVolume) Clause() *command.Clause {
	return command.BinaryClause(p.Header())
}

// Newline 不需要换行
func (p *PBatteryVolume) Newline() bool {
	return false
}

// PPage POS页面模式参数（已在print.go中实现，这里是扩展版本）
type PPageAdvanced struct {
	BasePOSArg
	Width  int // 页面宽度
	Height int // 页面高度
}

// NewPPageAdvanced 创建新的高级页面模式参数
func NewPPageAdvanced() *PPageAdvanced {
	return &PPageAdvanced{
		Width:  576,
		Height: 800,
	}
}

// SetSize 设置页面尺寸
func (p *PPageAdvanced) SetSize(width, height int) *PPageAdvanced {
	p.Width = width
	p.Height = height
	return p
}

// Header 获取命令头
func (p *PPageAdvanced) Header() []byte {
	return []byte{0x1C, 0x50}
}

// Clause 生成命令子句
func (p *PPageAdvanced) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	// 添加页面尺寸
	data = append(data, byte(p.Width%256))
	data = append(data, byte(p.Width/256))
	data = append(data, byte(p.Height%256))
	data = append(data, byte(p.Height/256))

	return command.BinaryClause(data)
}
