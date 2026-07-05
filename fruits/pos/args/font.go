package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// FontType POS字体类型枚举
type FontType int

const (
	// FontTSS16 16点阵字体
	FontTSS16 FontType = 0
	// FontTSS20 20点阵字体
	FontTSS20 FontType = 1
	// FontTSS24 24点阵字体
	FontTSS24 FontType = 2
)

// GetFont 获取字体值
func (f FontType) GetFont() byte {
	return byte(f)
}

// PFont POS字体参数
type PFont struct {
	BasePOSArg
	Font FontType // 字体类型
}

// NewPFont 创建新的字体参数
func NewPFont() *PFont {
	return &PFont{
		Font: FontTSS16,
	}
}

// SetFont 设置字体类型
func (p *PFont) SetFont(font FontType) *PFont {
	p.Font = font
	return p
}

// Header 获取命令头
func (p *PFont) Header() []byte {
	return []byte{0x1B, 0x4D}
}

// Clause 生成命令子句
func (p *PFont) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, p.Font.GetFont())
	return command.BinaryClause(data)
}

// PFontSize POS字体大小参数
type PFontSize struct {
	BasePOSArg
	Size int // 字体大小 0-7
}

// NewPFontSize 创建新的字体大小参数
func NewPFontSize() *PFontSize {
	return &PFontSize{
		Size: 0,
	}
}

// SetSize 设置字体大小
func (p *PFontSize) SetSize(size int) *PFontSize {
	p.Size = size
	return p
}

// Header 获取命令头
func (p *PFontSize) Header() []byte {
	return []byte{0x1D, 0x21}
}

// Clause 生成命令子句
func (p *PFontSize) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Size))
	return command.BinaryClause(data)
}

// PCharSpace POS字符间距参数
type PCharSpace struct {
	BasePOSArg
	Space int // 字符间距
}

// NewPCharSpace 创建新的字符间距参数
func NewPCharSpace() *PCharSpace {
	return &PCharSpace{
		Space: 0,
	}
}

// SetSpace 设置字符间距
func (p *PCharSpace) SetSpace(space int) *PCharSpace {
	p.Space = space
	return p
}

// Header 获取命令头
func (p *PCharSpace) Header() []byte {
	return []byte{0x1B, 0x20}
}

// Clause 生成命令子句
func (p *PCharSpace) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Space))
	return command.BinaryClause(data)
}

// PLineSpace POS行间距参数
type PLineSpace struct {
	BasePOSArg
	Space int // 行间距
}

// NewPLineSpace 创建新的行间距参数
func NewPLineSpace() *PLineSpace {
	return &PLineSpace{
		Space: 30,
	}
}

// SetSpace 设置行间距
func (p *PLineSpace) SetSpace(space int) *PLineSpace {
	p.Space = space
	return p
}

// Header 获取命令头
func (p *PLineSpace) Header() []byte {
	return []byte{0x1B, 0x33}
}

// Clause 生成命令子句
func (p *PLineSpace) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Space))
	return command.BinaryClause(data)
}

// PRotation POS旋转参数
type PRotation struct {
	BasePOSArg
	Rotation types.Rotation // 旋转角度
}

// NewPRotation 创建新的旋转参数
func NewPRotation() *PRotation {
	return &PRotation{
		Rotation: types.Rotation0,
	}
}

// SetRotation 设置旋转角度
func (p *PRotation) SetRotation(rotation types.Rotation) *PRotation {
	p.Rotation = rotation
	return p
}

// Header 获取命令头
func (p *PRotation) Header() []byte {
	return []byte{0x1B, 0x56}
}

// Clause 生成命令子句
func (p *PRotation) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Rotation.GetRotation()))
	return command.BinaryClause(data)
}
