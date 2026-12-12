package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// Location 打印位置枚举
type Location int

const (
	// LocationLeft 居左
	LocationLeft Location = 0
	// LocationCenter 居中
	LocationCenter Location = 1
	// LocationRight 居右
	LocationRight Location = 2
)

// GetLocation 获取位置值
func (l Location) GetLocation() byte {
	return byte(l)
}

// ELocation ESC打印位置参数
type ELocation struct {
	BaseESCArg
	Location Location // 打印位置(默认居中)
}

// NewELocation 创建新的位置参数
func NewELocation() *ELocation {
	return &ELocation{
		Location: LocationCenter,
	}
}

// SetLocation 设置打印位置
func (e *ELocation) SetLocation(location Location) *ELocation {
	e.Location = location
	return e
}

// Header 获取命令头
func (e *ELocation) Header() []byte {
	return []byte{0x1B, 0x61}
}

// Clause 生成命令子句
func (e *ELocation) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, e.Location.GetLocation())
	return command.BinaryClause(data)
}

// EPosition ESC位置设置参数
type EPosition struct {
	BaseESCArg
	X           int // X坐标
	Y           int // Y坐标
	positionSet bool
}

// NewEPosition 创建新的位置设置参数
func NewEPosition() *EPosition {
	return &EPosition{}
}

// SetPosition 设置位置
func (e *EPosition) SetPosition(x, y int) *EPosition {
	e.X = x
	e.Y = y
	e.positionSet = true
	return e
}

// Header 获取命令头
func (e *EPosition) Header() []byte {
	return []byte{0x1d, 0x0c}
}

// Clause 生成命令子句
func (e *EPosition) Clause() *command.Clause {
	if !e.positionSet && e.X == 0 && e.Y == 0 {
		return command.BinaryClause(e.Header())
	}
	return command.BinaryClause([]byte{0x1d, 0x0c, byte(e.X), byte(e.X >> 8), byte(e.Y), byte(e.Y >> 8)})
}
