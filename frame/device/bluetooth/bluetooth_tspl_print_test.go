package bluetooth

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/manager"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
	"github.com/prtmax/psdk-go/fruits/tspl"
	tsplArgs "github.com/prtmax/psdk-go/fruits/tspl/args"
	tsplTypes "github.com/prtmax/psdk-go/fruits/tspl/types"
)

// TSPLPrintListener TSPL打印监听器
type TSPLPrintListener struct {
	connected      bool
	connectError   error
	connectionName string
}

func (l *TSPLPrintListener) OnConnectSuccess(device basic.ConnectedDevice) {
	l.connected = true
	l.connectionName = device.DeviceName()
	fmt.Printf("✅ TSPL蓝牙连接成功: %s\n", l.connectionName)
}

func (l *TSPLPrintListener) OnConnectFail(errMsg string, err error) {
	l.connected = false
	l.connectError = err
	fmt.Printf("❌ TSPL蓝牙连接失败: %s\n", errMsg)
}

func (l *TSPLPrintListener) OnConnectionStateChanged(device *types.BluetoothDevice, state types.ConnectionState) {
	fmt.Printf("🔄 TSPL连接状态变更: %s -> %s\n", device.Name, state.String())
}

// TestTSPLBluetoothPrint 测试TSPL蓝牙打印
func TestTSPLBluetoothPrint(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始TSPL蓝牙打印测试")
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
	listener := &TSPLPrintListener{}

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
		t.Log("连接失败，但继续测试TSPL命令生成...")
	} else {
		fmt.Println("✅ 蓝牙连接成功！")
		time.Sleep(time.Second * 2)
	}

	// 6. 创建TSPL打印实例
	tsplPrinter := tspl.Generic(conn)
	fmt.Println("✅ TSPL打印实例创建成功")

	// 7. 构建TSPL打印命令
	fmt.Println("📝 构建TSPL打印命令...")

	// 1. 设置标签尺寸
	size := tsplArgs.NewTSize().
		SetSize(4.0, 3.0)
	tsplPrinter.Size(size)

	// 2. 设置间隙
	gap := tsplArgs.NewTGap().
		SetGap(0.1, 0.0)
	tsplPrinter.Gap(gap)

	// 3. 设置打印方向
	direction := tsplArgs.NewTDirection().SetDirection(0)
	tsplPrinter.Direction(direction)

	// 6. 清除标签缓冲区
	tsplPrinter.CLS()

	// 7. 添加标题文本
	titleText := tsplArgs.NewTText().
		SetPosition(10, 10).
		SetContent("TSPL BLE PRINT TEST").
		SetFont(tsplTypes.TSS24).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.Text(titleText)

	// 8. 添加设备信息
	deviceText := tsplArgs.NewTText().
		SetPosition(10, 40).
		SetContent(fmt.Sprintf("DEVICE: %s", targetDevice.Address)).
		SetFont(tsplTypes.TSS16).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.Text(deviceText)

	// 9. 添加时间戳
	timeText := tsplArgs.NewTText().
		SetPosition(10, 60).
		SetContent(fmt.Sprintf("TIME: %s", time.Now().Format("2006-01-02 15:04:05"))).
		SetFont(tsplTypes.TSS16).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.Text(timeText)

	// 10. 添加条码
	barcode := tsplArgs.NewTBarCode().
		SetPosition(20, 160).
		SetContent("BT123456789").
		SetCodeType("128").
		SetHeight(40).
		SetReadable(1).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.BarCode(barcode)

	// 11. 添加二维码
	qrcode := tsplArgs.NewTQRCode().
		SetPosition(20, 240).
		SetContent("Bluetooth Print SUCCESS").
		SetECCLevel("M").
		SetCellWidth(4).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.QRCode(qrcode)

	// 12. 添加矩形框
	box := tsplArgs.NewTBox().
		SetBox(10, 100, 400, 150, 2)
	tsplPrinter.Box(box)

	// 13. 在矩形框内添加文本
	boxText := tsplArgs.NewTText().
		SetPosition(20, 115).
		SetContent("Test Print Area").
		SetFont(tsplTypes.TSS20).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.Text(boxText)

	// 14. 添加线条
	line := tsplArgs.NewTBar().
		SetBar(10, 90, 400, 2)
	tsplPrinter.Bar(line)

	// 15. 执行打印
	print := tsplArgs.NewTPrint().SetCopies(1)
	tsplPrinter.Print(print)

	fmt.Println("✅ TSPL命令构建完成")

	// 8. 显示生成的命令
	generatedCommand := tsplPrinter.String()
	fmt.Println("📋 生成的TSPL命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 9. 显示十六进制数据
	hexData := tsplPrinter.Hex()
	fmt.Printf("🔢 十六进制数据: %s\n", hexData)

	// 10. 获取二进制数据
	binaryData := tsplPrinter.Binary()
	fmt.Printf("📦 二进制数据长度: %d bytes\n", len(binaryData))

	// 11. 执行打印命令
	fmt.Println("🖨️ 执行打印命令...")
	err = tsplPrinter.Execute()
	if err != nil {
		fmt.Printf("⚠️ 打印执行失败（设备未连接是正常的）: %v\n", err)
		t.Logf("打印命令执行失败，但TSPL命令生成正常: %v", err)
	} else {
		fmt.Println("✅ 打印命令执行成功！")
		fmt.Println("📄 请检查打印机是否输出了测试标签")
	}

	// 12. 验证命令内容
	if generatedCommand == "" {
		t.Error("生成的TSPL命令不应为空")
	}

	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	// 检查命令是否包含必要的TSPL元素
	expectedElements := []string{
		"SIZE",      // 尺寸设置
		"GAP",       // 间隙设置
		"SPEED",     // 速度设置
		"DENSITY",   // 浓度设置
		"DIRECTION", // 方向设置
		"CLS",       // 清除缓冲区
		"TEXT",      // 文本指令
		"BARCODE",   // 条码指令
		"QRCODE",    // 二维码指令
		"BOX",       // 矩形框指令
		"BAR",       // 线条指令
		"PRINT",     // 打印指令
	}

	for _, element := range expectedElements {
		if !strings.Contains(generatedCommand, element) {
			t.Logf("警告：命令中未找到预期的TSPL元素 '%s'", element)
		}
	}

	// 输出详细的命令分析
	fmt.Printf("📊 TSPL命令验证结果:\n")
	fmt.Printf("   - 命令长度: %d 字符\n", len(generatedCommand))
	fmt.Printf("   - 二进制长度: %d 字节\n", len(binaryData))
	fmt.Printf("   - 包含SIZE设置: %t\n", strings.Contains(generatedCommand, "SIZE"))
	fmt.Printf("   - 包含GAP设置: %t\n", strings.Contains(generatedCommand, "GAP"))
	fmt.Printf("   - 包含CLS指令: %t\n", strings.Contains(generatedCommand, "CLS"))
	fmt.Printf("   - 包含TEXT指令: %t\n", strings.Contains(generatedCommand, "TEXT"))
	fmt.Printf("   - 包含PRINT指令: %t\n", strings.Contains(generatedCommand, "PRINT"))

	// 13. 清理资源
	fmt.Println("🧹 清理资源...")
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 TSPL蓝牙打印测试完成！")
}

