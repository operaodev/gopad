//go:build !windows

package services

import (
	"errors"
	"time"

	"github.com/nsgo-dev/nsgo/gamepad"
)

// inputPlatform has no extra source outside Windows: NSGo already reads Linux
// evdev gamepads, including the Switch Pro, through gamepad.Pads.
type inputPlatform struct{}

func (inputPlatform) pads(string) []gamepad.Pad { return nil }

func (inputPlatform) family() gamepad.Family { return gamepad.FamilyGeneric }

func (inputPlatform) motion() (ControllerMotion, bool) { return ControllerMotion{}, false }

func (inputPlatform) hasRumble() bool { return false }

func (inputPlatform) rumble(_, _ float64, _ time.Duration) error {
	return errors.New("gopad: HID rumble is Windows only")
}

func (inputPlatform) close() {}
