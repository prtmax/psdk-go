package manager

import "tinygo.org/x/bluetooth"

func characteristicProperties(c bluetooth.DeviceCharacteristic) uint32 { return c.Properties() }
