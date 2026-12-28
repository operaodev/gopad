// Unit tests for configuration state, macro keys and stick helpers.
package ui

import (
	"testing"
	"time"
)

func TestCompactMacroKeepsPausesOnlyBeforeButtons(t *testing.T) {
	steps := []MacroStep{
		{Duration: 20 * time.Millisecond, Buttons: []Button{ButtonA}},
		{Duration: 20 * time.Millisecond},
		{Duration: 20 * time.Millisecond},
		{Duration: 20 * time.Millisecond, Buttons: []Button{ButtonB}},
		{Duration: 20 * time.Millisecond},
	}
	got := compactMacroSteps(steps)
	if len(got) != 3 {
		t.Fatalf("compacted steps = %d, want 3", len(got))
	}
	if len(got[1].Buttons) != 0 || got[2].Buttons[0] != ButtonB {
		t.Fatalf("compacted macro = %+v", got)
	}
}

func TestCompactMacroKeepsStickDirections(t *testing.T) {
	steps := []MacroStep{
		{Duration: 20 * time.Millisecond, LeftStick: StickUpRight},
		{Duration: 20 * time.Millisecond},
	}
	got := compactMacroSteps(steps)
	if len(got) != 1 || got[0].LeftStick != StickUpRight {
		t.Fatalf("compacted stick step = %#v, want the stick step", got)
	}
}

func TestCloneMacroPreservesStickDirections(t *testing.T) {
	macro := Macro{Steps: []MacroStep{{
		Duration:   20 * time.Millisecond,
		LeftStick:  StickUpLeft,
		RightStick: StickDownRight,
	}}}
	clone := cloneMacro(macro)
	if clone.Steps[0].LeftStick != StickUpLeft ||
		clone.Steps[0].RightStick != StickDownRight {
		t.Fatalf("cloned directions = %v / %v", clone.Steps[0].LeftStick, clone.Steps[0].RightStick)
	}
}

func TestNormalizeMacroDurationsRepairsLegacyBigEndian(t *testing.T) {
	snapshot := Snapshot{Macros: map[int]Macro{0: {
		Steps: []MacroStep{
			{Duration: 5120 * time.Millisecond, Pause: 10240 * time.Millisecond, Buttons: []Button{ButtonA}},
			{Duration: 5120 * time.Millisecond, Pause: 20 * time.Millisecond, Buttons: []Button{ButtonB}},
		},
	}}}
	normalizeMacroPauses(&snapshot)
	steps := snapshot.Macros[0].Steps
	if steps[0].Duration != 20*time.Millisecond || steps[0].Pause != 40*time.Millisecond {
		t.Fatalf("legacy step 0 = %s / %s, want 20ms / 40ms", steps[0].Duration, steps[0].Pause)
	}
	if steps[1].Duration != 20*time.Millisecond || steps[1].Pause != 20*time.Millisecond {
		t.Fatalf("legacy step 1 = %s / %s, want 20ms / 20ms", steps[1].Duration, steps[1].Pause)
	}
}

func TestValidMacroEnforcesGoLinkerLimits(t *testing.T) {
	valid := Macro{
		Steps: []MacroStep{
			{Duration: 20 * time.Millisecond, Pause: 20 * time.Millisecond, Buttons: []Button{ButtonA}},
			{Duration: 25 * time.Millisecond, Pause: 20 * time.Millisecond},
		},
	}
	if !validMacro(valid) {
		t.Fatal("valid macro was rejected")
	}

	tests := []struct {
		name   string
		change func(*Macro)
	}{
		{"too short", func(m *Macro) { m.Steps[0].Duration = 19 * time.Millisecond }},
		{"not a five millisecond step", func(m *Macro) { m.Steps[0].Duration = 22 * time.Millisecond }},
		{"pause too short", func(m *Macro) { m.Steps[0].Pause = 15 * time.Millisecond }},
		{"pause not a five millisecond step", func(m *Macro) { m.Steps[0].Pause = 22 * time.Millisecond }},
		{"negative pause", func(m *Macro) { m.Steps[0].Pause = -5 * time.Millisecond }},
		{"no steps", func(m *Macro) { m.Steps = nil }},
		{"too many steps", func(m *Macro) {
			m.Steps = make([]MacroStep, 17)
			for i := range m.Steps {
				m.Steps[i].Duration = 20 * time.Millisecond
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			macro := cloneMacro(valid)
			test.change(&macro)
			if validMacro(macro) {
				t.Fatal("invalid macro was accepted")
			}
		})
	}
}

func TestValidAnalogCurveRejectsRestJumpAndUnorderedPoints(t *testing.T) {
	valid := []AnalogCurve{
		{85, 85, 170, 170},
		{0, 0, 170, 170},
		{35, 35, 136, 204},
		{142, 142, 220, 157},
		{67, 67, 72, 106},
	}
	for _, curve := range valid {
		if !validAnalogCurve(curve) {
			t.Fatalf("valid curve %v was rejected", curve)
		}
	}

	invalid := []AnalogCurve{
		{0, 85, 170, 255},  // output jumps at rest; the old presets wrote this
		{0, 128, 210, 255}, // same
		{170, 85, 85, 170}, // first point is right of the second
		{85, 170, 170, 85}, // first point is above the second
	}
	for _, curve := range invalid {
		if validAnalogCurve(curve) {
			t.Fatalf("invalid curve %v was accepted", curve)
		}
	}
}

func TestControllerOutputKeysExcludeJoystickAxes(t *testing.T) {
	for _, key := range gamepadOutputKeys() {
		if key == ButtonL3D || key == ButtonR3D {
			t.Fatalf("button output palette includes joystick axis %s", key)
		}
	}
}

func TestMacroLayoutKeysRemainAvailable(t *testing.T) {
	layout := append(defaultMacroLayout(), ButtonL3D, ButtonR3D)
	for _, key := range []Button{ButtonL3D, ButtonR3D} {
		if !containsKey(layout, key) {
			t.Fatalf("macro layout lost key %s", key)
		}
	}
}

func TestAnalogTriggerValuePicksTheRightSide(t *testing.T) {
	input := stickInputState{LeftTrigger: 0.25, RightTrigger: 0.75}
	if got := analogTriggerValue(input, true); got != 0.25 {
		t.Fatalf("left trigger = %v, want 0.25", got)
	}
	if got := analogTriggerValue(input, false); got != 0.75 {
		t.Fatalf("right trigger = %v, want 0.75", got)
	}
}
