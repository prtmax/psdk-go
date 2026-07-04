package types

// ConnectionState 连接状态枚举
type ConnectionState int

const (
	// StateDisconnected 未连接
	StateDisconnected ConnectionState = 0
	// StateConnecting 连接中
	StateConnecting ConnectionState = 1
	// StatePairing 配对中
	StatePairing ConnectionState = 2
	// StatePaired 已配对
	StatePaired ConnectionState = 3
	// StateConnected 已连接
	StateConnected ConnectionState = 4
	// StateReleased 连接已释放
	StateReleased ConnectionState = 5
)

// String 返回状态字符串描述
func (s ConnectionState) String() string {
	switch s {
	case StateDisconnected:
		return "DISCONNECTED"
	case StateConnecting:
		return "CONNECTING"
	case StatePairing:
		return "PAIRING"
	case StatePaired:
		return "PAIRED"
	case StateConnected:
		return "CONNECTED"
	case StateReleased:
		return "RELEASED"
	default:
		return "UNKNOWN"
	}
}
