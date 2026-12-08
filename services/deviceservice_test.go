package services

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/operaodev/golinker"
	ble "github.com/simpleble/simplegoble"
)

func TestDetectProtocol(t *testing.T) {
	tests := []struct {
		name     string
		services []ble.Service
		want     Protocol
		wantOK   bool
	}{
		{name: "keylinker primary", services: []ble.Service{{UUID: golinker.ServiceUUID}}, want: ProtocolKeyLinker, wantOK: true},
		{name: "keylinker secondary", services: []ble.Service{{UUID: golinker.SecondaryServiceUUID}}, want: ProtocolKeyLinker, wantOK: true},
		{name: "case insensitive", services: []ble.Service{{UUID: strings.ToUpper(golinker.ServiceUUID)}}, want: ProtocolKeyLinker, wantOK: true},
		{name: "unknown", services: []ble.Service{{UUID: "0000180f-0000-1000-8000-00805f9b34fb"}}, want: "", wantOK: false},
		{name: "empty", services: nil, want: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := detectProtocol(tt.services)
			if got != tt.want || ok != tt.wantOK {
				t.Fatalf("detectProtocol() = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestResetProtocolDetectionAllowsRescan(t *testing.T) {
	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })
	device := &trackedDevice{
		info:       Device{Identifier: "Pad", Address: "pad"},
		lastDetect: time.Now(),
	}
	service.devices["pad"] = device

	service.resetProtocolDetection()

	if !device.lastDetect.IsZero() {
		t.Fatalf("lastDetect = %v, want zero so the next advertisement re-reads services", device.lastDetect)
	}
}

func TestDeviceGetProtocol(t *testing.T) {
	unknown := Device{}
	if protocol, ok := unknown.GetProtocol(); ok || protocol != "" {
		t.Fatalf("unknown GetProtocol() = (%q, %v), want (\"\", false)", protocol, ok)
	}

	known := Device{Protocol: ProtocolKeyLinker}
	if protocol, ok := known.GetProtocol(); !ok || protocol != ProtocolKeyLinker {
		t.Fatalf("known GetProtocol() = (%q, %v), want (%q, true)", protocol, ok, ProtocolKeyLinker)
	}
}

func TestSortDevicesKnownProtocolsFirst(t *testing.T) {
	devices := []Device{
		{Address: "aa", RSSI: -10},
		{Address: "bb", RSSI: -90, Protocol: ProtocolKeyLinker},
		{Address: "cc", RSSI: -20, Protocol: ProtocolKeyLinker},
		{Address: "dd", RSSI: -30},
	}

	sortDevices(devices)

	want := []string{"cc", "bb", "aa", "dd"}
	for i, address := range want {
		if devices[i].Address != address {
			t.Fatalf("sortDevices() order = %v, want %v", addresses(devices), want)
		}
	}
}

func addresses(devices []Device) []string {
	result := make([]string, len(devices))
	for i, device := range devices {
		result[i] = device.Address
	}
	return result
}

func TestBluetoothStateNotifiesChanges(t *testing.T) {
	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })

	if service.BluetoothEnabled() {
		t.Fatal("a new service reports Bluetooth enabled")
	}

	events := []bool{}
	service.SetOnBluetoothChanged(func(enabled bool) { events = append(events, enabled) })
	service.setBluetoothEnabled(true)
	service.setBluetoothEnabled(true)
	service.setBluetoothEnabled(false)

	if len(events) != 2 || !events[0] || events[1] {
		t.Fatalf("Bluetooth events = %v, want [true false]", events)
	}
	if service.BluetoothEnabled() {
		t.Fatal("Bluetooth still reports enabled after power off")
	}
}

func TestConnectRejectsUnknownProtocolBeforeConnecting(t *testing.T) {
	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })
	service.devices["unknown"] = &trackedDevice{
		info: Device{Identifier: "Unknown Pad", Address: "unknown"},
	}

	err := service.Connect("unknown")
	if !errors.Is(err, ErrUnsupportedProtocol) {
		t.Fatalf("Connect() = %v, want %v", err, ErrUnsupportedProtocol)
	}
}

// TestConnectFirstCompatibleDevice uses the first device the service marks
// with a known configuration protocol and verifies the connection.
func TestConnectFirstCompatibleDevice(t *testing.T) {
	if os.Getenv("GOPAD_PROTOCOL_HARDWARE") != "1" {
		t.Skip("set GOPAD_PROTOCOL_HARDWARE=1 with a compatible controller connected")
	}

	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })

	if err := service.StartScan(); err != nil {
		t.Fatalf("start scan: %v", err)
	}
	t.Cleanup(func() { _ = service.StopScan() })

	device, ok := waitForCompatibleDevice(service, 15*time.Second)
	if !ok {
		t.Skip("no bluetooth device with a known protocol found")
	}
	protocol, _ := device.GetProtocol()

	if err := service.StopScan(); err != nil {
		t.Fatalf("stop scan: %v", err)
	}
	if err := connectWithRetry(service, device.Address); err != nil {
		t.Fatalf("connect to %s: %v", device.Address, err)
	}

	connected, ok := service.ConnectedDevice()
	if !ok {
		t.Fatal("ConnectedDevice() reports no connection")
	}
	connectedProtocol, ok := connected.GetProtocol()
	if !ok {
		t.Fatalf("connected device %s has no detected protocol", connected.Address)
	}
	if connectedProtocol != protocol {
		t.Fatalf("connected protocol = %q, want %q", connectedProtocol, protocol)
	}
	t.Logf("connected to %s [%s] as %s", connected.Identifier, connected.Address, connectedProtocol)

	if err := service.Disconnect(); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
	if _, ok := service.ConnectedDevice(); ok {
		t.Fatal("ConnectedDevice() still reports a connection after Disconnect")
	}
}

func waitForCompatibleDevice(service *DeviceService, timeout time.Duration) (Device, bool) {
	deadline := time.Now().Add(timeout)
	for {
		for _, device := range service.Devices() {
			if _, ok := device.GetProtocol(); ok {
				return device, true
			}
		}
		if time.Now().After(deadline) {
			return Device{}, false
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func connectWithRetry(service *DeviceService, address string) error {
	var last error
	for attempt := 1; attempt <= 3; attempt++ {
		if err := service.Connect(address); err == nil {
			return nil
		} else {
			last = err
		}
		time.Sleep(500 * time.Millisecond)
	}
	return last
}