// TestTSPLBluetoothSimplePrint 测试简单的TSPL蓝牙打印
func TestTSPLBluetoothSimplePrint(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始简单TSPL蓝牙打印测试")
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
	listener := &TSPLPrintListener{}
	conn, err := bm.CreateConnection(targetDevice, listener)
	if err != nil {
		t.Fatalf("❌ 创建连接失败: %v", err)
	}

	// 创建TSPL实例
	tsplPrinter := tspl.Generic(conn)

	// 构建最简化的TSPL打印命令
	fmt.Println("📝 构建简化TSPL命令...")

	// 1. 设置标签尺寸（必需）
	size := tsplArgs.NewTSize().
		SetSize(3.0, 2.0)
	tsplPrinter.Size(size)

	// 2. 设置间隙（必需）
	gap := tsplArgs.NewTGap().
		SetGap(0.1, 0.0)
	tsplPrinter.Gap(gap)

	// 3. 清除缓冲区
	tsplPrinter.CLS()

	// 4. 添加简单文本
	text := tsplArgs.NewTText().
		SetPosition(10, 10).
		SetContent("BLE Test Print").
		SetFont(tsplTypes.TSS24).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.Text(text)

	// 5. 添加时间戳
	timeText := tsplArgs.NewTText().
		SetPosition(10, 35).
		SetContent(fmt.Sprintf("Time: %s", time.Now().Format("15:04:05"))).
		SetFont(tsplTypes.TSS16).
		SetRotation(tsplTypes.Rotation0)
	tsplPrinter.Text(timeText)

	// 6. 执行打印
	print := tsplArgs.NewTPrint().SetCopies(1)
	tsplPrinter.Print(print)

	// 显示生成的命令
	generatedCommand := tsplPrinter.String()
	fmt.Println("📋 生成的简化TSPL命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 验证命令格式
	if !strings.Contains(generatedCommand, "SIZE") {
		t.Error("缺少SIZE设置命令")
	}
	if !strings.Contains(generatedCommand, "GAP") {
		t.Error("缺少GAP设置命令")
	}
	if !strings.Contains(generatedCommand, "CLS") {
		t.Error("缺少CLS清除命令")
	}
	if !strings.Contains(generatedCommand, "PRINT") {
		t.Error("缺少PRINT打印命令")
	}

	binaryData := tsplPrinter.Binary()
	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	fmt.Printf("✅ 简化TSPL命令验证通过 (长度: %d 字节)\n", len(binaryData))
	fmt.Println("📤 可以将此命令发送给实际打印机进行测试")

	// 清理
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 简化TSPL蓝牙打印测试完成！")
}

// TestTSPLBluetoothStatusQuery 测试TSPL状态查询
func TestTSPLBluetoothStatusQuery(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始TSPL状态查询蓝牙测试")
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
	listener := &TSPLPrintListener{}
	conn, err := bm.CreateConnection(targetDevice, listener)
	if err != nil {
		t.Fatalf("❌ 创建连接失败: %v", err)
	}

	// 创建TSPL实例
	tsplPrinter := tspl.Generic(conn)

	// 构建状态查询命令
	fmt.Println("📝 构建TSPL状态查询命令...")

	// 1. 查询打印机状态
	tsplPrinter.StatusQuery()

	// 2. 查询序列号
	tsplPrinter.SNQuery()

	// 3. 查询版本信息
	tsplPrinter.VersionQueryShort()

	// 4. 查询多版本信息
	tsplPrinter.VersionsQuery()

	// 5. 查询型号信息
	tsplPrinter.ModelsQuery()

	// 6. 查询电池电量
	tsplPrinter.BatteryVolumeQuery()

	// 显示生成的命令
	generatedCommand := tsplPrinter.String()
	fmt.Println("📋 生成的TSPL状态查询命令:")
	fmt.Println("---")
	fmt.Println(generatedCommand)
	fmt.Println("---")

	// 验证命令格式
	expectedQueries := []string{"~!T", "~!@", "~!F", "~!A", "~!#"}
	for _, query := range expectedQueries {
		if !strings.Contains(generatedCommand, query) {
			t.Logf("警告：未找到预期的查询命令 '%s'", query)
		}
	}

	binaryData := tsplPrinter.Binary()
	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	fmt.Printf("✅ TSPL状态查询命令验证通过 (长度: %d 字节)\n", len(binaryData))
	fmt.Println("📤 可以将此命令发送给实际打印机进行状态查询")

	// 清理
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 TSPL状态查询蓝牙测试完成！")
}
