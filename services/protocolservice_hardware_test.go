package services

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestProtocolHardware exercises the full KeyLinker session against a real
// controller. It is opt-in because it needs a Bluetooth adapter and a
// compatible gamepad.
func TestProtocolHardware(t *testing.T) {
	if os.Getenv("GOPAD_PROTOCOL_HARDWARE") != "1" {
		t.Skip("set GOPAD_PROTOCOL_HARDWARE=1 with a compatible controller connected")
	}

	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })

	if err := service.StartScan(); err != nil {
		t.Fatalf("start scan: %v", err)
	}
	device, ok := waitForCompatibleDevice(service, 15*time.Second)
	if !ok {
		t.Skip("no bluetooth device with a known protocol found")
	}
	if err := service.StopScan(); err != nil {
		t.Fatalf("stop scan: %v", err)
	}
	if err := connectWithRetry(service, device.Address); err != nil {
		t.Fatalf("connect to %s: %v", device.Address, err)
	}
	t.Cleanup(func() { _ = service.Disconnect() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	session, err := service.OpenProtocol(ctx)
	if err != nil {
		t.Fatalf("open protocol: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	caps, err := session.Capabilities(ctx)
	if err != nil {
		t.Fatalf("capabilities: %v", err)
	}
	if caps.Protocol != ProtocolKeyLinker {
		t.Fatalf("protocol = %q, want %q", caps.Protocol, ProtocolKeyLinker)
	}
	t.Logf("capabilities: model=%d version=%s joysticks=%v/%v/%v triggers=%v/%v buttons=%d motors=%d macros=%d lights=%d gyro=%v",
		caps.Model, caps.Version, caps.JoystickLeft, caps.JoystickRight, caps.Joystick3D,
		caps.TriggerLeft, caps.TriggerRight, len(caps.Buttons), caps.MotorCount,
		caps.MacroSlots, caps.LightZones, caps.Gyroscope)

	if err := session.ApplyConfig(ctx, ControllerConfig{}); err != nil {
		t.Fatalf("empty ApplyConfig: %v", err)
	}

	config, err := session.ReadConfig(ctx)
	if err != nil {
		t.Logf("ReadConfig: %v", err)
		return
	}
	t.Logf("config: buttons=%d sticks=%v triggers=%v turbo=%v lights=%d macros=%d",
		len(config.Buttons.Entries), config.Sticks != nil, config.Triggers != nil,
		config.Turbo != nil, len(config.Lights), len(config.Macros))
}

// TestEQProbeHardware reads the KeyLinker EQ page with the hidden 0x1D
// command. It is diagnostic and does not write settings.
func TestEQProbeHardware(t *testing.T) {
	if os.Getenv("GOPAD_PROTOCOL_HARDWARE") != "1" {
		t.Skip("set GOPAD_PROTOCOL_HARDWARE=1 with a compatible controller connected")
	}

	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })

	if err := service.StartScan(); err != nil {
		t.Fatalf("start scan: %v", err)
	}
	device, ok := waitForCompatibleDevice(service, 15*time.Second)
	if !ok {
		t.Skip("no bluetooth device with a known protocol found")
	}
	if err := service.StopScan(); err != nil {
		t.Fatalf("stop scan: %v", err)
	}
	if err := connectWithRetry(service, device.Address); err != nil {
		t.Fatalf("connect to %s: %v", device.Address, err)
	}
	t.Cleanup(func() { _ = service.Disconnect() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	session, err := service.OpenProtocol(ctx)
	if err != nil {
		t.Fatalf("open protocol: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	raw, ok := session.(RawRequester)
	if !ok {
		t.Fatal("session does not implement RawRequester")
	}

	// Same payload as KeyLinker e.c0(8).
	response, err := raw.RawRequest(ctx, 0x1D, []byte{5, 0xDF, 0xAB, 0, 10, 3})
	if err != nil {
		t.Fatalf("EQ raw request: %v", err)
	}
	t.Logf("EQ response (%d bytes): %x", len(response), response)
}
