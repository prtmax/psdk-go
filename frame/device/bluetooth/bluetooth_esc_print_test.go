package bluetooth

import (
	"fmt"
	"testing"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/manager"
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
	"github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/fruits/esc"
)

// ESCPrintListener ESC打印监听器
type ESCPrintListener struct {
	connected      bool
	connectError   error
	connectionName string
}

func (l *ESCPrintListener) OnConnectSuccess(device basic.ConnectedDevice) {
	l.connected = true
	l.connectionName = device.DeviceName()
	fmt.Printf("✅ ESC蓝牙连接成功: %s\n", l.connectionName)
}

func (l *ESCPrintListener) OnConnectFail(errMsg string, err error) {
	l.connected = false
	l.connectError = err
	fmt.Printf("❌ ESC蓝牙连接失败: %s\n", errMsg)
}

func (l *ESCPrintListener) OnConnectionStateChanged(device *types.BluetoothDevice, state types.ConnectionState) {
	fmt.Printf("🔄 ESC连接状态变更: %s -> %s\n", device.Name, state.String())
}

// TestESCBluetoothPrint 测试ESC蓝牙打印
func TestESCBluetoothPrint(t *testing.T) {
	requireBluetoothHardware(t)

	fmt.Println("🚀 开始ESC蓝牙打印测试")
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
		Address: "DC:0D:30:A6:40:33",
	}
	fmt.Printf("📱 目标设备: %s (%s)\n", targetDevice.Name, targetDevice.Address)

	// 3. 创建连接监听器
	listener := &ESCPrintListener{}

	// 4. 创建蓝牙连接
	conn, err := bm.CreateConnection(targetDevice, listener)
	if err != nil {
		t.Fatalf("❌ 创建连接失败: %v", err)
	}
	fmt.Println("✅ 连接对象创建成功")

	// 5. 尝试连接到设备
	fmt.Println("🔗 尝试连接到打印机...")
	err = conn.Connect("e7810a71-73ae-499d-8c15-faa9aef0c3f2")
	if err != nil {
		fmt.Printf("⚠️ 连接失败（如果没有真实设备，这是正常的）: %+v\n", err)
		t.Log("连接失败，但继续测试ESC命令生成...")
	} else {
		fmt.Println("✅ 蓝牙连接成功！")
		time.Sleep(time.Second * 2)
	}

	// 6. 创建ESC打印实例
	escPrinter := esc.Generic(conn)
	fmt.Println("✅ ESC打印实例创建成功")

	// 7. 构建简单ESC打印命令
	fmt.Println("📝 构建简单ESC打印命令...")
	escPrinter.Raw(args.RawText("PRINT", false))
	escPrinter.LineDot(100) //
	escPrinter.Raw(args.RawText("PRINT1", false))
	escPrinter.LineDot(100) //
	escPrinter.Raw(args.RawText("PRINT2", false))
	// 5. 最后进纸并切纸
	fmt.Println("  - 添加切纸命令")
	escPrinter.LineDot(100) // 进纸为切纸做准备
	escPrinter.Cut()        // 切纸

	fmt.Println("✅ ESC命令构建完成")

	// 9. 显示十六进制数据
	hexData := escPrinter.Hex()
	fmt.Printf("🔢 十六进制数据: %s\n", hexData)

	// 10. 获取二进制数据
	binaryData := escPrinter.Binary()
	fmt.Printf("📦 二进制数据长度: %d bytes\n", len(binaryData))

	// 11. 执行打印命令
	fmt.Println("🖨️ 执行打印命令...")
	err = escPrinter.Execute()
	if err != nil {
		fmt.Printf("⚠️ 打印执行失败（设备未连接是正常的）: %v\n", err)
		t.Logf("打印命令执行失败，但ESC命令生成正常: %v", err)
	} else {
		fmt.Println("✅ 打印命令执行成功！")
		fmt.Println("📄 请检查打印机是否输出了测试图形")
	}

	if len(binaryData) == 0 {
		t.Error("二进制数据不应为空")
	}

	// 输出详细的命令分析
	fmt.Printf("📊 ESC命令验证结果:\n")
	fmt.Printf("   - 二进制长度: %d 字节\n", len(binaryData))
	fmt.Printf("   - 十六进制长度: %d 字符\n", len(hexData))

	// 13. 清理资源
	fmt.Println("🧹 清理资源...")
	err = conn.Release()
	if err != nil {
		t.Errorf("释放连接失败: %v", err)
	}

	fmt.Println("🎉 ESC蓝牙打印测试完成！")
}
