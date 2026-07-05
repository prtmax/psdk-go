package args

import (
	"encoding/binary"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// PPageText POS页面模式文本参数
type PPageText struct {
	BasePOSArg
	X        int            // x坐标
	Y        int            // y坐标
	Rotation types.Rotation // 旋转角度
	Content  string         // 文本内容
}

// NewPPageText 创建新的页面模式文本参数
func NewPPageText() *PPageText {
	return &PPageText{
		Rotation: types.Rotation0,
	}
}

// SetPosition 设置位置
func (p *PPageText) SetPosition(x, y int) *PPageText {
	p.X = x
	p.Y = y
	return p
}

// SetRotation 设置旋转角度
func (p *PPageText) SetRotation(rotation types.Rotation) *PPageText {
	p.Rotation = rotation
	return p
}

// SetContent 设置内容
func (p *PPageText) SetContent(content string) *PPageText {
	p.Content = content
	return p
}

// Header 获取命令头
func (p *PPageText) Header() []byte {
	return []byte{0x1c, 0x4c, 0x54}
}

// Clause 生成命令子句
func (p *PPageText) Clause() *command.Clause {
	// 计算旋转标志
	n := byte(0)
	if p.Rotation.GetRotation() == 1 {
		n |= (0x01 << 6)
	} else if p.Rotation.GetRotation() == 2 {
		n |= (0x02 << 6)
	} else if p.Rotation.GetRotation() == 3 {
		n |= (0x03 << 6)
	}

	// 获取文本字节（使用GB2312编码）
	contentBytes := []byte(p.Content) // 简化处理，实际应该使用GB2312编码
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

	// 添加旋转和长度信息
	data = append(data, 0)                    // 保留字节
	data = append(data, n)                    // 旋转标志
	data = append(data, byte(contentLen%256)) // 长度低字节
	data = append(data, byte(contentLen/256)) // 长度高字节

	// 添加文本内容
	data = append(data, contentBytes...)

	return command.BinaryClause(data)
}

// PLF POS换行参数
type PLF struct {
	BasePOSArg
}

// NewPLF 创建新的换行参数
func NewPLF() *PLF {
	return &PLF{}
}

// Header 获取命令头
func (p *PLF) Header() []byte {
	return []byte{0x0A}
}

// Clause 生成命令子句
func (p *PLF) Clause() *command.Clause {
	return command.BinaryClause(p.Header())
}

// PCR POS回车参数
type PCR struct {
	BasePOSArg
}

// NewPCR 创建新的回车参数
func NewPCR() *PCR {
	return &PCR{}
}

// Header 获取命令头
func (p *PCR) Header() []byte {
	return []byte{0x0D}
}

// Clause 生成命令子句
func (p *PCR) Clause() *command.Clause {
	return command.BinaryClause(p.Header())
}
