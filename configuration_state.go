package main

import (
	"context"
	"reflect"
	"time"

	"github.com/operaodev/gopad/services"
)

type configSection uint8

const (
	configSticks configSection = iota
	configButtons
	configTriggers
	configMotors
	configTurbo
	configLights
	configMacros
)

// configurationSnapshot is one complete set of editable controller values.
type configurationSnapshot struct {
	Buttons  services.ButtonMappings
	Sticks   services.StickSettings
	Triggers services.TriggerSettings
	Motors   services.MotorConfig
	Turbo    services.TurboSettings
	Lights   []services.Light
	Macros   map[int]services.Macro
	Layout   services.MacroLayout
}

// configurationState holds the saved baseline and the editable draft.
type configurationState struct {
	Loading bool
	Loaded  bool
	Saving  bool
	Error   string
	Message string

	Saved configurationSnapshot
	Draft configurationSnapshot

	SelectedMacro     int
	SelectedMacroStep int
	SelectedLight     int
	PickingButton     int
	PickingGlobal     int
}

func newConfigurationState() *configurationState {
	return &configurationState{
		PickingButton: -1,
		PickingGlobal: -1,
	}
}

func (m *appModel) configurationSectionForScreen() configSection {
	switch m.screen.Get() {
	case screenConfigureButtons:
		return configButtons
	case screenConfigureTriggers:
		return configTriggers
	case screenConfigureVibration:
		return configMotors
	case screenConfigureTurbo:
		return configTurbo
	case screenConfigureLights:
		return configLights
	case screenConfigureMacros:
		return configMacros
	default:
		return configSticks
	}
}

func (m *appModel) configuration() *configurationState {
	state := m.configurationSignal.Get()
	if state == nil {
		return newConfigurationState()
	}
	return state
}

// updateConfiguration clones the state before changing it so every reader sees
// a new value and re-renders.
func (m *appModel) updateConfiguration(change func(*configurationState)) {
	state := *m.configuration()
	state.Saved = cloneConfigurationSnapshot(state.Saved)
	state.Draft = cloneConfigurationSnapshot(state.Draft)
	change(&state)
	m.configurationSignal.Set(&state)
}

func (m *appModel) updateConfigurationDraft(change func(*configurationSnapshot)) {
	m.updateConfiguration(func(state *configurationState) {
		state.Message = ""
		state.Error = ""
		change(&state.Draft)
	})
}

func cloneConfigurationSnapshot(in configurationSnapshot) configurationSnapshot {
	out := in
	out.Buttons = cloneButtonMappings(in.Buttons)
	out.Turbo = cloneTurboSettings(in.Turbo)
	out.Lights = append([]services.Light(nil), in.Lights...)
	out.Layout = append(services.MacroLayout(nil), in.Layout...)
	out.Macros = cloneMacros(in.Macros)
	return out
}

func cloneButtonMappings(in services.ButtonMappings) services.ButtonMappings {
	return services.ButtonMappings{
		Pairs:    append([]services.ButtonMapping(nil), in.Pairs...),
		Physical: append([]services.KeyCode(nil), in.Physical...),
	}
}

func cloneTurboSettings(in services.TurboSettings) services.TurboSettings {
	out := in
	out.Supported = append([]services.KeyCode(nil), in.Supported...)
	out.Keys = append([]services.TurboKey(nil), in.Keys...)
	return out
}

func cloneMacros(in map[int]services.Macro) map[int]services.Macro {
	out := make(map[int]services.Macro, len(in))
	for slot, macro := range in {
		out[slot] = cloneMacro(macro)
	}
	return out
}

func cloneMacro(in services.Macro) services.Macro {
	out := in
	out.Layout = append(services.MacroLayout(nil), in.Layout...)
	out.Steps = make([]services.MacroStep, len(in.Steps))
	for i, step := range in.Steps {
		out.Steps[i] = services.MacroStep{
			Duration: step.Duration,
			Pause:    step.Pause,
			Buttons:  append([]services.KeyCode(nil), step.Buttons...),
		}
	}
	out.Raw = append([]byte(nil), in.Raw...)
	return out
}

