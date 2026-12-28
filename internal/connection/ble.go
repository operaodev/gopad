package connection

import (
	"strings"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/operaodev/gopad/internal/controller/keylinker"
)

// ScanOptions discovers nearby LE controllers. The configuration service is
// resolved after connecting: some controllers, including the G6V2, do not
// advertise their KeyLinker service UUID in every advertisement.
func ScanOptions() ble.ScanOptions {
	return ble.ScanOptions{Transport: ble.TransportLE}
}

// DeviceFromScanResult converts an NSGo scan result into a device snapshot.
func DeviceFromScanResult(result ble.ScanResult) Device {
	name := strings.TrimSpace(result.Name)
	if name == "" {
		name = string(result.DeviceID)
	}
	protocol := Protocol("")
	for _, uuid := range result.ServiceUUIDs {
		if keylinker.IsCompatibleService(uuid.String()) {
			protocol = ProtocolKeyLinker
			break
		}
	}
	// Many KeyLinker controllers omit the configuration service from their
	// advertisement; their manufacturer data still identifies the firmware.
	for _, data := range result.ManufacturerData {
		if keylinker.IsCompatibleManufacturer(data.CompanyID) {
			protocol = ProtocolKeyLinker
			break
		}
	}
	return Device{
		Identifier:  name,
		Address:     string(result.DeviceID),
		RSSI:        int16(result.RSSI),
		Connectable: result.Connectable,
		Protocol:    protocol,
	}
}

// BLEAlreadyConnected reports whether BlueZ rejected a connection because the
// device is already connected.
func BLEAlreadyConnected(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "alreadyconnected") || strings.Contains(text, "already connected")
}

// BLEBusy reports whether BlueZ rejected a connection because another
// connection attempt is still in progress.
func BLEBusy(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "in progress") || strings.Contains(text, "resource busy")
}
