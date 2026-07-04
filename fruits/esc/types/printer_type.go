package types

// ESCPrinter ESC打印机类型枚举
type ESCPrinter int

const (
	// Generic 通用ESC打印机
	Generic ESCPrinter = iota
)

// String 返回打印机类型字符串
func (p ESCPrinter) String() string {
	switch p {
	case Generic:
		return "GENERIC"
	default:
		return "UNKNOWN"
	}
}