func snapshotFromConfig(config *services.ControllerConfig, caps *services.ControllerCapabilities) configurationSnapshot {
	snapshot := configurationSnapshot{}
	if config == nil {
		config = &services.ControllerConfig{}
	}
	if config.Buttons != nil {
		snapshot.Buttons = cloneButtonMappings(*config.Buttons)
	}
	if config.Sticks != nil {
		snapshot.Sticks = *config.Sticks
	}
	if config.Triggers != nil {
		snapshot.Triggers = *config.Triggers
	}
	if config.Motors != nil {
		snapshot.Motors = *config.Motors
	}
	if config.Turbo != nil {
		snapshot.Turbo = cloneTurboSettings(*config.Turbo)
	}
	snapshot.Lights = append([]services.Light(nil), config.Lights...)
	snapshot.Layout = append(services.MacroLayout(nil), config.MacroLayout...)
	if len(snapshot.Layout) == 0 {
		snapshot.Layout = defaultMacroLayout()
	}
	snapshot.Macros = map[int]services.Macro{}
	for _, macro := range config.Macros {
		if len(macro.Layout) == 0 {
			macro.Layout = append(services.MacroLayout(nil), snapshot.Layout...)
		}
		snapshot.Macros[macro.Slot] = cloneMacro(macro)
	}
	for _, slot := range supportedMacroSlots(caps) {
		if _, ok := snapshot.Macros[slot]; !ok {
			snapshot.Macros[slot] = newMacro(slot, snapshot.Layout)
		}
	}
	return snapshot
}

func supportedMacroSlots(caps *services.ControllerCapabilities) []int {
	if caps == nil {
		return nil
	}
	if len(caps.MacroSlotIDs) > 0 {
		return append([]int(nil), caps.MacroSlotIDs...)
	}
	slots := make([]int, 0, len(caps.MacroNames))
	for _, name := range caps.MacroNames {
		if slot, ok := macroSlotFromName(name); ok {
			slots = append(slots, slot)
		}
	}
	if len(slots) == 0 && caps.MacroSlots > 0 {
		for slot := 0; slot < caps.MacroSlots && slot < 8; slot++ {
			slots = append(slots, slot)
		}
	}
	return slots
}

func macroSlotFromName(name string) (int, bool) {
	switch name {
	case "M1":
		return 0, true
	case "M2":
		return 1, true
	case "M3":
		return 2, true
	case "M4":
		return 3, true
	case "M5":
		return 4, true
	case "M6":
		return 5, true
	case "ML":
		return 6, true
	case "MR":
		return 7, true
	default:
		return 0, false
	}
}

func macroName(slot int) string {
	switch slot {
	case 0:
		return "M1"
	case 1:
		return "M2"
	case 2:
		return "M3"
	case 3:
		return "M4"
	case 4:
		return "M5"
	case 5:
		return "M6"
	case 6:
		return "ML"
	case 7:
		return "MR"
	default:
		return "?"
	}
}

func defaultMacroLayout() services.MacroLayout {
	return services.MacroLayout{
		services.KeyA, services.KeyB, services.KeyX, services.KeyY,
		services.KeyLB, services.KeyRB, services.KeyLT, services.KeyRT,
		services.KeyDpadUp, services.KeyDpadDown, services.KeyDpadLeft, services.KeyDpadRight,
		services.KeyStart, services.KeySelect, services.KeyL3, services.KeyR3,
	}
}

func newMacro(slot int, layout services.MacroLayout) services.Macro {
	return services.Macro{
		Slot:   slot,
		Layout: append(services.MacroLayout(nil), layout...),
		Steps: []services.MacroStep{{
			Duration: 20 * time.Millisecond,
			Pause:    20 * time.Millisecond,
		}},
	}
}

