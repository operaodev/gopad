package services

import "github.com/operaodev/golinker"

// This file translates between GoPad's protocol-agnostic configuration types
// and GoLinker's high-level KeyLinker types.

const (
	goLinkerKeyHome   golinker.Button = "Key0x11"
	goLinkerKeyL3D    golinker.Button = "Key0x12"
	goLinkerKeyR3D    golinker.Button = "Key0x13"
	goLinkerKeyL4     golinker.Button = "Key0x14"
	goLinkerKeyR4     golinker.Button = "Key0x15"
	goLinkerKeyL5     golinker.Button = "Key0x16"
	goLinkerKeyR5     golinker.Button = "Key0x17"
	goLinkerKeyML     golinker.Button = "Key0x18"
	goLinkerKeyMR     golinker.Button = "Key0x19"
	goLinkerKeySensor golinker.Button = "Key0xDC"
	goLinkerKeyNone   golinker.Button = "Key0x00"
)

func toGoLinkerButton(button Button) golinker.Button {
	switch button {
	case ButtonA:
		return golinker.ButtonA
	case ButtonB:
		return golinker.ButtonB
	case ButtonX:
		return golinker.ButtonX
	case ButtonY:
		return golinker.ButtonY
	case ButtonUp:
		return golinker.ButtonUp
	case ButtonDown:
		return golinker.ButtonDown
	case ButtonLeft:
		return golinker.ButtonLeft
	case ButtonRight:
		return golinker.ButtonRight
	case ButtonL1:
		return golinker.ButtonL1
	case ButtonL2:
		return golinker.ButtonL2
	case ButtonL3:
		return golinker.ButtonL3
	case ButtonR1:
		return golinker.ButtonR1
	case ButtonR2:
		return golinker.ButtonR2
	case ButtonR3:
		return golinker.ButtonR3
	case ButtonPlus:
		return golinker.ButtonPlus
	case ButtonMinus:
		return golinker.ButtonMinus
	case ButtonHome:
		return goLinkerKeyHome
	case ButtonL3D:
		return goLinkerKeyL3D
	case ButtonR3D:
		return goLinkerKeyR3D
	case ButtonL4:
		return goLinkerKeyL4
	case ButtonR4:
		return goLinkerKeyR4
	case ButtonL5:
		return goLinkerKeyL5
	case ButtonR5:
		return goLinkerKeyR5
	case ButtonML:
		return goLinkerKeyML
	case ButtonMR:
		return goLinkerKeyMR
	case ButtonSensor:
		return goLinkerKeySensor
	case ButtonNone:
		return goLinkerKeyNone
	default:
		return golinker.Button(button)
	}
}

func fromGoLinkerButton(button golinker.Button) Button {
	switch button {
	case golinker.ButtonA:
		return ButtonA
	case golinker.ButtonB:
		return ButtonB
	case golinker.ButtonX:
		return ButtonX
	case golinker.ButtonY:
		return ButtonY
	case golinker.ButtonUp:
		return ButtonUp
	case golinker.ButtonDown:
		return ButtonDown
	case golinker.ButtonLeft:
		return ButtonLeft
	case golinker.ButtonRight:
		return ButtonRight
	case golinker.ButtonL1:
		return ButtonL1
	case golinker.ButtonL2:
		return ButtonL2
	case golinker.ButtonL3:
		return ButtonL3
	case golinker.ButtonR1:
		return ButtonR1
	case golinker.ButtonR2:
		return ButtonR2
	case golinker.ButtonR3:
		return ButtonR3
	case golinker.ButtonPlus:
		return ButtonPlus
	case golinker.ButtonMinus:
		return ButtonMinus
	case goLinkerKeyHome:
		return ButtonHome
	case goLinkerKeyL3D:
		return ButtonL3D
	case goLinkerKeyR3D:
		return ButtonR3D
	case goLinkerKeyL4:
		return ButtonL4
	case goLinkerKeyR4:
		return ButtonR4
	case goLinkerKeyL5:
		return ButtonL5
	case goLinkerKeyR5:
		return ButtonR5
	case goLinkerKeyML:
		return ButtonML
	case goLinkerKeyMR:
		return ButtonMR
	case goLinkerKeySensor:
		return ButtonSensor
	case goLinkerKeyNone:
		return ButtonNone
	default:
		return Button(button)
	}
}

func fromGoLinkerButtons(buttons []golinker.Button) []Button {
	if buttons == nil {
		return nil
	}
	out := make([]Button, len(buttons))
	for i, button := range buttons {
		out[i] = fromGoLinkerButton(button)
	}
	return out
}

func toGoLinkerButtons(buttons []Button) []golinker.Button {
	if buttons == nil {
		return nil
	}
	out := make([]golinker.Button, len(buttons))
	for i, button := range buttons {
		out[i] = toGoLinkerButton(button)
	}
	return out
}

