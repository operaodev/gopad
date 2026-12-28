// BLE error classification and gamepad input mapping tests.
package ui

import (
	"errors"
	"fmt"
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/gamepad"
	"testing"
)

func TestBLEBusyRecognizesBlueZBusyErrors(t *testing.T) {
	cases := []error{
		ble.ErrBusy,
		fmt.Errorf("%w: In Progress", ble.ErrBusy),
		errors.New("org.bluez.Error.InProgress: In Progress"),
		errors.New("ble: resource busy: in progress"),
	}
	for _, err := range cases {
		if !bleBusy(err) {
			t.Fatalf("bleBusy(%v) = false, want true", err)
		}
	}
	if bleBusy(errors.New("ble: timeout")) {
		t.Fatal("bleBusy(timeout) = true, want false")
	}
}

func TestBLEAlreadyConnectedRecognizesBlueZErrors(t *testing.T) {
	cases := []error{
		errors.New("org.bluez.Error.AlreadyConnected: Already Connected"),
		errors.New("Already Connected"),
		errors.New("alreadyconnected"),
	}
	for _, err := range cases {
		if !bleAlreadyConnected(err) {
			t.Fatalf("bleAlreadyConnected(%v) = false, want true", err)
		}
	}
	if bleAlreadyConnected(ble.ErrBusy) {
		t.Fatal("bleAlreadyConnected(ErrBusy) = true, want false")
	}
}

func TestXboxBluetoothLinuxMapping(t *testing.T) {
	if got := gamepad.AddMappings(xboxBluetoothLinuxMapping); got != 1 {
		t.Fatalf("AddMappings() = %d, want 1", got)
	}
}