func (m *appModel) ensureControllerConfiguration() {
	state := m.configuration()
	if state.Loading || state.Loaded || m.protocol == nil {
		return
	}

	m.configurationToken++
	token := m.configurationToken
	session := m.protocol
	caps := m.controllerCapabilities()
	m.updateConfiguration(func(state *configurationState) {
		state.Loading = true
		state.Error = ""
		state.Message = ""
	})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		config, err := session.ReadConfig(ctx)
		m.cx.Post(func() {
			if token != m.configurationToken {
				return
			}
			if err != nil {
				m.updateConfiguration(func(state *configurationState) {
					state.Loading = false
					state.Error = err.Error()
				})
				return
			}
			snapshot := snapshotFromConfig(config, caps)
			draft := cloneConfigurationSnapshot(snapshot)
			normalizeMacroPauses(&draft)
			m.updateConfiguration(func(state *configurationState) {
				state.Loading = false
				state.Loaded = true
				state.Error = ""
				state.Saved = cloneConfigurationSnapshot(snapshot)
				state.Draft = draft
				state.SelectedMacro = firstMacroSlot(snapshot.Macros)
				state.SelectedMacroStep = 0
				state.SelectedLight = 0
				state.PickingButton = -1
				state.PickingGlobal = -1
			})
		})
	}()
}

// normalizeMacroPauses upgrades macros written by older GoPad builds. Those
// builds encoded durations big-endian, so a 20 ms step reads as 0x0400 ticks =
// 5120 ms with the corrected little-endian parser. It also gives every button
// event a release pause so the firmware lets go of the button.
func normalizeMacroPauses(snapshot *configurationSnapshot) {
	for slot, macro := range snapshot.Macros {
		if macroHasLegacyDurations(macro) {
			for i := range macro.Steps {
				macro.Steps[i].Duration = legacySwapDuration(macro.Steps[i].Duration)
				macro.Steps[i].Pause = legacySwapDuration(macro.Steps[i].Pause)
			}
		}
		for i := range macro.Steps {
			if len(macro.Steps[i].Buttons) > 0 && macro.Steps[i].Pause <= 0 {
				macro.Steps[i].Pause = 20 * time.Millisecond
			}
		}
		snapshot.Macros[slot] = macro
	}
}

func macroHasLegacyDurations(macro services.Macro) bool {
	found := false
	for _, step := range macro.Steps {
		if len(step.Buttons) == 0 {
			continue
		}
		units := int(step.Duration / (5 * time.Millisecond))
		if units < 256 || units%256 != 0 {
			return false
		}
		found = true
	}
	return found
}

func legacySwapDuration(value time.Duration) time.Duration {
	units := int(value / (5 * time.Millisecond))
	if units <= 0 || units > 65535 || units%256 != 0 {
		return value
	}
	swapped := (units&0xff)<<8 | units>>8
	if swapped < 4 {
		return value
	}
	return time.Duration(swapped) * 5 * time.Millisecond
}

func firstMacroSlot(macros map[int]services.Macro) int {
	best, ok := 0, false
	for slot := range macros {
		if !ok || slot < best {
			best, ok = slot, true
		}
	}
	return best
}

func (m *appModel) resetControllerConfiguration() {
	m.configurationToken++
	m.stopSliderCommits()
	m.configurationSignal.Set(newConfigurationState())
}

func (m *appModel) controllerCapabilities() *services.ControllerCapabilities {
	caps := m.capabilities.Get()
	if caps == nil {
		return &services.ControllerCapabilities{}
	}
	return caps
}

func (m *appModel) configurationDirty(section configSection) bool {
	state := m.configuration()
	switch section {
	case configButtons:
		return !reflect.DeepEqual(state.Draft.Buttons, state.Saved.Buttons)
	case configSticks:
		return !reflect.DeepEqual(state.Draft.Sticks, state.Saved.Sticks)
	case configTriggers:
		return !reflect.DeepEqual(state.Draft.Triggers, state.Saved.Triggers)
	case configMotors:
		return !reflect.DeepEqual(state.Draft.Motors, state.Saved.Motors)
	case configTurbo:
		return !reflect.DeepEqual(state.Draft.Turbo, state.Saved.Turbo)
	case configLights:
		return !reflect.DeepEqual(state.Draft.Lights, state.Saved.Lights)
	case configMacros:
		return !reflect.DeepEqual(
			state.Draft.Macros[state.SelectedMacro],
			state.Saved.Macros[state.SelectedMacro],
		)
	default:
		return false
	}
}