func fromGoLinkerButtonMapping(mapping golinker.ButtonMapping) ButtonMapping {
	out := ButtonMapping{Entries: make([]ButtonMappingEntry, len(mapping.Entries))}
	for i, entry := range mapping.Entries {
		out.Entries[i] = ButtonMappingEntry{
			Input:  fromGoLinkerButton(entry.Input),
			Output: fromGoLinkerButton(entry.Output),
		}
	}
	return out
}

func toGoLinkerButtonMapping(mapping ButtonMapping) golinker.ButtonMapping {
	out := golinker.ButtonMapping{Entries: make([]golinker.ButtonMappingEntry, len(mapping.Entries))}
	for i, entry := range mapping.Entries {
		out.Entries[i] = golinker.ButtonMappingEntry{
			Input:  toGoLinkerButton(entry.Input),
			Output: toGoLinkerButton(entry.Output),
		}
	}
	return out
}

func fromGoLinkerCurve(curve golinker.AnalogCurve) AnalogCurve {
	return AnalogCurve(curve)
}

func toGoLinkerCurve(curve AnalogCurve) golinker.AnalogCurve {
	return golinker.AnalogCurve(curve)
}

func fromGoLinkerJoysticks(joysticks golinker.Joysticks) Joysticks {
	convertSide := func(side golinker.JoystickSide) JoystickSide {
		return JoystickSide{
			Center:   side.Center,
			Range:    side.Range,
			Curve:    fromGoLinkerCurve(side.Curve),
			ReverseX: side.ReverseX,
			ReverseY: side.ReverseY,
		}
	}
	return Joysticks{
		Left:     convertSide(joysticks.Left),
		Right:    convertSide(joysticks.Right),
		Exchange: joysticks.Exchange,
	}
}

func toGoLinkerJoysticks(joysticks Joysticks) golinker.Joysticks {
	convertSide := func(side JoystickSide) golinker.JoystickSide {
		return golinker.JoystickSide{
			Center:   side.Center,
			Range:    side.Range,
			Curve:    toGoLinkerCurve(side.Curve),
			ReverseX: side.ReverseX,
			ReverseY: side.ReverseY,
		}
	}
	return golinker.Joysticks{
		Left:     convertSide(joysticks.Left),
		Right:    convertSide(joysticks.Right),
		Exchange: joysticks.Exchange,
	}
}

func fromGoLinkerTriggers(triggers golinker.Triggers) Triggers {
	convertSide := func(side golinker.TriggerSide) TriggerSide {
		return TriggerSide{
			Center: side.Center,
			Range:  side.Range,
			Curve:  fromGoLinkerCurve(side.Curve),
		}
	}
	return Triggers{
		Left:     convertSide(triggers.Left),
		Right:    convertSide(triggers.Right),
		Exchange: triggers.Exchange,
	}
}

func toGoLinkerTriggers(triggers Triggers) golinker.Triggers {
	convertSide := func(side TriggerSide) golinker.TriggerSide {
		return golinker.TriggerSide{
			Center: side.Center,
			Range:  side.Range,
			Curve:  toGoLinkerCurve(side.Curve),
		}
	}
	return golinker.Triggers{
		Left:     convertSide(triggers.Left),
		Right:    convertSide(triggers.Right),
		Exchange: triggers.Exchange,
	}
}

func fromGoLinkerTurboMode(mode golinker.TurboMode) TurboMode {
	switch mode {
	case golinker.TurboModeManual:
		return TurboModeManual
	case golinker.TurboModeAuto:
		return TurboModeAuto
	default:
		return TurboModeOff
	}
}

func toGoLinkerTurboMode(mode TurboMode) golinker.TurboMode {
	switch mode {
	case TurboModeManual:
		return golinker.TurboModeManual
	case TurboModeAuto:
		return golinker.TurboModeAuto
	default:
		return golinker.TurboModeOff
	}
}

func fromGoLinkerTurboMapping(mapping golinker.TurboMapping) TurboMapping {
	out := TurboMapping{
		Entries: make([]TurboMappingEntry, len(mapping.Entries)),
		Speed:   TurboSpeed(mapping.Speed),
	}
	for i, entry := range mapping.Entries {
		out.Entries[i] = TurboMappingEntry{
			Button: fromGoLinkerButton(entry.Button),
			Mode:   fromGoLinkerTurboMode(entry.Mode),
		}
	}
	return out
}

func toGoLinkerTurboMapping(mapping TurboMapping) golinker.TurboMapping {
	out := golinker.TurboMapping{
		Entries: make([]golinker.TurboMappingEntry, len(mapping.Entries)),
		Speed:   golinker.TurboSpeed(mapping.Speed),
	}
	for i, entry := range mapping.Entries {
		out.Entries[i] = golinker.TurboMappingEntry{
			Button: toGoLinkerButton(entry.Button),
			Mode:   toGoLinkerTurboMode(entry.Mode),
		}
	}
	return out
}

