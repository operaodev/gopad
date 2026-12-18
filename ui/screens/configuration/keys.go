package configuration

import "github.com/operaodev/gopad/services"

// Layout is the physical button-label family drawn by the controller preview.
type Layout uint8

const (
	LayoutXbox Layout = iota
	LayoutNintendo
)

func gamepadOutputKeys() []services.Button {
	return []services.Button{
		services.ButtonA, services.ButtonB, services.ButtonX, services.ButtonY,
		services.ButtonL1, services.ButtonR1, services.ButtonL2, services.ButtonR2,
		services.ButtonUp, services.ButtonDown, services.ButtonLeft, services.ButtonRight,
		services.ButtonMinus, services.ButtonPlus, services.ButtonL3, services.ButtonR3,
		services.ButtonHome, services.ButtonL4, services.ButtonR4, services.ButtonL5, services.ButtonR5,
		services.ButtonML, services.ButtonMR,
	}
}

func specialOutputKeys() []services.Button {
	return []services.Button{services.ButtonSensor, services.ButtonNone}
}

func allOutputKeys() []services.Button {
	keys := append([]services.Button(nil), gamepadOutputKeys()...)
	keys = append(keys, specialOutputKeys()...)
	return keys
}

// namedKeyNumbers preserves the stable numeric UI test IDs used across the
// configuration screens. They are presentation identifiers, not wire codes.
var namedKeyNumbers = map[services.Button]uint16{
	services.ButtonA:      0x01,
	services.ButtonB:      0x02,
	services.ButtonX:      0x03,
	services.ButtonY:      0x04,
	services.ButtonL1:     0x05,
	services.ButtonR1:     0x06,
	services.ButtonL2:     0x07,
	services.ButtonR2:     0x08,
	services.ButtonMinus:  0x09,
	services.ButtonPlus:   0x0a,
	services.ButtonL3:     0x0b,
	services.ButtonR3:     0x0c,
	services.ButtonDown:   0x0d,
	services.ButtonUp:     0x0e,
	services.ButtonRight:  0x0f,
	services.ButtonLeft:   0x10,
	services.ButtonHome:   0x11,
	services.ButtonL3D:    0x12,
	services.ButtonR3D:    0x13,
	services.ButtonL4:     0x14,
	services.ButtonR4:     0x15,
	services.ButtonL5:     0x16,
	services.ButtonR5:     0x17,
	services.ButtonML:     0x18,
	services.ButtonMR:     0x19,
	services.ButtonSensor: 0xdc,
	services.ButtonNone:   0x800,
}

// keyNumber returns the stable UI test identifier number for a button.
func keyNumber(key services.Button) uint16 {
	return namedKeyNumbers[key]
}

func keyName(key services.Button) string {
	switch key {
	case services.ButtonA:
		return "A"
	case services.ButtonB:
		return "B"
	case services.ButtonX:
		return "X"
	case services.ButtonY:
		return "Y"
	case services.ButtonL1:
		return "LB"
	case services.ButtonR1:
		return "RB"
	case services.ButtonL2:
		return "LT"
	case services.ButtonR2:
		return "RT"
	case services.ButtonMinus:
		return "Select"
	case services.ButtonPlus:
		return "Start"
	case services.ButtonL3:
		return "L3"
	case services.ButtonR3:
		return "R3"
	case services.ButtonDown:
		return "D-Pad ↓"
	case services.ButtonUp:
		return "D-Pad ↑"
	case services.ButtonRight:
		return "D-Pad →"
	case services.ButtonLeft:
		return "D-Pad ←"
	case services.ButtonHome:
		return "Home"
	case services.ButtonL3D:
		return "L3D"
	case services.ButtonR3D:
		return "R3D"
	case services.ButtonL4:
		return "L4"
	case services.ButtonR4:
		return "R4"
	case services.ButtonL5:
		return "L5"
	case services.ButtonR5:
		return "R5"
	case services.ButtonML:
		return "ML"
	case services.ButtonMR:
		return "MR"
	case services.ButtonSensor:
		return "Sensor"
	case services.ButtonNone:
		return "None"
	}
	if key == "" {
		return "—"
	}
	return string(key)
}

func containsKey(keys []services.Button, key services.Button) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

func toggleKey(keys []services.Button, key services.Button) []services.Button {
	for i, candidate := range keys {
		if candidate == key {
			return append(append([]services.Button(nil), keys[:i]...), keys[i+1:]...)
		}
	}
	return append(append([]services.Button(nil), keys...), key)
}
