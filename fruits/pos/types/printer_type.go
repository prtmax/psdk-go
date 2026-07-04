package types

// POSPrinter POS打印机类型枚举
type POSPrinter int

const (
	// Generic 通用POS打印机
	Generic POSPrinter = iota
)

// String 返回打印机类型字符串
func (p POSPrinter) String() string {
	switch p {
	case Generic:
		return "GENERIC"
	default:
		return "UNKNOWN"
	}
}

// Rotation POS旋转角度枚举
type Rotation int

const (
	// Rotation0 旋转0度
	Rotation0 Rotation = iota
	// Rotation90 旋转90度
	Rotation90
	// Rotation180 旋转180度
	Rotation180
	// Rotation270 旋转270度
	Rotation270
)

// GetRotation 获取旋转角度数值
func (r Rotation) GetRotation() int {
	return int(r)
}

// Level POS纠错等级枚举
type Level int

const (
	// LevelL 纠错等级L
	LevelL Level = iota
	// LevelM 纠错等级M
	LevelM
	// LevelQ 纠错等级Q
	LevelQ
	// LevelH 纠错等级H
	LevelH
)

// String 返回纠错等级字符串
func (l Level) String() string {
	switch l {
	case LevelL:
		return "L"
	case LevelM:
		return "M"
	case LevelQ:
		return "Q"
	case LevelH:
		return "H"
	default:
		return "L"
	}
}
