package connection

import (
	"testing"

	"github.com/nsgo-dev/nsgo/ble"
)

func TestDeviceFromScanResultDetectsProtocolWithoutAdvertisedServices(t *testing.T) {
	device := DeviceFromScanResult(ble.ScanResult{
		DeviceID:    "ble1:test",
		Name:        "G6V2_APP",
		RSSI:        -50,
		Connectable: true,
		ManufacturerData: []ble.ManufacturerData{{
			CompanyID: 0x6c42,
			Data:      []byte{'u', 'e'},
		}},
	})
	if device.Protocol != ProtocolKeyLinker {
		t.Fatalf("protocol without advertised services = %q, want keylinker", device.Protocol)
	}
}

func TestDeviceFromScanResultMarksUnrelatedAdvertisementIncompatible(t *testing.T) {
	hid, err := ble.ParseUUID("00001124-0000-1000-8000-00805f9b34fb")
	if err != nil {
		t.Fatal(err)
	}
	device := DeviceFromScanResult(ble.ScanResult{
		DeviceID:     "ble1:pad",
		Name:         "Other Controller",
		ServiceUUIDs: []ble.UUID{hid},
	})
	if _, ok := device.GetProtocol(); ok {
		t.Fatalf("protocol for unrelated services = %q, want none", device.Protocol)
	}
	plain := DeviceFromScanResult(ble.ScanResult{DeviceID: "ble1:unknown", Name: "LG OK99M"})
	if _, ok := plain.GetProtocol(); ok {
		t.Fatalf("protocol without compatible advertisement = %q, want none", plain.Protocol)
	}
}
