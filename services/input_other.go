//go:build !windows

package services

import "github.com/nsgo-dev/nsgo/gamepad"

// inputPlatform has no extra source outside Windows: NSGo already reads Linux
// evdev gamepads, including the Switch Pro, through gamepad.Pads.
type inputPlatform struct{}

func (inputPlatform) pads(string) []gamepad.Pad { return nil }

func (inputPlatform) family() gamepad.Family { return gamepad.FamilyGeneric }

func (inputPlatform) motion() (ControllerMotion, bool) { return ControllerMotion{}, false }

func (inputPlatform) close() {}
