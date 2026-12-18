package services

import (
	"reflect"
	"testing"
	"time"

	"github.com/operaodev/golinker"
)

func TestKeyLinkerButtonConversionRoundTrip(t *testing.T) {
	buttons := []Button{
		ButtonA, ButtonB, ButtonX, ButtonY,
		ButtonUp, ButtonDown, ButtonLeft, ButtonRight,
		ButtonL1, ButtonL2, ButtonL3, ButtonR1, ButtonR2, ButtonR3,
		ButtonPlus, ButtonMinus,
		ButtonHome, ButtonL3D, ButtonR3D, ButtonL4, ButtonR4, ButtonL5, ButtonR5,
		ButtonML, ButtonMR, ButtonSensor, ButtonNone,
		Button("Key0x99"), "",
	}
	for _, button := range buttons {
		got := fromGoLinkerButton(toGoLinkerButton(button))
		if got != button {
			t.Fatalf("button %q round trip = %q", button, got)
		}
	}
	if got := toGoLinkerButton(ButtonA); got != golinker.ButtonA {
		t.Fatalf("ButtonA maps to %q, want %q", got, golinker.ButtonA)
	}
	if got := fromGoLinkerButton(golinker.Button("Key0x11")); got != ButtonHome {
		t.Fatalf("raw Home maps to %q, want %q", got, ButtonHome)
	}
}

func TestKeyLinkerConfigConversionRoundTrip(t *testing.T) {
	buttons := ButtonMapping{Entries: []ButtonMappingEntry{
		{Input: ButtonA, Output: ButtonB},
		{Input: ButtonHome, Output: ButtonSensor},
	}}
	if got := fromGoLinkerButtonMapping(toGoLinkerButtonMapping(buttons)); !reflect.DeepEqual(got, buttons) {
		t.Fatalf("button mapping round trip = %#v", got)
	}

	sticks := Joysticks{
		Left: JoystickSide{
			Center:   15,
			Range:    15,
			Curve:    AnalogCurveSmooth,
			ReverseX: true,
		},
		Right: JoystickSide{
			Center:   3,
			Range:    4,
			Curve:    AnalogCurve{35, 35, 136, 204},
			ReverseY: true,
		},
		Exchange: true,
	}
	if got := fromGoLinkerJoysticks(toGoLinkerJoysticks(sticks)); !reflect.DeepEqual(got, sticks) {
		t.Fatalf("joysticks round trip = %#v", got)
	}

	triggers := Triggers{
		Left:     TriggerSide{Center: 1, Range: 2, Curve: AnalogCurveQuick},
		Right:    TriggerSide{Center: 3, Range: 4, Curve: AnalogCurveDefault},
		Exchange: true,
	}
	if got := fromGoLinkerTriggers(toGoLinkerTriggers(triggers)); !reflect.DeepEqual(got, triggers) {
		t.Fatalf("triggers round trip = %#v", got)
	}

	turbo := TurboMapping{
		Entries: []TurboMappingEntry{
			{Button: ButtonA, Mode: TurboModeManual},
			{Button: ButtonB, Mode: TurboModeAuto},
			{Button: ButtonL1, Mode: TurboModeOff},
		},
		Speed: TurboSpeedQuick,
	}
	if got := fromGoLinkerTurboMapping(toGoLinkerTurboMapping(turbo)); !reflect.DeepEqual(got, turbo) {
		t.Fatalf("turbo round trip = %#v", got)
	}

	vibration := Vibration{
		Motors:           []Motor{{Percent: 0.75}, {Percent: 0.5}},
		ShutdownAfter:    5 * time.Minute,
		ShutdownInfinite: false,
	}
	if got := fromGoLinkerVibration(toGoLinkerVibration(vibration)); !reflect.DeepEqual(got, vibration) {
		t.Fatalf("vibration round trip = %#v", got)
	}

	lights := []Lighting{
		{
			Color:      RGB{R: 52, G: 120, B: 255},
			Breathing:  true,
			Brightness: 200,
			Speed:      1024,
		},
	}
	if got := fromGoLinkerLightingZones(toGoLinkerLightingZones(lights)); !reflect.DeepEqual(got, lights) {
		t.Fatalf("lights round trip = %#v", got)
	}

	macro := Macro{
		Loop:   true,
		Repeat: 100 * time.Millisecond,
		Steps: []MacroStep{
			{
				Duration:   20 * time.Millisecond,
				Pause:      20 * time.Millisecond,
				Buttons:    []Button{ButtonA, ButtonUp},
				LeftStick:  StickUpRight,
				RightStick: StickNeutral,
			},
			{
				Duration:   50 * time.Millisecond,
				Pause:      30 * time.Millisecond,
				Buttons:    []Button{ButtonHome},
				LeftStick:  StickNeutral,
				RightStick: StickDownLeft,
			},
		},
	}
	macros := fromGoLinkerMacros(golinker.Macros{Entries: []golinker.MacroSlot{{
		Button: toGoLinkerButton(ButtonA),
		Macro:  toGoLinkerMacro(macro),
	}}})
	wantMacros := []MacroSlot{{Button: ButtonA, Macro: macro}}
	if !reflect.DeepEqual(macros, wantMacros) {
		t.Fatalf("macros round trip = %#v, want %#v", macros, wantMacros)
	}
}
