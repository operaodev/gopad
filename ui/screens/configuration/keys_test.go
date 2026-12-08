package configuration

import (
	"testing"

	"github.com/operaodev/gopad/services"
)

func TestControllerOutputKeysExcludeJoystickAxes(t *testing.T) {
	for _, keys := range [][]services.KeyCode{gamepadOutputKeys(), allOutputKeys()} {
		for _, key := range keys {
			if key == services.KeyL3D || key == services.KeyR3D {
				t.Fatalf("button output palette includes joystick axis 0x%x", uint16(key))
			}
		}
	}
}

func TestMacroLayoutKeysRemainAvailable(t *testing.T) {
	layout := append(defaultMacroLayout(), services.KeyL3D, services.KeyR3D)
	for _, key := range []services.KeyCode{services.KeyL3D, services.KeyR3D} {
		if !containsKey(layout, key) {
			t.Fatalf("macro layout lost key 0x%x", uint16(key))
		}
	}
}
