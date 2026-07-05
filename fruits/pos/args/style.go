package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// PBold POS加粗参数
type PBold struct {
	BasePOSArg
	Bold bool // 是否加粗
}

// NewPBold 创建新的加粗参数
func NewPBold() *PBold {
	return &PBold{
		Bold: false,
	}
}

// SetBold 设置是否加粗
func (p *PBold) SetBold(bold bool) *PBold {
	p.Bold = bold
	return p
}

// Header 获取命令头
func (p *PBold) Header() []byte {
	return []byte{0x1B, 0x45}
}

// Clause 生成命令子句
func (p *PBold) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	if p.Bold {
		data = append(data, 0x01)
	} else {
		data = append(data, 0x00)
	}
	return command.BinaryClause(data)
}

// PUnderline POS下划线参数
type PUnderline struct {
	BasePOSArg
	Underline bool // 是否下划线
}

// NewPUnderline 创建新的下划线参数
func NewPUnderline() *PUnderline {
	return &PUnderline{
		Underline: false,
	}
}

// SetUnderline 设置是否下划线
func (p *PUnderline) SetUnderline(underline bool) *PUnderline {
	p.Underline = underline
	return p
}

// Header 获取命令头
func (p *PUnderline) Header() []byte {
	return []byte{0x1B, 0x2D}
}

// Clause 生成命令子句
func (p *PUnderline) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	if p.Underline {
		data = append(data, 0x01)
	} else {
		data = append(data, 0x00)
	}
	return command.BinaryClause(data)
}

// PDouble POS双倍参数
type PDouble struct {
	BasePOSArg
	DoubleWidth  bool // 双倍宽度
	DoubleHeight bool // 双倍高度
}

// NewPDouble 创建新的双倍参数
func NewPDouble() *PDouble {
	return &PDouble{
		DoubleWidth:  false,
		DoubleHeight: false,
	}
}

// SetDoubleWidth 设置双倍宽度
func (p *PDouble) SetDoubleWidth(doubleWidth bool) *PDouble {
	p.DoubleWidth = doubleWidth
	return p
}

// SetDoubleHeight 设置双倍高度
func (p *PDouble) SetDoubleHeight(doubleHeight bool) *PDouble {
	p.DoubleHeight = doubleHeight
	return p
}

// Header 获取命令头
func (p *PDouble) Header() []byte {
	return []byte{0x1B, 0x21}
}

// Clause 生成命令子句
func (p *PDouble) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)

	var value byte = 0x00
	if p.DoubleWidth {
		value |= 0x20
	}
	if p.DoubleHeight {
		value |= 0x10
	}
	data = append(data, value)

	return command.BinaryClause(data)
}

// PReverse POS反向参数
type PReverse struct {
	BasePOSArg
	Reverse bool // 是否反向
}

// NewPReverse 创建新的反向参数
func NewPReverse() *PReverse {
	return &PReverse{
		Reverse: false,
	}
}

// SetReverse 设置是否反向
func (p *PReverse) SetReverse(reverse bool) *PReverse {
	p.Reverse = reverse
	return p
}

// Header 获取命令头
func (p *PReverse) Header() []byte {
	return []byte{0x1D, 0x42}
}

// Clause 生成命令子句
func (p *PReverse) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	if p.Reverse {
		data = append(data, 0x01)
	} else {
		data = append(data, 0x00)
	}
	return command.BinaryClause(data)
}
