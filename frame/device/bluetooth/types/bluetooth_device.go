package types

// BluetoothDevice BLE设备信息
type BluetoothDevice struct {
	Name    string `json:"name"`    // 设备名称
	Address string `json:"address"` // MAC地址
	RSSI    int    `json:"rssi"`    // 信号强度
}

// CharacteristicInfo 特征信息
type CharacteristicInfo struct {
	UUID       string   `json:"uuid"`       // 特征UUID
	Properties []string `json:"properties"` // 特征属性列表 (READ, WRITE, NOTIFY等)
	CanWrite   bool     `json:"can_write"`  // 是否支持写入
	CanRead    bool     `json:"can_read"`   // 是否支持读取
	CanNotify  bool     `json:"can_notify"` // 是否支持通知
}

// ServiceInfo 服务信息
type ServiceInfo struct {
	UUID            string               `json:"uuid"`            // 服务UUID
	Characteristics []CharacteristicInfo `json:"characteristics"` // 特征列表
	WritableChars   []string             `json:"writable_chars"`  // 可写特征UUID列表
}

// ServiceScanResult 服务扫描结果
type ServiceScanResult struct {
	DeviceAddress    string        `json:"device_address"`    // 设备地址
	Services         []ServiceInfo `json:"services"`          // 服务列表
	TotalServices    int           `json:"total_services"`    // 总服务数
	WritableServices int           `json:"writable_services"` // 包含可写特征的服务数
}

// DeviceType 设备类型枚举 (保留兼容性，现在只支持BLE)
type DeviceType string

const (
	// DeviceTypeBLE 低功耗蓝牙 (默认且唯一支持的类型)
	DeviceTypeBLE DeviceType = "ble"
)

// UUID 常量定义
const (
	// ServiceUUID 默认服务UUID (原BLE服务UUID)
	ServiceUUID = "0000FF00-0000-1000-8000-00805f9b34fb"
	// CharacteristicWrite 写特征UUID
	CharacteristicWrite = "0000FF02-0000-1000-8000-00805f9b34fb"
	// CharacteristicRead 读特征UUID
	CharacteristicRead = "0000FF01-0000-1000-8000-00805f9b34fb"

	// 兼容性别名 (保持向后兼容)
	BLEServiceUUID         = ServiceUUID
	BLECharacteristicWrite = CharacteristicWrite
	BLECharacteristicRead  = CharacteristicRead
)