func (m *appModel) configurationValid(section configSection) bool {
	state := m.configuration()
	switch section {
	case configButtons:
		return len(state.Draft.Buttons.Pairs) > 0 &&
			len(state.Draft.Buttons.Pairs) == len(state.Draft.Buttons.Physical)
	case configSticks:
		return validAnalogCurve(state.Draft.Sticks.Left.Curve) &&
			validAnalogCurve(state.Draft.Sticks.Right.Curve)
	case configTriggers:
		return validAnalogCurve(state.Draft.Triggers.Left.Curve) &&
			validAnalogCurve(state.Draft.Triggers.Right.Curve)
	case configMotors:
		motor := state.Draft.Motors
		for _, value := range []int{motor.Left, motor.Right, motor.LeftShock, motor.RightShock} {
			if value < 0 || value > 255 {
				return false
			}
		}
		return true
	case configTurbo:
		return len(state.Draft.Turbo.Supported) > 0
	case configLights:
		return len(state.Draft.Lights) > 0
	case configMacros:
		macro := state.Draft.Macros[state.SelectedMacro]
		return validMacro(macro)
	default:
		return true
	}
}

// validAnalogCurve reports whether the two control points are ordered and the
// output starts at zero. A first point on the left edge with a positive output
// jumps the stick away from center as soon as it rests, which is what a bad
// preset used to write.
func validAnalogCurve(curve services.AnalogCurve) bool {
	return curve.Valid()
}

func validMacro(macro services.Macro) bool {
	if len(macro.Steps) == 0 || len(macro.Steps) > 16 {
		return false
	}
	for _, step := range macro.Steps {
		if step.Duration < 20*time.Millisecond ||
			step.Duration%(5*time.Millisecond) != 0 ||
			step.Duration > 65535*5*time.Millisecond {
			return false
		}
		if step.Pause < 0 ||
			step.Pause%(5*time.Millisecond) != 0 ||
			step.Pause > 65535*5*time.Millisecond {
			return false
		}
		// A zero pause is valid: golinker inserts the 20 ms release row needed
		// to let go of the buttons after the hold.

	}
	return true
}

// compactMacroSteps drops empty frames that are not a pause before a button
// frame. An empty frame immediately before a frame with buttons is meaningful:
// it delays that next action. Trailing and consecutive empty frames are noise.
func compactMacroSteps(steps []services.MacroStep) []services.MacroStep {
	out := make([]services.MacroStep, 0, len(steps))
	for i, step := range steps {
		if len(step.Buttons) == 0 {
			if i+1 >= len(steps) || len(steps[i+1].Buttons) == 0 {
				continue
			}
		}
		out = append(out, step)
	}
	if len(out) == 0 {
		return []services.MacroStep{{Duration: 20 * time.Millisecond, Pause: 20 * time.Millisecond}}
	}
	return out
}

func (m *appModel) saveControllerConfiguration() {
	section := m.configurationSectionForScreen()
	state := m.configuration()
	if state.Saving || !state.Loaded || !m.configurationDirty(section) || !m.configurationValid(section) {
		return
	}
	session := m.protocol
	if session == nil {
		m.updateConfiguration(func(state *configurationState) {
			state.Error = "controller session is not available"
		})
		return
	}

	token := m.configurationToken
	macroSlot := state.SelectedMacro
	config := configurationForSection(state.Draft, section, macroSlot)
	draft := cloneConfigurationSnapshot(state.Draft)
	m.updateConfiguration(func(state *configurationState) {
		state.Saving = true
		state.Error = ""
		state.Message = ""
	})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := session.ApplyConfig(ctx, config)
		m.cx.Post(func() {
			if token != m.configurationToken {
				return
			}
			m.updateConfiguration(func(state *configurationState) {
				state.Saving = false
				if err != nil {
					state.Error = err.Error()
					return
				}
				if section == configMacros {
					compacted := cloneMacro(draft.Macros[macroSlot])
					compacted.Steps = compactMacroSteps(compacted.Steps)
					draft.Macros[macroSlot] = compacted
					state.Draft.Macros[macroSlot] = cloneMacro(compacted)
					if state.SelectedMacroStep >= len(compacted.Steps) {
						state.SelectedMacroStep = len(compacted.Steps) - 1
					}
				}
				copyConfigurationSection(&state.Saved, draft, section, macroSlot)
				state.Message = "saved"
			})
		})
	}()
}