func fromGoLinkerVibration(vibration golinker.Vibration) Vibration {
	out := Vibration{
		Motors:           make([]Motor, len(vibration.Motors)),
		ShutdownAfter:    vibration.ShutdownAfter,
		ShutdownInfinite: vibration.ShutdownInfinite,
	}
	for i, motor := range vibration.Motors {
		out.Motors[i] = Motor{Percent: motor.Percent}
	}
	return out
}

func toGoLinkerVibration(vibration Vibration) golinker.Vibration {
	out := golinker.Vibration{
		Motors:           make([]golinker.Motor, len(vibration.Motors)),
		ShutdownAfter:    vibration.ShutdownAfter,
		ShutdownInfinite: vibration.ShutdownInfinite,
	}
	for i, motor := range vibration.Motors {
		out.Motors[i] = golinker.Motor{Percent: motor.Percent}
	}
	return out
}

func fromGoLinkerLighting(lighting golinker.Lighting) Lighting {
	return Lighting{
		Color: RGB{
			R: lighting.Color.R,
			G: lighting.Color.G,
			B: lighting.Color.B,
		},
		Breathing:  lighting.Breathing,
		Brightness: lighting.Brightness,
		Speed:      lighting.Speed,
	}
}

func toGoLinkerLighting(lighting Lighting) golinker.Lighting {
	return golinker.Lighting{
		Color: golinker.RGB{
			R: lighting.Color.R,
			G: lighting.Color.G,
			B: lighting.Color.B,
		},
		Breathing:  lighting.Breathing,
		Brightness: lighting.Brightness,
		Speed:      lighting.Speed,
	}
}

func fromGoLinkerLightingZones(zones golinker.LightingZones) []Lighting {
	out := make([]Lighting, len(zones.Entries))
	for i, entry := range zones.Entries {
		out[i] = fromGoLinkerLighting(entry)
	}
	return out
}

func toGoLinkerLightingZones(lights []Lighting) golinker.LightingZones {
	entries := make([]golinker.Lighting, len(lights))
	for i, light := range lights {
		entries[i] = toGoLinkerLighting(light)
	}
	return golinker.LightingZones{Entries: entries}
}

func fromGoLinkerStickDirection(direction golinker.StickDirection) StickDirection {
	switch direction {
	case golinker.StickUp:
		return StickUp
	case golinker.StickUpRight:
		return StickUpRight
	case golinker.StickRight:
		return StickRight
	case golinker.StickDownRight:
		return StickDownRight
	case golinker.StickDown:
		return StickDown
	case golinker.StickDownLeft:
		return StickDownLeft
	case golinker.StickLeft:
		return StickLeft
	case golinker.StickUpLeft:
		return StickUpLeft
	default:
		return StickNeutral
	}
}

func toGoLinkerStickDirection(direction StickDirection) golinker.StickDirection {
	switch direction {
	case StickUp:
		return golinker.StickUp
	case StickUpRight:
		return golinker.StickUpRight
	case StickRight:
		return golinker.StickRight
	case StickDownRight:
		return golinker.StickDownRight
	case StickDown:
		return golinker.StickDown
	case StickDownLeft:
		return golinker.StickDownLeft
	case StickLeft:
		return golinker.StickLeft
	case StickUpLeft:
		return golinker.StickUpLeft
	default:
		return golinker.StickNeutral
	}
}

func fromGoLinkerMacro(macro golinker.Macro) Macro {
	out := Macro{
		Loop:   macro.Loop,
		Repeat: macro.Repeat,
		Steps:  make([]MacroStep, len(macro.Steps)),
	}
	for i, step := range macro.Steps {
		out.Steps[i] = MacroStep{
			Duration:   step.Duration,
			Pause:      step.Pause,
			Buttons:    fromGoLinkerButtons(step.Buttons),
			LeftStick:  fromGoLinkerStickDirection(step.LeftStick),
			RightStick: fromGoLinkerStickDirection(step.RightStick),
		}
	}
	return out
}

func toGoLinkerMacro(macro Macro) golinker.Macro {
	out := golinker.Macro{
		Loop:   macro.Loop,
		Repeat: macro.Repeat,
		Steps:  make([]golinker.MacroStep, len(macro.Steps)),
	}
	for i, step := range macro.Steps {
		out.Steps[i] = golinker.MacroStep{
			Duration:   step.Duration,
			Pause:      step.Pause,
			Buttons:    toGoLinkerButtons(step.Buttons),
			LeftStick:  toGoLinkerStickDirection(step.LeftStick),
			RightStick: toGoLinkerStickDirection(step.RightStick),
		}
	}
	return out
}

func fromGoLinkerMacros(macros golinker.Macros) []MacroSlot {
	out := make([]MacroSlot, len(macros.Entries))
	for i, entry := range macros.Entries {
		out[i] = MacroSlot{
			Button: fromGoLinkerButton(entry.Button),
			Macro:  fromGoLinkerMacro(entry.Macro),
		}
	}
	return out
}
