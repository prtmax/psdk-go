package args

import "github.com/prtmax/psdk-go/frame/father/command"

// PPrint POS打印参数
type PPrint struct {
	BasePOSArg
}

// NewPPrint 创建新的打印参数
func NewPPrint() *PPrint {
	return &PPrint{}
}

// Header 获取命令头
func (p *PPrint) Header() []byte {
	return []byte{0x0C} // 换页打印
}

// Clause 生成命令子句
func (p *PPrint) Clause() *command.Clause {
	return command.BinaryClause(p.Header())
}

// PFeed POS进纸参数
type PFeed struct {
	BasePOSArg
	Lines int // 进纸行数
}

// NewPFeed 创建新的进纸参数
func NewPFeed() *PFeed {
	return &PFeed{
		Lines: 1,
	}
}

// SetLines 设置进纸行数
func (p *PFeed) SetLines(lines int) *PFeed {
	p.Lines = lines
	return p
}

// Header 获取命令头
func (p *PFeed) Header() []byte {
	return []byte{0x1B, 0x64}
}

// Clause 生成命令子句
func (p *PFeed) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Lines))
	return command.BinaryClause(data)
}

// PLineDot POS点行进纸参数
type PLineDot struct {
	BasePOSArg
	Dots int // 进纸点数
}

// NewPLineDot 创建新的点行进纸参数
func NewPLineDot() *PLineDot {
	return &PLineDot{
		Dots: 0,
	}
}

// SetDots 设置进纸点数
func (p *PLineDot) SetDots(dots int) *PLineDot {
	p.Dots = dots
	return p
}

// Header 获取命令头
func (p *PLineDot) Header() []byte {
	return []byte{0x1B, 0x4A}
}

// Clause 生成命令子句
func (p *PLineDot) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, p.Header()...)
	data = append(data, byte(p.Dots))
	return command.BinaryClause(data)
}

// PPage POS页面模式参数
type PPage struct {
	BasePOSArg
}

// NewPPage 创建新的页面模式参数
func NewPPage() *PPage {
	return &PPage{}
}

// Header 获取命令头
func (p *PPage) Header() []byte {
	return []byte{0x1C, 0x50}
}

// Clause 生成命令子句
func (p *PPage) Clause() *command.Clause {
	return command.BinaryClause(p.Header())
}
