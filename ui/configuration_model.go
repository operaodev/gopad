// Configuration model: editable draft, saved baseline, async load/write and section dispatch.
package ui

import (
	"context"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/internal/controller"
	"github.com/operaodev/gopad/locales"
	"reflect"
	"time"
)

// ModelProps wires the configuration editors to the app without importing the
// app model. Every callback reads live app state.
type ModelProps struct {
	CX           *core.Scope
	State        *core.Signal[*State]
	Session      func() controller.Session
	DeviceName   func() string
	Capabilities func() *ControllerCapabilities
	Layout       func() Layout
	Section      func() Section
}

// Model owns the configuration editor state and the transient input used by
// the analog, button-capture and rumble previews.
type Model struct {
	cx *core.Scope

	state *core.Signal[*State]

	sessionFn      func() controller.Session
	deviceNameFn   func() string
	capabilitiesFn func() *ControllerCapabilities
	layoutFn       func() Layout
	sectionFn      func() Section

	configurationToken uint64

	stickInput  *core.Signal[stickInputState]
	stickStop   func()
	stickGameID int
	stickEpoch  uint64

	buttonStop   func()
	buttonGameID int
	buttonEpoch  uint64

	macroPreviewRef      *core.Ref
	macroPreviewOffset   *core.Signal[core.Points]
	macroPreviewViewport *core.Signal[core.Points]
}

// NewModel creates the configuration model and its live-input signal.
func NewModel(props ModelProps) *Model {
	return &Model{
		cx:                   props.CX,
		state:                props.State,
		sessionFn:            props.Session,
		deviceNameFn:         props.DeviceName,
		capabilitiesFn:       props.Capabilities,
		layoutFn:             props.Layout,
		sectionFn:            props.Section,
		stickInput:           core.NewSignal(props.CX, stickInputState{}),
		stickGameID:          -1,
		buttonGameID:         -1,
		macroPreviewRef:      &core.Ref{},
		macroPreviewOffset:   core.NewSignal(props.CX, core.Points(0)),
		macroPreviewViewport: core.NewSignal(props.CX, core.Points(0)),
	}
}

func (m *Model) session() controller.Session {
	if m.sessionFn == nil {
		return nil
	}
	return m.sessionFn()
}

func (m *Model) deviceName() string {
	if m.deviceNameFn == nil {
		return "?"
	}
	return m.deviceNameFn()
}

func (m *Model) capabilities() *ControllerCapabilities {
	if m.capabilitiesFn == nil {
		return &ControllerCapabilities{}
	}
	caps := m.capabilitiesFn()
	if caps == nil {
		return &ControllerCapabilities{}
	}
	return caps
}

func (m *Model) layout() Layout {
	if m.layoutFn == nil {
		return LayoutXbox
	}
	return m.layoutFn()
}

func (m *Model) section() Section {
	if m.sectionFn == nil {
		return SectionSticks
	}
	return m.sectionFn()
}

// StopTracking ends every animation frame and pending slider commit owned by
// the configuration UI.
func (m *Model) StopTracking() {
	m.StopStickTracking()
	m.StopButtonCapture()
}

// StopButtonCapture is the public entry point used when the app leaves the
// configuration section.
func (m *Model) StopButtonCapture() {
	m.stopButtonCapture()
}

type Section uint8

const (
	SectionSticks Section = iota
	SectionButtons
	SectionTriggers
	SectionMotors
	SectionTurbo
	SectionLights
	SectionMacros
)

// MacroLayout is the ordered list of buttons offered by the macro editor.
type MacroLayout []Button

// Snapshot is one complete set of editable controller values.
type Snapshot struct {
	Buttons   ButtonMapping
	Sticks    Joysticks
	Triggers  Triggers
	Vibration Vibration
	Turbo     TurboMapping
	Lights    []Lighting
	Macros    map[int]Macro
	Layout    MacroLayout
}

// State holds the saved baseline and the editable draft.
type State struct {
	Loading bool
	Loaded  bool
	Saving  bool
	Error   string
	Message string

	Saved Snapshot
	Draft Snapshot

	SelectedMacro     int
	SelectedMacroStep int
	EditingMacroStep  int
	DeletingMacroStep int
	MacroAddAnother   bool
	ClearingMacro     bool
	SelectedLight     int
	PickingButton     int
	PickingList       bool
}

