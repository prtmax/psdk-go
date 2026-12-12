package wifi

import (
	"fmt"
	"io"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	fatherArgs "github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/command"
	wifiArgs "github.com/prtmax/psdk-go/fruits/wifi/args"
	"github.com/prtmax/psdk-go/fruits/wifi/types"
)

// BasicWIFI WiFi基础实现
type BasicWIFI struct {
	connectedDevice basic.ConnectedDevice
	printer         types.WIFIPrinter
	commander       *command.Commander
	version         string
	author          string
	variables       map[string]string
}

// NewBasicWIFI 创建新的基础WiFi实例
func NewBasicWIFI(device basic.ConnectedDevice, printer types.WIFIPrinter) *BasicWIFI {
	if device == nil {
		panic("connectedDevice is required")
	}

	return &BasicWIFI{
		connectedDevice: device,
		printer:         printer,
		commander:       command.MakeCommander(),
		version:         "1.0.0",
		author:          "PSDK Go Team",
		variables:       make(map[string]string),
	}
}

// Version 获取SDK版本
func (b *BasicWIFI) Version() string {
	return b.version
}

// Author 获取SDK作者
func (b *BasicWIFI) Author() string {
	return b.author
}

// Variable 设置变量
func (b *BasicWIFI) Variable(name string, value string) *BasicWIFI {
	b.variables[name] = value
	b.commander.Variable(name, value)
	return b
}

// Raw 添加原始命令
func (b *BasicWIFI) Raw(raw *fatherArgs.Raw) *BasicWIFI {
	b.commander.PushRaw(raw)
	return b
}

// Commander 获取命令构建器
func (b *BasicWIFI) Commander() *command.Commander {
	return b.commander
}

// Command 获取当前命令
func (b *BasicWIFI) Command() command.Command {
	return b.commander.Command()
}

// ConnectedDevice 获取连接设备
func (b *BasicWIFI) ConnectedDevice() basic.ConnectedDevice {
	return b.connectedDevice
}

// Write 写入数据
func (b *BasicWIFI) Write(data []byte) error {
	report, err := b.connectedDevice.Write(data)
	if err != nil {
		return err
	}
	if report.BytesWritten != len(data) {
		return io.ErrShortWrite
	}
	if !report.Success {
		return fmt.Errorf("Wi-Fi command write failed")
	}
	return nil
}

// Read 读取数据
func (b *BasicWIFI) Read() ([]byte, error) {
	return b.connectedDevice.Read()
}

// Clear 清空命令
func (b *BasicWIFI) Clear() *BasicWIFI {
	b.commander.Clear()
	return b
}

// SetSSID 设置WiFi名称密码
func (b *BasicWIFI) SetSSID(setSSID *wifiArgs.WSetSSID) *BasicWIFI {
	clause := setSSID.Clause()
	b.commander.PushText(clause.String())
	return b
}

// GetSSID 获取WiFi名称
func (b *BasicWIFI) GetSSID() *BasicWIFI {
	getSSID := wifiArgs.NewWGetSSID()
	clause := getSSID.Clause()
	b.commander.PushText(clause.String())
	return b
}

// GetPassword 获取WiFi密码
func (b *BasicWIFI) GetPassword() *BasicWIFI {
	getPassword := wifiArgs.NewWGetPassword()
	clause := getPassword.Clause()
	b.commander.PushText(clause.String())
	return b
}

// State 查询WiFi状态
func (b *BasicWIFI) State() *BasicWIFI {
	state := wifiArgs.NewWState()
	clause := state.Clause()
	b.commander.PushText(clause.String())
	return b
}

// Execute 执行当前命令
func (b *BasicWIFI) Execute() error {
	cmd := b.Command()
	data := cmd.Binary()
	return b.Write(data)
}

// GetPrinter 获取打印机类型
func (b *BasicWIFI) GetPrinter() types.WIFIPrinter {
	return b.printer
}

// IsConnected 检查设备是否连接
func (b *BasicWIFI) IsConnected() bool {
	return b.connectedDevice.ConnectionState() == "CONNECTED"
}

// String 返回当前命令的字符串表示
func (b *BasicWIFI) String() string {
	return b.commander.String()
}

// Hex 返回当前命令的十六进制表示
func (b *BasicWIFI) Hex() string {
	cmd := b.Command()
	return cmd.Hex()
}

// Binary 返回当前命令的二进制数据
func (b *BasicWIFI) Binary() []byte {
	cmd := b.Command()
	return cmd.Binary()
}

// safeCheck 安全检查
func (b *BasicWIFI) safeCheck() error {
	if !b.IsConnected() {
		return fmt.Errorf("device is not connected")
	}
	return nil
}
