package services

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
)

// DisableHIDInput keeps UI tests hermetic: they use fake gamepads and must not
// pick up a controller that happens to be connected to the machine.
var DisableHIDInput bool

// Switch Pro identity. Linux exposes it through evdev; Windows needs the HID
// reader in input_windows.go.
const (
	nintendoVendorID     = uint16(0x057e)
	nintendoProProductID = uint16(0x2009)
)

func isNintendoPad(pad gamepad.Pad) bool {
	return pad.VendorID == nintendoVendorID && pad.ProductID == nintendoProProductID
}

// ControllerMotion is the controller's live rotation in degrees per second,
// with x right, y up and z toward the player.
type ControllerMotion struct {
	GyroX float32
	GyroY float32
	GyroZ float32
}

// InputService reads live controller state from the OS gamepad source plus any
// platform-specific HID source. Screens that need buttons, sticks, triggers or
// motion share one instance instead of polling gamepad.Pads on their own.
type InputService struct {
	platform inputPlatform
}

// NewInputService creates the shared controller input reader.
func NewInputService() *InputService {
	return &InputService{}
}

// Close releases the platform HID reader, if one is open.
func (s *InputService) Close() {
	s.platform.close()
}

// Pads returns every connected pad, including controllers the OS does not
// expose through its gamepad API.
func (s *InputService) Pads(cx *core.Scope, connectedName string) []gamepad.Pad {
	pads := append([]gamepad.Pad(nil), gamepad.Pads(cx)...)
	if !DisableHIDInput {
		pads = append(pads, s.platform.pads(connectedName)...)
	}
	return pads
}

// Pad selects the controller that matches the connected Bluetooth device.
func (s *InputService) Pad(cx *core.Scope, connectedName string, lastID int) (gamepad.Pad, bool) {
	return selectInputPad(s.Pads(cx, connectedName), connectedName, lastID)
}

// Family is the button family of the platform HID controller being read, if
// any. It lets the UI pick a layout before the first report arrives.
func (s *InputService) Family() gamepad.Family {
	if DisableHIDInput {
		return gamepad.FamilyGeneric
	}
	return s.platform.family()
}

// Motion is the last gyroscope sample from the platform HID controller, when
// that source exposes one.
func (s *InputService) Motion() (ControllerMotion, bool) {
	if DisableHIDInput {
		return ControllerMotion{}, false
	}
	return s.platform.motion()
}

// HasHIDRumble reports whether the platform HID controller can be rumbled.
func (s *InputService) HasHIDRumble() bool {
	if DisableHIDInput {
		return false
	}
	return s.platform.hasRumble()
}

// Rumble activates the platform HID controller's motors. It is a no-op when
// that source is unavailable.
func (s *InputService) Rumble(left, right float64, duration time.Duration) error {
	if DisableHIDInput {
		return nil
	}
	return s.platform.rumble(left, right, duration)
}

func selectInputPad(pads []gamepad.Pad, connectedName string, lastID int) (gamepad.Pad, bool) {
	if len(pads) == 0 {
		return gamepad.Pad{}, false
	}
	name := strings.ToLower(strings.TrimSpace(connectedName))
	wanted := gamepad.DetectFamily(0, 0, name)
	if name != "" {
		for _, pad := range pads {
			padName := strings.ToLower(strings.TrimSpace(pad.Name))
			if padName != "" && (strings.Contains(padName, name) || strings.Contains(name, padName)) {
				return pad, true
			}
		}
		// The OS often renames BLE controllers ("Pro Controller" becomes
		// "Wireless Gamepad"), but the button family still identifies them.
		if wanted != gamepad.FamilyGeneric {
			for _, pad := range pads {
				if pad.Family == wanted {
					return pad, true
				}
			}
		}
	}
	// A Switch Pro in NS mode exposes a HID identity even when Windows and the
	// Bluetooth advertisement use unrelated names. If the Bluetooth name says
	// Xbox and an XInput pad matched it above, that pad already won.
	if wanted != gamepad.FamilyPlayStation {
		for _, pad := range pads {
			if isNintendoPad(pad) {
				return pad, true
			}
		}
	}
	for _, pad := range pads {
		if pad.ID == lastID {
			return pad, true
		}
	}
	// Never drive the UI with an unrelated controller when several are
	// connected; only an unambiguous single pad may be used as a fallback.
	if len(pads) == 1 {
		return pads[0], true
	}
	return gamepad.Pad{}, false
}
