package connection

import "github.com/nsgo-dev/nsgo/core"

const (
	lastDeviceAddressKey = "bleLastDeviceAddress"
	lastDeviceNameKey    = "bleLastDeviceName"
)

// RememberDevice stores the last connected controller identity.
func RememberDevice(cx *core.Scope, device Device) {
	if device.Identifier == "" && device.Address == "" {
		return
	}
	_ = cx.Storage().SetItem(lastDeviceAddressKey, device.Address)
	_ = cx.Storage().SetItem(lastDeviceNameKey, device.Identifier)
}

// ForgetDevice clears the remembered controller identity.
func ForgetDevice(cx *core.Scope) {
	cx.Storage().RemoveItem(lastDeviceAddressKey)
	cx.Storage().RemoveItem(lastDeviceNameKey)
}

// LastDevice returns the remembered controller identity.
func LastDevice(cx *core.Scope) (Device, bool) {
	address, ok := cx.Storage().GetItem(lastDeviceAddressKey)
	if !ok || address == "" {
		return Device{}, false
	}
	name, _ := cx.Storage().GetItem(lastDeviceNameKey)
	return Device{
		Identifier: name,
		Address:    address,
		Protocol:   ProtocolKeyLinker,
	}, true
}
