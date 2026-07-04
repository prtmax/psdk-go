package types

// WriteReporter 写入操作结果报告
type WriteReporter struct {
	BytesWritten int    `json:"bytes_written"` // 实际写入的字节数
	Success      bool   `json:"success"`       // 是否成功
	Error        string `json:"error"`         // 错误信息
}
