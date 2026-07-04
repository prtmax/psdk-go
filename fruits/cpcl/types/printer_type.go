package types

// CPCLPrinter CPCL打印机类型枚举
type CPCLPrinter int

const (
	// Generic 通用CPCL打印机
	Generic CPCLPrinter = iota
	// QR365Compress QR365压缩模式
	QR365Compress
	// QR386Bitmap QR386位图模式
	QR386Bitmap
)

// String 返回打印机类型字符串
func (p CPCLPrinter) String() string {
	switch p {
	case Generic:
		return "GENERIC"
	case QR365Compress:
		return "QR365_COMPRESS"
	case QR386Bitmap:
		return "QR386_BITMAP"
	default:
		return "UNKNOWN"
	}
}
