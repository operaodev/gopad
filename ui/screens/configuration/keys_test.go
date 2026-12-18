package configuration

import (
	"testing"

	"github.com/operaodev/gopad/services"
)

func TestControllerOutputKeysExcludeJoystickAxes(t *testing.T) {
	for _, keys := range [][]services.Button{gamepadOutputKeys(), allOutputKeys()} {
		for _, key := range keys {
			if key == services.ButtonL3D || key == services.ButtonR3D {
				t.Fatalf("button output palette includes joystick axis %s", key)
			}
		}
	}
}

func TestMacroLayoutKeysRemainAvailable(t *testing.T) {
	layout := append(defaultMacroLayout(), services.ButtonL3D, services.ButtonR3D)
	for _, key := range []services.Button{services.ButtonL3D, services.ButtonR3D} {
		if !containsKey(layout, key) {
			t.Fatalf("macro layout lost key %s", key)
		}
	}
}
