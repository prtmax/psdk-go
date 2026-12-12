package args

import "github.com/prtmax/psdk-go/frame/father/command"

// WSetSSID WiFi设置SSID参数
type WSetSSID struct {
	BaseWIFIArg
	Name     string // WiFi名称
	Password string // WiFi密码
}

// NewWSetSSID 创建新的WiFi设置SSID参数
func NewWSetSSID() *WSetSSID {
	return &WSetSSID{}
}

// SetName 设置WiFi名称
func (w *WSetSSID) SetName(name string) *WSetSSID {
	w.Name = name
	return w
}

// SetPassword 设置WiFi密码
func (w *WSetSSID) SetPassword(password string) *WSetSSID {
	w.Password = password
	return w
}

// Header 获取命令头
func (w *WSetSSID) Header() string {
	return "BLUETOOTH SETSSID"
}

// Clause 生成命令子句
func (w *WSetSSID) Clause() *command.Clause {
	cmd := w.Header() + "," + w.Name
	if w.Password != "" {
		cmd += "," + w.Password
	}
	return command.TextClause(cmd)
}

// WGetSSID WiFi获取SSID参数
type WGetSSID struct {
	BaseWIFIArg
}

// NewWGetSSID 创建新的WiFi获取SSID参数
func NewWGetSSID() *WGetSSID {
	return &WGetSSID{}
}

// Header 获取命令头
func (w *WGetSSID) Header() string {
	return "BLUETOOTH GETSSID"
}

// Clause 生成命令子句
func (w *WGetSSID) Clause() *command.Clause {
	return command.TextClause(w.Header())
}

// WGetPassword WiFi获取密码参数
type WGetPassword struct {
	BaseWIFIArg
}

// NewWGetPassword 创建新的WiFi获取密码参数
func NewWGetPassword() *WGetPassword {
	return &WGetPassword{}
}

// Header 获取命令头
func (w *WGetPassword) Header() string {
	return "BLUETOOTH GETPASSWORD"
}

// Clause 生成命令子句
func (w *WGetPassword) Clause() *command.Clause {
	return command.TextClause(w.Header())
}

// WState WiFi状态查询参数
type WState struct {
	BaseWIFIArg
}

// NewWState 创建新的WiFi状态查询参数
func NewWState() *WState {
	return &WState{}
}

// Header 获取命令头
func (w *WState) Header() string {
	return "BLUETOOTH GETLINKSTATE"
}

// Clause 生成命令子句
func (w *WState) Clause() *command.Clause {
	return command.TextClause(w.Header())
}
