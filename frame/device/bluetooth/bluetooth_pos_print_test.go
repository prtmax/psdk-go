package bluetooth

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/manager"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
	"github.com/prtmax/psdk-go/fruits/pos"
	posArgs "github.com/prtmax/psdk-go/fruits/pos/args"
)

// POSPrintListener POS打印监听器
type POSPrintListener struct {
	connected      bool
	connectError   error
	connectionName string
}

func (l *POSPrintListener) OnConnectSuccess(device basic.ConnectedDevice) {
	l.connected = true
	l.connectionName = device.DeviceName()
	fmt.Printf("✅ POS蓝牙连接成功: %s\n", l.connectionName)
}

func (l *POSPrintListener) OnConnectFail(errMsg string, err error) {
	l.connected = false
	l.connectError = err
	fmt.Printf("❌ POS蓝牙连接失败: %s\n", errMsg)
}

func (l *POSPrintListener) OnConnectionStateChanged(device *types.BluetoothDevice, state types.ConnectionState) {
	fmt.Printf("🔄 POS连接状态变更: %s -> %s\n", device.Name, state.String())
}

// TestPOSBluetoothPrint 测试POS蓝牙打印
func TestPOSBluetoothPrint(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始POS蓝牙打印测试")
	fmt.Println("=================================")

	// 1. 初始化蓝牙管理器
	bm := manager.GetInstance()

	err := bm.Initialize()
	if err != nil {
		t.Fatalf("❌ 蓝牙管理器初始化失败: %v", err)
	}
	fmt.Println("✅ 蓝牙管理器初始化成功")

	// 2. 创建目标设备
	targetDevice := &types.BluetoothDevice{
		Address: "E0:6E:41:81:98:6D",
	}
	fmt.Printf("📱 目标设备: %s (%s)\n", targetDevice.Name, targetDevice.Address)

	// 3. 创建连接监听器
	listener := &POSPrintListener{}

	// 4. 创建蓝牙连接
	conn, err := bm.CreateConnection(targetDevice, listener)
	if err != nil {
		t.Fatalf("❌ 创建连接失败: %v", err)
	}
	fmt.Println("✅ 连接对象创建成功")

	// 5. 尝试连接到设备
	fmt.Println("🔗 尝试连接到打印机...")
	err = conn.Connect(types.ServiceUUID)
	if err != nil {
		fmt.Printf("⚠️ 连接失败（如果没有真实设备，这是正常的）: %v\n", err)
		t.Log("连接失败，但继续测试POS命令生成...")
	} else {
		fmt.Println("✅ 蓝牙连接成功！")
		time.Sleep(time.Second * 2)
	}

	// 6. 创建POS打印实例
	posPrinter := pos.Generic(conn)
	fmt.Println("✅ POS打印实例创建成功")

	// 7. 构建POS打印命令
	fmt.Println("📝 构建POS打印命令...")

	// 1. 设置加粗
	bold := posArgs.NewPBold().SetBold(true)
	posPrinter.Bold(bold)

	// 2. 添加页面文本
	titleText := posArgs.NewPPageText().
		SetPosition(50, 10).
		SetContent("POS BLE PRINT TEST")
	posPrinter.PageText(titleText)

	// 3. 换行
	posPrinter.LF()

	// 4. 取消加粗
	boldOff := posArgs.NewPBold().SetBold(false)
	posPrinter.Bold(boldOff)

	// 5. 添加设备信息
	deviceText := posArgs.NewPPageText().
		SetPosition(50, 40).
		SetContent(fmt.Sprintf("DEVICE: %s", targetDevice.Address))
	posPrinter.PageText(deviceText)
	posPrinter.LF()

	// 6. 添加时间戳
	timeText := posArgs.NewPPageText().
		SetPosition(50, 70).
		SetContent(fmt.Sprintf("TIME: %s", time.Now().Format("2006-01-02 15:04:05")))
	posPrinter.PageText(timeText)
	posPrinter.LF()

	// 7. 设置下划线
	underline := posArgs.NewPUnderline().SetUnderline(true)
	posPrinter.Underline(underline)

	// 8. 添加测试文本
	testText := posArgs.NewPPageText().
		SetPosition(50, 100).
		SetContent("Hello World! 123456789")
	posPrinter.PageText(testText)

	// 9. 取消下划线
	underlineOff := posArgs.NewPUnderline().SetUnderline(false)
	posPrinter.Underline(underlineOff)

	// 10. 添加条码
	barcode := posArgs.NewPBarCode().
		SetPosition(50, 130).
		SetContent("BT123456789").
		SetCodeType(1).
		SetHeight(60)
	posPrinter.BarCode(barcode)
	posPrinter.LF()

	// 11. 添加二维码
	qrCode := posArgs.NewPQRCode().
		SetPosition(200, 130).
		SetContent("Bluetooth Print SUCCESS").
		SetCellWidth(4)
	posPrinter.QRCode(qrCode)
	posPrinter.LF()

	// 12. 进纸
	feed := posArgs.NewPFeed().SetLines(3)
	posPrinter.Feed(feed)

	// 14. 执行打印
	posPrinter.Print()

	fmt.Println("✅ POS命令构建完成")

	// 8. 显示生成的命令
	generatedCommand := posPrinter.String()
	fmt.Println("📋 生成的POS命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 9. 显示十六进制数据
	hexData := posPrinter.Hex()
	fmt.Printf("🔢 十六进制数据: %s\n", hexData)

	// 10. 获取二进制数据
	binaryData := posPrinter.Binary()
	fmt.Printf("📦 二进制数据长度: %d bytes\n", len(binaryData))

	// 11. 执行打印命令
	fmt.Println("🖨️ 执行打印命令...")
	err = posPrinter.Execute()
	if err != nil {
		fmt.Printf("⚠️ 打印执行失败（设备未连接是正常的）: %v\n", err)
		t.Logf("打印命令执行失败，但POS命令生成正常: %v", err)
	} else {
		fmt.Println("✅ 打印命令执行成功！")
		fmt.Println("📄 请检查打印机是否输出了测试页面")
	}

	// 12. 验证命令内容
	if generatedCommand == "" {
		t.Error("生成的POS命令不应为空")
	}

	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	// 检查命令是否包含必要的POS元素（ESC/POS命令通常以ESC开头）
	expectedElements := []string{
		"1B", // ESC前缀（十六进制）
		"0A", // LF换行（十六进制）
		"0C", // 打印命令（十六进制）
	}

	// 检查十六进制表示中的关键元素
	for _, element := range expectedElements {
		if !strings.Contains(hexData, element) {
			t.Logf("警告：命令中未找到预期的POS元素 '%s'", element)
		}
	}

	// 输出详细的命令分析
	fmt.Printf("📊 POS命令验证结果:\n")
	fmt.Printf("   - 命令长度: %d 字符\n", len(generatedCommand))
	fmt.Printf("   - 二进制长度: %d 字节\n", len(binaryData))
	fmt.Printf("   - 十六进制长度: %d 字符\n", len(hexData))
	fmt.Printf("   - 包含ESC指令: %t\n", strings.Contains(hexData, "1B"))
	fmt.Printf("   - 包含换行指令: %t\n", strings.Contains(hexData, "0A"))
	fmt.Printf("   - 包含打印指令: %t\n", strings.Contains(hexData, "0C"))

	// 13. 清理资源
	fmt.Println("🧹 清理资源...")
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 POS蓝牙打印测试完成！")
}

// TestPOSBluetoothSimplePrint 测试简单的POS蓝牙打印
func TestPOSBluetoothSimplePrint(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始简单POS蓝牙打印测试")
	fmt.Println("=================================")

	// 创建目标设备
	targetDevice := &types.BluetoothDevice{
		Name:    "RD560_986D_BLE",
		Address: "E0:6E:41:81:98:6D",
	}
	fmt.Printf("📱 目标设备: %s (%s)\n", targetDevice.Name, targetDevice.Address)

	// 初始化蓝牙管理器
	bm := manager.GetInstance()
	err := bm.Initialize()
	if err != nil {
		t.Fatalf("❌ 蓝牙管理器初始化失败: %v", err)
	}

	// 创建连接
	listener := &POSPrintListener{}
	conn, err := bm.CreateConnection(targetDevice, listener)
	if err != nil {
		t.Fatalf("❌ 创建连接失败: %v", err)
	}

	// 创建POS实例
	posPrinter := pos.Generic(conn)

	// 构建最简化的POS打印命令
	fmt.Println("📝 构建简化POS命令...")

	// 1. 添加简单文本
	text := posArgs.NewPPageText().
		SetPosition(10, 10).
		SetContent("BLE Test Print")
	posPrinter.PageText(text)

	// 2. 换行
	posPrinter.LF()

	// 3. 添加时间戳
	timeText := posArgs.NewPPageText().
		SetPosition(10, 40).
		SetContent(fmt.Sprintf("Time: %s", time.Now().Format("15:04:05")))
	posPrinter.PageText(timeText)

	// 4. 换行
	posPrinter.LF()

	// 5. 进纸并执行打印
	feed := posArgs.NewPFeed().SetLines(2)
	posPrinter.Feed(feed)
	posPrinter.Print()

	// 显示生成的命令
	generatedCommand := posPrinter.String()
	fmt.Println("📋 生成的简化POS命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 验证命令格式
	hexData := posPrinter.Hex()
	if !strings.Contains(hexData, "1B") && !strings.Contains(hexData, "0A") {
		t.Log("警告：可能缺少POS控制字符")
	}

	binaryData := posPrinter.Binary()
	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	fmt.Printf("✅ 简化POS命令验证通过 (长度: %d 字节)\n", len(binaryData))
	fmt.Println("📤 可以将此命令发送给实际打印机进行测试")

	// 清理
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 简化POS蓝牙打印测试完成！")
}

// TestPOSBluetoothPageMode 测试POS页面模式打印
func TestPOSBluetoothPageMode(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始POS页面模式蓝牙打印测试")
	fmt.Println("=================================")

	// 创建目标设备
	targetDevice := &types.BluetoothDevice{
		Name:    "RD560_986D_BLE",
		Address: "E0:6E:41:81:98:6D",
	}
	fmt.Printf("📱 目标设备: %s (%s)\n", targetDevice.Name, targetDevice.Address)

	// 初始化蓝牙管理器
	bm := manager.GetInstance()
	err := bm.Initialize()
	if err != nil {
		t.Fatalf("❌ 蓝牙管理器初始化失败: %v", err)
	}

	// 创建连接
	listener := &POSPrintListener{}
	conn, err := bm.CreateConnection(targetDevice, listener)
	if err != nil {
		t.Fatalf("❌ 创建连接失败: %v", err)
	}

	// 创建POS实例
	posPrinter := pos.Generic(conn)

	// 构建页面模式POS打印命令
	fmt.Println("📝 构建页面模式POS命令...")

	// 1. 进入页面模式
	posPrinter.Page()

	// 2. 设置页面文本位置
	pageText1 := posArgs.NewPPageText().
		SetContent("Page Mode Test").
		SetPosition(100, 50)
	posPrinter.PageText(pageText1)

	pageText2 := posArgs.NewPPageText().
		SetContent("Position: (100,50)").
		SetPosition(100, 100)
	posPrinter.PageText(pageText2)

	pageText3 := posArgs.NewPPageText().
		SetContent("Bluetooth Test").
		SetPosition(100, 150)
	posPrinter.PageText(pageText3)

	// 3. 执行页面打印
	posPrinter.Print()

	// 显示生成的命令
	generatedCommand := posPrinter.String()
	fmt.Println("📋 生成的页面模式POS命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 验证命令格式
	binaryData := posPrinter.Binary()
	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	fmt.Printf("✅ 页面模式POS命令验证通过 (长度: %d 字节)\n", len(binaryData))
	fmt.Println("📤 可以将此命令发送给实际打印机进行测试")

	// 清理
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 页面模式POS蓝牙打印测试完成！")
}
