package configuration

import (
	"fmt"

	"github.com/operaodev/gopad/services"
)

// Layout is the physical button-label family drawn by the controller preview.
type Layout uint8

const (
	LayoutXbox Layout = iota
	LayoutNintendo
)

func gamepadOutputKeys() []services.KeyCode {
	return []services.KeyCode{
		services.KeyA, services.KeyB, services.KeyX, services.KeyY,
		services.KeyLB, services.KeyRB, services.KeyLT, services.KeyRT,
		services.KeyDpadUp, services.KeyDpadDown, services.KeyDpadLeft, services.KeyDpadRight,
		services.KeySelect, services.KeyStart, services.KeyL3, services.KeyR3,
		services.KeyHome, services.KeyL4, services.KeyR4, services.KeyL5, services.KeyR5,
		services.KeyML, services.KeyMR,
	}
}

func specialOutputKeys() []services.KeyCode {
	return []services.KeyCode{services.KeySensor, services.KeyNone}
}

func allOutputKeys() []services.KeyCode {
	keys := append([]services.KeyCode(nil), gamepadOutputKeys()...)
	keys = append(keys, specialOutputKeys()...)
	return keys
}

func keyName(key services.KeyCode) string {
	switch key {
	case services.KeyA:
		return "A"
	case services.KeyB:
		return "B"
	case services.KeyX:
		return "X"
	case services.KeyY:
		return "Y"
	case services.KeyLB:
		return "LB"
	case services.KeyRB:
		return "RB"
	case services.KeyLT:
		return "LT"
	case services.KeyRT:
		return "RT"
	case services.KeySelect:
		return "Select"
	case services.KeyStart:
		return "Start"
	case services.KeyL3:
		return "L3"
	case services.KeyR3:
		return "R3"
	case services.KeyDpadDown:
		return "D-Pad ↓"
	case services.KeyDpadUp:
		return "D-Pad ↑"
	case services.KeyDpadRight:
		return "D-Pad →"
	case services.KeyDpadLeft:
		return "D-Pad ←"
	case services.KeyHome:
		return "Home"
	case services.KeyL3D:
		return "L3D"
	case services.KeyR3D:
		return "R3D"
	case services.KeyL4:
		return "L4"
	case services.KeyR4:
		return "R4"
	case services.KeyL5:
		return "L5"
	case services.KeyR5:
		return "R5"
	case services.KeyML:
		return "ML"
	case services.KeyMR:
		return "MR"
	case services.KeySensor:
		return "Sensor"
	case services.KeyNone:
		return "None"
	case 0x5d:
		return "−"
	case 0x5e:
		return "+"
	}
	return fmt.Sprintf("0x%X", uint16(key))
}

func containsKey(keys []services.KeyCode, key services.KeyCode) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

func toggleKey(keys []services.KeyCode, key services.KeyCode) []services.KeyCode {
	for i, candidate := range keys {
		if candidate == key {
			return append(append([]services.KeyCode(nil), keys[:i]...), keys[i+1:]...)
		}
	}
	return append(append([]services.KeyCode(nil), keys...), key)
}
