package types

// Font TSPL字体定义
type Font struct {
	Name   string // 字体名称
	Width  int    // 字体宽度
	Height int    // 字体高度
}

// 预定义字体常量
var (
	// TSS16 16点阵字体
	TSS16 = Font{Name: "TSS16.BF2", Width: 16, Height: 16}
	// TSS20 20点阵字体
	TSS20 = Font{Name: "TSS20.BF2", Width: 20, Height: 20}
	// TSS24 24点阵字体
	TSS24 = Font{Name: "TSS24.BF2", Width: 24, Height: 24}
	// TSS32 32点阵字体
	TSS32 = Font{Name: "TSS32.BF2", Width: 32, Height: 32}
)

// Rotation 旋转角度枚举
type Rotation string

const (
	// Rotation0 旋转0度
	Rotation0 Rotation = "0"
	// Rotation90 旋转90度
	Rotation90 Rotation = "90"
	// Rotation180 旋转180度
	Rotation180 Rotation = "180"
	// Rotation270 旋转270度
	Rotation270 Rotation = "270"
)

// Alignment 对齐方式枚举
type Alignment int

const (
	// AlignmentDefault 默认对齐
	AlignmentDefault Alignment = iota
	// AlignmentLeft 左对齐
	AlignmentLeft
	// AlignmentCenter 居中对齐
	AlignmentCenter
	// AlignmentRight 右对齐
	AlignmentRight
)

// String 返回对齐方式字符串
func (a Alignment) String() string {
	switch a {
	case AlignmentLeft:
		return "LEFT"
	case AlignmentCenter:
		return "CENTER"
	case AlignmentRight:
		return "RIGHT"
	default:
		return ""
	}
}
