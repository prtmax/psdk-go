package manager

// Bluetooth Core Specification, Vol 3, Part G, characteristic properties.
const (
	propBroadcast uint32 = 1 << iota
	propRead
	propWriteWithoutResponse
	propWrite
	propNotify
	propIndicate
	propAuthenticatedSignedWrites
)
