package types

// Rotation 旋转角度枚举
type Rotation string

const (
	// Rotation0 旋转0度
	Rotation0 Rotation = ""
	// Rotation90 旋转90度
	Rotation90 Rotation = "90"
	// Rotation180 旋转180度
	Rotation180 Rotation = "180"
	// Rotation270 旋转270度
	Rotation270 Rotation = "270"
)

// CodeRotation 条码旋转角度枚举
type CodeRotation string

const (
	// CodeRotation0 条码旋转0度
	CodeRotation0 CodeRotation = "B"
	// CodeRotation90 条码旋转90度
	CodeRotation90 CodeRotation = "VB"
)

// CodeType 条码类型枚举
type CodeType string

const (
	// CODE128 CODE128条码
	CODE128 CodeType = "128"
	// CODE39 CODE39条码
	CODE39 CodeType = "39"
	// CODE93 CODE93条码
	CODE93 CodeType = "93"
	// CODABAR CODABAR条码
	CODABAR CodeType = "CODABAR"
	// EAN13 EAN13条码
	EAN13 CodeType = "EAN13"
	// EAN8 EAN8条码
	EAN8 CodeType = "EAN8"
	// UPCA UPCA条码
	UPCA CodeType = "UPCA"
	// UPCE UPCE条码
	UPCE CodeType = "UPCE"
	// I2OF5 is Interleaved 2 of 5, also exposed by the Dart protocol.
	I2OF5 CodeType = "I2OF5"
)

// String 返回条码类型字符串
func (c CodeType) String() string {
	return string(c)
}

// CorrectLevel 二维码纠错等级枚举
type CorrectLevel string

const (
	// CorrectLevelL L级纠错
	CorrectLevelL CorrectLevel = "L"
	// CorrectLevelM M级纠错
	CorrectLevelM CorrectLevel = "M"
	// CorrectLevelQ Q级纠错
	CorrectLevelQ CorrectLevel = "Q"
	// CorrectLevelH H级纠错
	CorrectLevelH CorrectLevel = "H"
)

// String 返回纠错等级字符串
func (c CorrectLevel) String() string {
	return string(c)
}

// LevelNum 返回纠错等级数字
func (c CorrectLevel) LevelNum() int {
	switch c {
	case CorrectLevelM:
		return 1
	case CorrectLevelQ:
		return 2
	case CorrectLevelH:
		return 3
	default:
		return 0
	}
}

// PrintMode 打印模式枚举
type PrintMode int

const (
	// PrintModeNormal 正常打印，不旋转
	PrintModeNormal PrintMode = iota
	// PrintModeHorizontal 整个页面顺时针旋转90°后，再打印
	PrintModeHorizontal
	// PrintModeMirror 整个页面顺时针旋转180°后，再打印
	PrintModeMirror
)

// String 返回打印模式对应的CPCL命令
func (p PrintMode) String() string {
	switch p {
	case PrintModeNormal:
		return "PRINT"
	case PrintModeHorizontal:
		return "ZVPRINT"
	case PrintModeMirror:
		return "POPRINT"
	default:
		return "PRINT"
	}
}
