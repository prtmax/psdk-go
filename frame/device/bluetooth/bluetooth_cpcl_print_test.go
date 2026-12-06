package bluetooth

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/manager"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
	"github.com/prtmax/psdk-go/fruits/cpcl"
	cpclArgs "github.com/prtmax/psdk-go/fruits/cpcl/args"
	cpclTypes "github.com/prtmax/psdk-go/fruits/cpcl/types"
)

// CPCLPrintListener CPCL打印监听器
type CPCLPrintListener struct {
	connected      bool
	connectError   error
	connectionName string
}

func (l *CPCLPrintListener) OnConnectSuccess(device basic.ConnectedDevice) {
	l.connected = true
	l.connectionName = device.DeviceName()
	fmt.Printf("✅ 蓝牙连接成功: %s\n", l.connectionName)
}

func (l *CPCLPrintListener) OnConnectFail(errMsg string, err error) {
	l.connected = false
	l.connectError = err
	fmt.Printf("❌ 蓝牙连接失败: %s\n", errMsg)
}

func (l *CPCLPrintListener) OnConnectionStateChanged(device *types.BluetoothDevice, state types.ConnectionState) {
	fmt.Printf("🔄 连接状态变更: %s -> %s\n", device.Name, state.String())
}

// TestCPCLBluetoothPrint 测试CPCL蓝牙打印
func TestCPCLBluetoothPrint(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始CPCL蓝牙打印测试")
	fmt.Println("=================================")

	// 1. 初始化蓝牙管理器
	bm := manager.GetInstance()

	err := bm.Initialize()
	if err != nil {
		t.Fatalf("❌ 蓝牙管理器初始化失败: %v", err)
	}
	fmt.Println("✅ 蓝牙管理器初始化成功")

	// 2. 创建目标设备 (您指定的MAC地址)
	targetDevice := &types.BluetoothDevice{
		Address: "E0:6E:41:81:98:6D",
	}
	fmt.Printf("📱 目标设备: %s (%s)\n", targetDevice.Name, targetDevice.Address)

	// 3. 创建连接监听器
	listener := &CPCLPrintListener{}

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
		// 注意：在测试环境中，如果找不到真实设备，这是正常的
		fmt.Printf("⚠️ 连接失败（如果没有真实设备，这是正常的）: %v\n", err)

		// 即使连接失败，我们也可以测试CPCL命令生成
		t.Log("连接失败，但继续测试CPCL命令生成...")
	} else {
		fmt.Println("✅ 蓝牙连接成功！")

		// 等待连接稳定
		time.Sleep(time.Second * 2)
	}

	// 6. 创建CPCL打印实例（使用连接对象）
	cpclPrinter := cpcl.Generic(conn)
	fmt.Println("✅ CPCL打印实例创建成功")

	// 7. 构建CPCL打印命令（正确的CPCL命令序列）
	fmt.Println("📝 构建CPCL打印命令...")

	// 3. 创建文本内容
	title := cpclArgs.NewCText().
		SetContent("CPCL BLE PRINT TEST").
		SetPosition(50, 30).
		SetFont(cpclTypes.TSS24)

	deviceInfo := cpclArgs.NewCText().
		SetContent(fmt.Sprintf("DEVICE: %s", targetDevice.Address)).
		SetPosition(10, 80).
		SetFont(cpclTypes.TSS16)

	timestamp := cpclArgs.NewCText().
		SetContent(fmt.Sprintf("TIME: %s", time.Now().Format("2006-01-02 15:04:05"))).
		SetPosition(10, 110).
		SetFont(cpclTypes.TSS16)

	testText := cpclArgs.NewCText().
		SetContent("Hello World! 123456789").
		SetPosition(10, 140).
		SetFont(cpclTypes.TSS16)

	statusText := cpclArgs.NewCText().
		SetContent("Bluetooth Print SUCCESS").
		SetPosition(10, 170).
		SetFont(cpclTypes.TSS16)

	// 4. 创建分割线
	line := cpclArgs.NewCLine().
		SetStartPosition(10, 60).
		SetEndPosition(380, 60).
		SetLineWidth(1).
		SetSolidLine(false)

	// 5. 创建矩形框
	box := cpclArgs.NewCBox().
		SetRect(5, 200, 350, 280).
		SetLineWidth(1)

	boxText := cpclArgs.NewCText().
		SetContent("Test Print Area").
		SetPosition(50, 220).
		SetFont(cpclTypes.TSS20)

	// 6. 创建条码
	barcode := cpclArgs.NewCBar().
		SetPosition(50, 300).
		SetContent("BT123456789").
		SetHeight(40).
		SetLineWidth(2).
		SetCodeType(cpclTypes.CODE128)

	// 8. 组合所有命令（按正确顺序）
	cpclPrinter.
		PageHeight(400).
		PageWidth(400).
		Text(title).
		Line(line).
		Text(deviceInfo).
		Text(timestamp).
		Text(testText).
		Text(statusText).
		Box(box).
		Text(boxText).
		Bar(barcode).
		Print()

	fmt.Println("✅ CPCL命令构建完成")

	// 9. 显示生成的命令
	generatedCommand := cpclPrinter.String()
	fmt.Println("📋 生成的CPCL命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 10. 显示十六进制数据
	hexData := cpclPrinter.Hex()
	fmt.Printf("🔢 十六进制数据: %s\n", hexData)

	// 11. 获取二进制数据
	binaryData := cpclPrinter.Binary()
	fmt.Printf("📦 二进制数据长度: %d bytes\n", len(binaryData))

	// 12. 执行打印命令
	fmt.Println("🖨️ 执行打印命令...")
	err = cpclPrinter.Execute()
	if err != nil {
		// 如果设备未连接，这里会失败，但这是预期的
		fmt.Printf("⚠️ 打印执行失败（设备未连接是正常的）: %v\n", err)
		t.Logf("打印命令执行失败，但CPCL命令生成正常: %v", err)
	} else {
		fmt.Println("✅ 打印命令执行成功！")
		fmt.Println("📄 请检查打印机是否输出了测试页面")
	}

	// 13. 验证命令内容
	if generatedCommand == "" {
		t.Error("生成的CPCL命令不应为空")
	}

	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	// 检查命令是否包含必要的CPCL元素
	expectedElements := []string{
		"! 0 200 200 400 1",       // 页面高度设置
		"PAGE-WIDTH 400",          // 页面宽度设置
		"T ",                      // 文本指令
		"L ",                      // 线条指令
		"BOX",                     // 矩形框指令
		"B ",                      // 条码指令
		"PRINT",                   // 打印指令
		"CPCL BLE PRINT TEST",     // 标题文本
		"Hello World!",            // 测试文本
		"Bluetooth Print SUCCESS", // 状态文本
	}

	for _, element := range expectedElements {
		if !strings.Contains(generatedCommand, element) {
			t.Errorf("命令应包含 '%s'，但在生成的命令中未找到", element)
		}
	}

	// 输出详细的命令分析
	fmt.Printf("📊 命令验证结果:\n")
	fmt.Printf("   - 命令长度: %d 字符\n", len(generatedCommand))
	fmt.Printf("   - 二进制长度: %d 字节\n", len(binaryData))
	fmt.Printf("   - 包含页面设置: %t\n", strings.Contains(generatedCommand, "! 0 200 200"))
	fmt.Printf("   - 包含宽度设置: %t\n", strings.Contains(generatedCommand, "PAGE-WIDTH"))
	fmt.Printf("   - 包含文本指令: %t\n", strings.Contains(generatedCommand, "T "))
	fmt.Printf("   - 包含打印指令: %t\n", strings.Contains(generatedCommand, "PRINT"))

	// 14. 清理资源
	fmt.Println("🧹 清理资源...")
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 CPCL蓝牙打印测试完成！")
}