func configurationForSection(snapshot configurationSnapshot, section configSection, macroSlot int) services.ControllerConfig {
	switch section {
	case configButtons:
		buttons := cloneButtonMappings(snapshot.Buttons)
		return services.ControllerConfig{Buttons: &buttons}
	case configSticks:
		sticks := snapshot.Sticks
		return services.ControllerConfig{Sticks: &sticks}
	case configTriggers:
		triggers := snapshot.Triggers
		return services.ControllerConfig{Triggers: &triggers}
	case configMotors:
		motors := snapshot.Motors
		return services.ControllerConfig{Motors: &motors}
	case configTurbo:
		turbo := cloneTurboSettings(snapshot.Turbo)
		return services.ControllerConfig{Turbo: &turbo}
	case configLights:
		return services.ControllerConfig{Lights: append([]services.Light(nil), snapshot.Lights...)}
	case configMacros:
		macro := cloneMacro(snapshot.Macros[macroSlot])
		if len(macro.Layout) == 0 {
			macro.Layout = append(services.MacroLayout(nil), snapshot.Layout...)
		}
		// GoPad runs a macro once. The loop bytes were never decoded by
		// golinker, so writing a duration there made macros repeat unexpectedly.
		macro.Loop = 0
		macro.Steps = compactMacroSteps(macro.Steps)
		return services.ControllerConfig{Macros: []services.Macro{macro}}
	default:
		return services.ControllerConfig{}
	}
}

func copyConfigurationSection(dst *configurationSnapshot, src configurationSnapshot, section configSection, macroSlot int) {
	switch section {
	case configButtons:
		dst.Buttons = cloneButtonMappings(src.Buttons)
	case configSticks:
		dst.Sticks = src.Sticks
	case configTriggers:
		dst.Triggers = src.Triggers
	case configMotors:
		dst.Motors = src.Motors
	case configTurbo:
		dst.Turbo = cloneTurboSettings(src.Turbo)
	case configLights:
		dst.Lights = append([]services.Light(nil), src.Lights...)
	case configMacros:
		if dst.Macros == nil {
			dst.Macros = map[int]services.Macro{}
		}
		dst.Macros[macroSlot] = cloneMacro(src.Macros[macroSlot])
	}
}

func (m *appModel) resetConfigurationSection() {
	section := m.configurationSectionForScreen()
	m.stopSliderCommits()
	m.updateConfiguration(func(state *configurationState) {
		state.Message = ""
		state.Error = ""
		state.PickingButton = -1
		state.PickingGlobal = -1
		switch section {
		case configButtons:
			state.Draft.Buttons = cloneButtonMappings(state.Saved.Buttons)
		case configSticks:
			state.Draft.Sticks = state.Saved.Sticks
		case configTriggers:
			state.Draft.Triggers = state.Saved.Triggers
		case configMotors:
			state.Draft.Motors = state.Saved.Motors
		case configTurbo:
			state.Draft.Turbo = cloneTurboSettings(state.Saved.Turbo)
		case configLights:
			state.Draft.Lights = append([]services.Light(nil), state.Saved.Lights...)
		case configMacros:
			macro, ok := state.Saved.Macros[state.SelectedMacro]
			if !ok {
				macro = newMacro(state.SelectedMacro, state.Draft.Layout)
			}
			state.Draft.Macros[state.SelectedMacro] = cloneMacro(macro)
		}
	})
}
