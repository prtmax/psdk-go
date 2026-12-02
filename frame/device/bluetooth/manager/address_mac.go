//go:build !darwin

package manager

import "tinygo.org/x/bluetooth"

func parseAddress(s string) (bluetooth.Address, error) {
	mac, err := bluetooth.ParseMAC(s)
	return bluetooth.Address{MACAddress: bluetooth.MACAddress{MAC: mac}}, err
}
