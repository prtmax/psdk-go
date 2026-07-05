package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// ELine ESC线条参数
type ELine struct {
	BaseESCArg
	X int // 线条x坐标
	Y int // 线条y坐标
}

// NewELine 创建新的线条参数
func NewELine() *ELine {
	return &ELine{}
}

// SetPosition 设置位置
func (e *ELine) SetPosition(x, y int) *ELine {
	e.X = x
	e.Y = y
	return e
}

// Header 获取命令头
func (e *ELine) Header() []byte {
	return []byte{0x00, 0x01}
}

// Clause 生成命令子句
func (e *ELine) Clause() *command.Clause {
	data := make([]byte, 4)
	copy(data[0:2], e.Header())
	data[2] = byte(e.X)
	data[3] = byte(e.Y)
	return command.BinaryClause(data)
}

// ELineDot ESC进纸参数
type ELineDot struct {
	BaseESCArg
	Dot int // 进纸点数
}

// NewELineDot 创建新的进纸参数
func NewELineDot() *ELineDot {
	return &ELineDot{}
}

// SetDot 设置进纸点数
func (e *ELineDot) SetDot(dot int) *ELineDot {
	e.Dot = dot
	return e
}

// Header 获取命令头
func (e *ELineDot) Header() []byte {
	return []byte{0x1B, 0x4A}
}

// Clause 生成命令子句
func (e *ELineDot) Clause() *command.Clause {
	data := make([]byte, 3)
	copy(data[0:2], e.Header())
	data[2] = byte(e.Dot)
	return command.BinaryClause(data)
}

// EBackLineDot ESC回纸参数
type EBackLineDot struct {
	BaseESCArg
	Dot int // 回纸点数
}

// NewEBackLineDot 创建新的回纸参数
func NewEBackLineDot() *EBackLineDot {
	return &EBackLineDot{}
}

// SetDot 设置回纸点数
func (e *EBackLineDot) SetDot(dot int) *EBackLineDot {
	e.Dot = dot
	return e
}

// Header 获取命令头
func (e *EBackLineDot) Header() []byte {
	return []byte{0x10, 0xFF, 0x81}
}

// Clause 生成命令子句
func (e *EBackLineDot) Clause() *command.Clause {
	data := make([]byte, 3)
	copy(data[0:2], e.Header())
	data[2] = byte(e.Dot)
	return command.BinaryClause(data)
}
