package types

// TSPLPrinter TSPL打印机类型枚举
type TSPLPrinter int

const (
	// Generic 通用TSPL打印机
	Generic TSPLPrinter = iota
)

// String 返回打印机类型字符串
func (p TSPLPrinter) String() string {
	switch p {
	case Generic:
		return "GENERIC"
	default:
		return "UNKNOWN"
	}
}