func NewState() *State {
	return &State{
		PickingButton:     -1,
		EditingMacroStep:  -1,
		DeletingMacroStep: -1,
	}
}

// Configuration returns the editable state, creating an empty one when the
// signal has not been seeded yet.
func (m *Model) Configuration() *State {
	state := m.state.Get()
	if state == nil {
		return NewState()
	}
	return state
}

// Update clones the state before changing it so every reader sees a new value
// and re-renders.
func (m *Model) Update(change func(*State)) {
	state := *m.Configuration()
	state.Saved = cloneSnapshot(state.Saved)
	state.Draft = cloneSnapshot(state.Draft)
	change(&state)
	m.state.Set(&state)
}

func (m *Model) UpdateDraft(change func(*Snapshot)) {
	m.Update(func(state *State) {
		state.Message = ""
		state.Error = ""
		change(&state.Draft)
	})
}

func cloneSnapshot(in Snapshot) Snapshot {
	out := in
	out.Buttons = cloneButtonMapping(in.Buttons)
	out.Vibration = cloneVibration(in.Vibration)
	out.Turbo = cloneTurboMapping(in.Turbo)
	out.Lights = append([]Lighting(nil), in.Lights...)
	out.Layout = append(MacroLayout(nil), in.Layout...)
	out.Macros = cloneMacros(in.Macros)
	return out
}

func cloneButtonMapping(in ButtonMapping) ButtonMapping {
	return ButtonMapping{
		Entries: append([]ButtonMappingEntry(nil), in.Entries...),
	}
}

func cloneTurboMapping(in TurboMapping) TurboMapping {
	out := in
	out.Entries = append([]TurboMappingEntry(nil), in.Entries...)
	return out
}

func cloneVibration(in Vibration) Vibration {
	out := in
	out.Motors = append([]Motor(nil), in.Motors...)
	return out
}

func cloneMacros(in map[int]Macro) map[int]Macro {
	out := make(map[int]Macro, len(in))
	for slot, macro := range in {
		out[slot] = cloneMacro(macro)
	}
	return out
}

func cloneMacro(in Macro) Macro {
	out := in
	out.Steps = make([]MacroStep, len(in.Steps))
	for i, step := range in.Steps {
		out.Steps[i] = MacroStep{
			Duration:   step.Duration,
			Pause:      step.Pause,
			Buttons:    append([]Button(nil), step.Buttons...),
			LeftStick:  step.LeftStick,
			RightStick: step.RightStick,
		}
	}
	return out
}

func supportedSections(caps *ControllerCapabilities) []controller.SectionID {
	all := controller.Sections()
	out := make([]controller.SectionID, 0, len(all))
	for _, section := range all {
		if caps == nil || caps.Supports(section) {
			out = append(out, section)
		}
	}
	return out
}

func snapshotFromValues(values []Value, caps *ControllerCapabilities) Snapshot {
	snapshot := Snapshot{Layout: defaultMacroLayout()}
	for _, value := range values {
		switch typed := value.(type) {
		case *ButtonMapping:
			snapshot.Buttons = *typed.Clone().(*ButtonMapping)
		case *Joysticks:
			snapshot.Sticks = *typed
		case *Triggers:
			snapshot.Triggers = *typed
		case *Vibration:
			snapshot.Vibration = *typed.Clone().(*Vibration)
		case *TurboMapping:
			snapshot.Turbo = *typed.Clone().(*TurboMapping)
		case *LightingZones:
			snapshot.Lights = append([]Lighting(nil), typed.Entries...)
		case *Macros:
			snapshot.Macros = map[int]Macro{}
			for _, entry := range typed.Entries {
				snapshot.Macros[entry.Slot] = cloneMacro(entry.Macro)
			}
		}
	}
	if snapshot.Macros == nil {
		snapshot.Macros = map[int]Macro{}
	}
	for _, slot := range supportedMacroSlots(caps) {
		if _, ok := snapshot.Macros[slot]; !ok {
			snapshot.Macros[slot] = newMacro(slot)
		}
	}
	return snapshot
}

