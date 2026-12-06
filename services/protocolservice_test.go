package services

import (
	"context"
	"errors"
	"testing"
)

func TestOpenProtocolRequiresConnection(t *testing.T) {
	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })

	if _, err := service.OpenProtocol(context.Background()); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("OpenProtocol() = %v, want %v", err, ErrNotConnected)
	}
}

func TestOpenProtocolRejectsUnknownProtocol(t *testing.T) {
	service := NewDeviceService()
	t.Cleanup(func() { _ = service.Close() })

	service.mu.Lock()
	service.connected = &trackedDevice{
		info: Device{Identifier: "Unknown Pad", Address: "unknown"},
	}
	service.mu.Unlock()

	if _, err := service.OpenProtocol(context.Background()); !errors.Is(err, ErrUnsupportedProtocol) {
		t.Fatalf("OpenProtocol() = %v, want %v", err, ErrUnsupportedProtocol)
	}
}

func TestProtocolRegistryIncludesKeyLinker(t *testing.T) {
	if _, ok := protocolOpeners[ProtocolKeyLinker]; !ok {
		t.Fatal("KeyLinker is not registered in protocolOpeners")
	}
}
