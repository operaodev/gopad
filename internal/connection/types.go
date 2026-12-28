// Package connection contains non-UI Bluetooth LE discovery, device
// classification and the GATT frame transport used by controller adapters.
package connection

import "errors"

// Protocol identifies the configuration protocol of a discovered device.
type Protocol string

const ProtocolKeyLinker Protocol = "keylinker"

// Device is a discovered Bluetooth Low Energy controller snapshot.
type Device struct {
	Identifier  string
	Address     string
	RSSI        int16
	Connectable bool
	Protocol    Protocol
}

// GetProtocol reports the detected protocol and whether the device is
// compatible with a known controller protocol.
func (d Device) GetProtocol() (Protocol, bool) {
	return d.Protocol, d.Protocol != ""
}

// Connector errors remain local so connectors can report user-facing
// Bluetooth failures.
var (
	ErrBluetoothDisabled   = errors.New("bluetooth is disabled")
	ErrNoAdapter           = errors.New("no bluetooth adapter found")
	ErrDeviceNotFound      = errors.New("bluetooth device not found")
	ErrUnsupportedProtocol = errors.New("unsupported bluetooth protocol")
	ErrConnectCanceled     = errors.New("bluetooth connection canceled")
	ErrNotConnected        = errors.New("no controller connected")
)