func supportedMacroSlots(caps *ControllerCapabilities) []int {
	if caps == nil {
		return nil
	}
	return caps.WritableMacroSlots()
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

func defaultMacroLayout() MacroLayout {
	return MacroLayout{
		ButtonA, ButtonB, ButtonX, ButtonY,
		ButtonL1, ButtonR1, ButtonL2, ButtonR2,
		ButtonUp, ButtonDown, ButtonLeft, ButtonRight,
		ButtonPlus, ButtonMinus, ButtonL3, ButtonR3,
	}
}

func newMacro(slot int) Macro {
	return Macro{
		Steps: []MacroStep{{
			Duration: 20 * time.Millisecond,
			Pause:    20 * time.Millisecond,
		}},
	}
}

func (m *Model) Ensure() {
	state := m.Configuration()
	if state.Loading || state.Loaded {
		return
	}
	session := m.session()
	if session == nil {
		if state.Error == "" {
			m.Update(func(state *State) {
				state.Error = ErrNotConnected.Error()
			})
		}
		return
	}

	m.configurationToken++
	token := m.configurationToken
	caps := m.capabilities()
	m.Update(func(state *State) {
		state.Loading = true
		state.Error = ""
		state.Message = ""
	})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		values, err := session.ReadSections(ctx, supportedSections(caps))
		m.cx.Post(func() {
			if token != m.configurationToken {
				return
			}
			if err != nil {
				m.Update(func(state *State) {
					state.Loading = false
					state.Error = err.Error()
				})
				return
			}
			snapshot := snapshotFromValues(values, caps)
			draft := cloneSnapshot(snapshot)
			normalizeMacroPauses(&draft)
			m.Update(func(state *State) {
				state.Loading = false
				state.Loaded = true
				state.Error = ""
				state.Saved = cloneSnapshot(snapshot)
				state.Draft = draft
				state.SelectedMacro = firstMacroSlot(snapshot.Macros)
				state.SelectedMacroStep = 0
				state.EditingMacroStep = -1
				state.DeletingMacroStep = -1
				state.SelectedLight = 0
				state.PickingButton = -1
				state.PickingList = false
			})
		})
	}()
}

// normalizeMacroPauses upgrades macros written by older GoPad builds. Those
// builds encoded durations big-endian, so a 20 ms step reads as 0x0400 ticks =
// 5120 ms with the corrected little-endian parser. It also gives every button
// event a release pause so the firmware lets go of the button.
func normalizeMacroPauses(snapshot *Snapshot) {
	for slot, macro := range snapshot.Macros {
		if macroHasLegacyDurations(macro) {
			for i := range macro.Steps {
				macro.Steps[i].Duration = legacySwapDuration(macro.Steps[i].Duration)
				macro.Steps[i].Pause = legacySwapDuration(macro.Steps[i].Pause)
			}
		}
		for i := range macro.Steps {
			if macro.Steps[i].Pause < 20*time.Millisecond {
				macro.Steps[i].Pause = 20 * time.Millisecond
			}
		}
		if macro.Loop {
			if macro.Repeat < 5*time.Millisecond || macro.Repeat%(5*time.Millisecond) != 0 || macro.Repeat > 4095*5*time.Millisecond {
				macro.Repeat = 500 * time.Millisecond
			}
		} else {
			macro.Repeat = 0
		}
		snapshot.Macros[slot] = macro
	}
}

