package manager

import "tinygo.org/x/bluetooth"

func parseAddress(s string) (bluetooth.Address, error) {
	id, err := bluetooth.ParseUUID(s)
	return bluetooth.Address{UUID: id}, err
}
