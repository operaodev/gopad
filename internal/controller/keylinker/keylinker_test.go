package keylinker

import (
	"testing"
	"time"

	"github.com/operaodev/golinker"
	"github.com/operaodev/gopad/internal/controller"
)

func TestButtonMappingRoundTrip(t *testing.T) {
	in := &controller.ButtonMapping{Entries: []controller.ButtonMappingEntry{
		{Input: controller.ButtonA, Output: controller.ButtonB},
		{Input: controller.ButtonUp, Output: controller.ButtonY},
	}}
	out := fromButtonMapping(toButtonMapping(in))
	if len(out.Entries) != len(in.Entries) || out.Entries[0] != in.Entries[0] || out.Entries[1] != in.Entries[1] {
		t.Fatalf("round trip = %#v, want %#v", out.Entries, in.Entries)
	}
}

func TestAnalogAndTurboRoundTrip(t *testing.T) {
	sticks := &controller.Joysticks{
		Left:     controller.JoystickSide{Center: 15, Range: 15, Curve: controller.AnalogCurveSmooth, ReverseX: true},
		Right:    controller.JoystickSide{Center: 10, Range: 20, Curve: controller.AnalogCurveFine},
		Exchange: true,
	}
	gotSticks := fromJoysticks(toJoysticks(sticks))
	if *gotSticks != *sticks {
		t.Fatalf("sticks = %#v, want %#v", gotSticks, sticks)
	}

	triggers := &controller.Triggers{
		Left:     controller.TriggerSide{Center: 1, Range: 1, Curve: controller.AnalogCurveQuick},
		Right:    controller.TriggerSide{Center: 2, Range: 2, Curve: controller.AnalogCurveSlow},
		Exchange: true,
	}
	gotTriggers := fromTriggers(toTriggers(triggers))
	if *gotTriggers != *triggers {
		t.Fatalf("triggers = %#v, want %#v", gotTriggers, triggers)
	}

	turbo := &controller.TurboMapping{
		Speed: controller.TurboSpeedQuick,
		Entries: []controller.TurboMappingEntry{
			{Button: controller.ButtonA, Mode: controller.TurboModeAuto},
			{Button: controller.ButtonB, Mode: controller.TurboModeManual},
		},
	}
	gotTurbo := fromTurboMapping(toTurboMapping(turbo))
	if gotTurbo.Speed != turbo.Speed || len(gotTurbo.Entries) != 2 || gotTurbo.Entries[1] != turbo.Entries[1] {
		t.Fatalf("turbo = %#v, want %#v", gotTurbo, turbo)
	}
}

func TestLightingVibrationAndMacroRoundTrip(t *testing.T) {
	lights := []controller.Lighting{{
		Color:      controller.RGB{R: 1, G: 2, B: 3},
		Breathing:  true,
		Brightness: 200,
		Speed:      1234,
	}}
	gotLights := fromLightingSlice(toLightingSlice(lights))
	if len(gotLights) != 1 || gotLights[0] != lights[0] {
		t.Fatalf("lights = %#v, want %#v", gotLights, lights)
	}

	vibration := &controller.Vibration{
		Motors:           []controller.Motor{{Percent: 0.25}, {Percent: 0.5}},
		ShutdownAfter:    5 * time.Minute,
		ShutdownInfinite: false,
	}
	gotVibration := fromVibration(toVibration(vibration))
	if gotVibration.ShutdownAfter != vibration.ShutdownAfter || len(gotVibration.Motors) != 2 || gotVibration.Motors[1].Percent != 0.5 {
		t.Fatalf("vibration = %#v, want %#v", gotVibration, vibration)
	}

	macro := controller.MacroSlot{
		Slot: 2,
		Macro: controller.Macro{Steps: []controller.MacroStep{{
			Duration:   50 * time.Millisecond,
			Pause:      20 * time.Millisecond,
			Buttons:    []controller.Button{controller.ButtonA, controller.ButtonDown},
			LeftStick:  controller.StickUpRight,
			RightStick: controller.StickDown,
		}}},
	}
	gotMacro := fromMacro(toMacro(macro.Macro))
	step := gotMacro.Steps[0]
	if step.Duration != 50*time.Millisecond || step.Pause != 20*time.Millisecond ||
		len(step.Buttons) != 2 || step.Buttons[1] != controller.ButtonDown ||
		step.LeftStick != controller.StickUpRight || step.RightStick != controller.StickDown {
		t.Fatalf("macro = %#v, want %#v", gotMacro, macro.Macro)
	}
}

func TestMacroSlotMapping(t *testing.T) {
	if macroSlotButton(0) != golinker.ButtonA || macroSlotButton(3) != golinker.ButtonY {
		t.Fatal("first four slots should map to A/B/X/Y")
	}
	if macroSlotButton(4) != "" {
		t.Fatal("extra macro slots should not be writable")
	}
	if got := macroSlotName(0); got != "M1" {
		t.Fatalf("slot name = %q, want M1", got)
	}
}