func macroHasLegacyDurations(macro Macro) bool {
	found := false
	for _, step := range macro.Steps {
		if !macroStepActive(step) {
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

func firstMacroSlot(macros map[int]Macro) int {
	best, ok := 0, false
	for slot := range macros {
		if !ok || slot < best {
			best, ok = slot, true
		}
	}
	return best
}

func (m *Model) Reset() {
	m.configurationToken++
	m.state.Set(NewState())
}

func (m *Model) Dirty(section Section) bool {
	state := m.Configuration()
	switch section {
	case SectionButtons:
		return !reflect.DeepEqual(state.Draft.Buttons, state.Saved.Buttons)
	case SectionSticks:
		return !reflect.DeepEqual(state.Draft.Sticks, state.Saved.Sticks)
	case SectionTriggers:
		return !reflect.DeepEqual(state.Draft.Triggers, state.Saved.Triggers)
	case SectionMotors:
		return !reflect.DeepEqual(state.Draft.Vibration, state.Saved.Vibration)
	case SectionTurbo:
		return !reflect.DeepEqual(state.Draft.Turbo, state.Saved.Turbo)
	case SectionLights:
		return !reflect.DeepEqual(state.Draft.Lights, state.Saved.Lights)
	case SectionMacros:
		return !reflect.DeepEqual(
			state.Draft.Macros[state.SelectedMacro],
			state.Saved.Macros[state.SelectedMacro],
		)
	default:
		return false
	}
}

func (m *Model) Valid(section Section) bool {
	state := m.Configuration()
	switch section {
	case SectionButtons:
		return len(state.Draft.Buttons.Entries) > 0
	case SectionSticks:
		return validAnalogCurve(state.Draft.Sticks.Left.Curve) &&
			validAnalogCurve(state.Draft.Sticks.Right.Curve)
	case SectionTriggers:
		return validAnalogCurve(state.Draft.Triggers.Left.Curve) &&
			validAnalogCurve(state.Draft.Triggers.Right.Curve)
	case SectionMotors:
		vibration := state.Draft.Vibration
		if len(vibration.Motors) == 0 {
			return false
		}
		for _, motor := range vibration.Motors {
			if motor.Percent < 0 || motor.Percent > 1 {
				return false
			}
		}
		return vibration.ShutdownInfinite || vibration.ShutdownAfter >= 0
	case SectionTurbo:
		return len(state.Draft.Turbo.Entries) > 0
	case SectionLights:
		return len(state.Draft.Lights) > 0
	case SectionMacros:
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
func validAnalogCurve(curve AnalogCurve) bool {
	return curve.Valid()
}

func validMacro(macro Macro) bool {
	if len(macro.Steps) == 0 || len(macro.Steps) > 16 {
		return false
	}
	if macro.Loop {
		if macro.Repeat < 5*time.Millisecond ||
			macro.Repeat%(5*time.Millisecond) != 0 ||
			macro.Repeat > 4095*5*time.Millisecond {
			return false
		}
	} else if macro.Repeat != 0 {
		return false
	}
	active := 0
	for _, step := range macro.Steps {
		if macroStepActive(step) {
			active++
		}
		if step.LeftStick > StickUpLeft || step.RightStick > StickUpLeft {
			return false
		}
		if step.Duration < 20*time.Millisecond ||
			step.Duration%(5*time.Millisecond) != 0 ||
			step.Duration > 65535*5*time.Millisecond {
			return false
		}
		if step.Pause < 20*time.Millisecond ||
			step.Pause%(5*time.Millisecond) != 0 ||
			step.Pause > 65535*5*time.Millisecond {
			return false
		}
	}
	return active > 0
}

// compactMacroSteps drops empty frames that are not a pause before a button
// frame. An empty frame immediately before a frame with buttons is meaningful:
// it delays that next action. Trailing and consecutive empty frames are noise.
func compactMacroSteps(steps []MacroStep) []MacroStep {
	out := make([]MacroStep, 0, len(steps))
	for i, step := range steps {
		if !macroStepActive(step) {
			if i+1 >= len(steps) || !macroStepActive(steps[i+1]) {
				continue
			}
		}
		out = append(out, step)
	}
	if len(out) == 0 {
		return []MacroStep{{Duration: 20 * time.Millisecond, Pause: 20 * time.Millisecond}}
	}
	return out
}

// macroStepActive reports whether a step presses buttons or moves a stick.
func macroStepActive(step MacroStep) bool {
	return len(step.Buttons) > 0 ||
		step.LeftStick != StickNeutral ||
		step.RightStick != StickNeutral
}

func (m *Model) Save(section Section) {
	state := m.Configuration()
	if state.Saving || !state.Loaded || !m.Dirty(section) || !m.Valid(section) {
		return
	}
	session := m.session()
	if session == nil {
		m.Update(func(state *State) {
			state.Error = "controller session is not available"
		})
		return
	}

	token := m.configurationToken
	macroSlot := state.SelectedMacro
	value := configurationForSection(state.Draft, section, macroSlot)
	if macroValue, ok := value.(*controller.MacroSlot); ok {
		for _, info := range m.capabilities().MacroInfos {
			if info.ID == macroSlot {
				macroValue.Button = info.Button
				break
			}
		}
	}
	draft := cloneSnapshot(state.Draft)
	m.Update(func(state *State) {
		state.Saving = true
		state.Error = ""
		state.Message = ""
	})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := session.Write(ctx, value)
		m.cx.Post(func() {
			if token != m.configurationToken {
				return
			}
			m.Update(func(state *State) {
				state.Saving = false
				if err != nil {
					state.Error = err.Error()
					return
				}
				if section == SectionMacros {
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

func configurationForSection(snapshot Snapshot, section Section, macroSlot int) controller.Value {
	switch section {
	case SectionButtons:
		buttons := cloneButtonMapping(snapshot.Buttons)
		return &buttons
	case SectionSticks:
		sticks := snapshot.Sticks
		return &sticks
	case SectionTriggers:
		triggers := snapshot.Triggers
		return &triggers
	case SectionMotors:
		vibration := cloneVibration(snapshot.Vibration)
		return &vibration
	case SectionTurbo:
		turbo := cloneTurboMapping(snapshot.Turbo)
		return &turbo
	case SectionLights:
		return &controller.LightingZones{Entries: append([]Lighting(nil), snapshot.Lights...)}
	case SectionMacros:
		macro := cloneMacro(snapshot.Macros[macroSlot])
		macro.Steps = compactMacroSteps(macro.Steps)
		return &controller.MacroSlot{Slot: macroSlot, Macro: macro}
	default:
		return nil
	}
}

func copyConfigurationSection(dst *Snapshot, src Snapshot, section Section, macroSlot int) {
	switch section {
	case SectionButtons:
		dst.Buttons = cloneButtonMapping(src.Buttons)
	case SectionSticks:
		dst.Sticks = src.Sticks
	case SectionTriggers:
		dst.Triggers = src.Triggers
	case SectionMotors:
		dst.Vibration = cloneVibration(src.Vibration)
	case SectionTurbo:
		dst.Turbo = cloneTurboMapping(src.Turbo)
	case SectionLights:
		dst.Lights = append([]Lighting(nil), src.Lights...)
	case SectionMacros:
		if dst.Macros == nil {
			dst.Macros = map[int]Macro{}
		}
		dst.Macros[macroSlot] = cloneMacro(src.Macros[macroSlot])
	}
}

func (m *Model) ResetSection(section Section) {
	m.Update(func(state *State) {
		state.Message = ""
		state.Error = ""
		state.PickingButton = -1
		state.PickingList = false
		state.EditingMacroStep = -1
		state.DeletingMacroStep = -1
		switch section {
		case SectionButtons:
			state.Draft.Buttons = cloneButtonMapping(state.Saved.Buttons)
		case SectionSticks:
			state.Draft.Sticks = state.Saved.Sticks
		case SectionTriggers:
			state.Draft.Triggers = state.Saved.Triggers
		case SectionMotors:
			state.Draft.Vibration = cloneVibration(state.Saved.Vibration)
		case SectionTurbo:
			state.Draft.Turbo = cloneTurboMapping(state.Saved.Turbo)
		case SectionLights:
			state.Draft.Lights = append([]Lighting(nil), state.Saved.Lights...)
		case SectionMacros:
			macro, ok := state.Saved.Macros[state.SelectedMacro]
			if !ok {
				macro = newMacro(state.SelectedMacro)
			}
			state.Draft.Macros[state.SelectedMacro] = cloneMacro(macro)
		}
	})
}

// Editor renders the section editor, the loading card or the retry action.
func (m *Model) Editor(section Section) core.Node {
	state := m.Configuration()

	switch {
	case state.Loading:
		return m.loadingCard(locales.ConfigLoading(m.cx))
	case !state.Loaded:
		if state.Error != "" {
			return core.View{
				Class: "flex flex-col gap-3",
				Children: []core.Node{
					m.loadingCard(locales.ConfigUnavailable(m.cx) + " " + state.Error),
					core.View{
						Class: "flex justify-end",
						Children: []core.Node{
							m.configActionButton("config-retry", locales.ConfigRetry(m.cx), false, false, m.Ensure),
						},
					},
				},
			}
		}
		return m.loadingCard(locales.ConfigLoading(m.cx))
	}

	if feature, ok := featureForSection(section); ok && feature.Editor != nil {
		return feature.Editor(m, state)
	}
	return core.Group(nil)
}
