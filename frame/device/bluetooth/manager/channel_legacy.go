//go:build !allblue || !cgo || (!linux && !windows && !darwin)

package manager

// Unstaged and non-cgo builds retain the TinyGo GATT backend.
var managerChannel channelOpener
