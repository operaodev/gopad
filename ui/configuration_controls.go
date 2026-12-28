// Shared configuration controls, key vocabulary, live stick tracking and analog curves.
package ui

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/operaodev/gopad/locales"
	"math"
	"strconv"
	"time"
)

func (m *Model) Footer(state *State, section Section) core.Node {
	const (
		footerID    = "config-footer"
		resetID     = "config-reset"
		saveID      = "config-save"
		innerClass  = "mx-auto flex w-full max-w-6xl flex-wrap items-center justify-end gap-2 sm:gap-3"
		statusClass = "text-sm "
	)
	dirty := m.Dirty(section)
	valid := m.Valid(section)
	status := ""
	statusColor := textMutedClass
	switch {
	case state.Saving:
		status = locales.ConfigSaving(m.cx)
	case state.Error != "":
		status = state.Error
		statusColor = textDangerClass
	case !valid:
		status = locales.ConfigInvalid(m.cx)
		statusColor = textDangerClass
	case state.Message == "saved":
		status = locales.ConfigSaved(m.cx)
		statusColor = textSuccessClass
	case dirty:
		status = locales.ConfigUnsaved(m.cx)
		statusColor = TextPending
	}
	pending := dirty && valid && !state.Saving && state.Error == "" && state.Message != "saved"
	statusChildren := []core.Node{}
	if pending {
		statusChildren = append(statusChildren, core.View{Class: "size-1.5 shrink-0 rounded-full bg-[#e7a84e]"})
	}
	if state.Message == "saved" {
		statusChildren = append(statusChildren, core.Icon{Class: "size-3.5 shrink-0 " + TextSuccess, SVG: lucide.Check()})
	}
	statusChildren = append(statusChildren, core.Text{
		Class:       statusClass + statusColor,
		ContentFunc: func() string { return status },
	})
	actions := []core.Node{
		m.configActionButton(resetID, locales.ConfigReset(m.cx), false, !dirty || state.Saving, func() { m.ResetSection(section) }),
		m.configActionButton(saveID, locales.ConfigSave(m.cx), true, !dirty || !valid || state.Saving, func() { m.Save(section) }),
	}
	return core.View{
		TestID: footerID,
		Class:  footerClass,
		Style:  core.Style{PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}},
		Children: []core.Node{
			core.View{
				Class: innerClass,
				Children: append([]core.Node{core.View{
					Class:    "mr-auto flex min-w-0 items-center gap-2",
					Children: statusChildren,
				}}, actions...),
			},
		},
	}
}

func (m *Model) configDangerActionButton(testID, label string, press func()) core.Node {
	return base.Button{
		TestID: testID,
		Class:  configActionDangerClass,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

func (m *Model) configActionButton(testID, label string, primary, disabled bool, press func()) core.Node {
	class := configActionClass
	if primary {
		class = configActionPrimaryClass
	}
	if disabled {
		class += " " + disabledClass
	}
	return base.Button{
		TestID: testID,
		Class:  class,
		Disabled: func() bool {
			return disabled
		},
		Label: label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

// configIconActionButton is configActionButton with a leading icon.
func (m *Model) configIconActionButton(testID, label string, icon func() *core.SVG, primary, disabled bool, press func()) core.Node {
	const layoutClass = "inline-flex items-center gap-2"
	class := configActionClass + " " + layoutClass
	if primary {
		class = configActionPrimaryClass + " " + layoutClass
	}
	if disabled {
		class += " " + disabledClass
	}
	return base.Button{
		TestID: testID,
		Class:  class,
		Disabled: func() bool {
			return disabled
		},
		Label: label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Icon{
				Class: "size-4",
				SVG:   icon(),
			},
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

// configAnalogCard is configCard with its heading centered, as the analog
// editors place their stick or trigger under it.
func (m *Model) configAnalogCard(title, subtitle string, children ...core.Node) core.Node {
	const (
		cardClass   = panelClass + " flex flex-col gap-4 p-4 md:p-5"
		headerClass = "flex flex-col items-center gap-1 text-center"
	)
	return core.View{
		Class: cardClass,
		Children: append([]core.Node{
			core.View{
				Class: headerClass,
				Children: []core.Node{
					core.Text{
						Class:       sectionTitleClass,
						ContentFunc: func() string { return title },
					},
					core.Show{
						When: func() bool { return subtitle != "" },
						Then: func(*core.Scope) core.Node {
							return core.Text{
								Class:       mutedTextClass,
								ContentFunc: func() string { return subtitle },
							}
						},
					},
				},
			},
		}, children...),
	}
}

func (m *Model) configCard(title, subtitle string, children ...core.Node) core.Node {
	return m.configCardTrailing(title, subtitle, nil, children...)
}

// configCardTrailing is configCard with a node at the right of its heading.
func (m *Model) configCardTrailing(title, subtitle string, trailing core.Node, children ...core.Node) core.Node {
	const (
		cardClass   = panelClass + " flex flex-col gap-4 p-4 md:p-5"
		headerClass = "flex flex-col gap-1"
	)
	headerChildren := make([]core.Node, 0, 2)
	if title != "" {
		headerChildren = append(headerChildren, core.Text{
			Class:       sectionTitleClass,
			ContentFunc: func() string { return title },
		})
	}
	headerChildren = append(headerChildren, core.Show{
		When: func() bool { return subtitle != "" },
		Then: func(*core.Scope) core.Node {
			return core.Text{
				Class:       mutedTextClass,
				ContentFunc: func() string { return subtitle },
			}
		},
	})
	header := core.View{
		Class:    headerClass,
		Children: headerChildren,
	}
	var heading core.Node = header
	if trailing != nil {
		heading = core.View{
			Class: "flex items-start justify-between gap-3",
			Children: []core.Node{
				core.View{
					Class:    "min-w-0 flex-1 " + headerClass,
					Children: header.Children,
				},
				trailing,
			},
		}
	}
	return core.View{
		Class:    cardClass,
		Children: append([]core.Node{heading}, children...),
	}
}

func (m *Model) configSlider(testID, label string, value float64, min, max, step float64, format func(float64) string, onChange func(float64)) core.Node {
	const (
		rootClass   = "flex flex-col gap-2"
		headerClass = "flex items-center justify-between gap-3"
	)
	local := core.NewSignal(m.cx, value)
	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				Class: headerClass,
				Children: []core.Node{
					core.Text{
						Class:       rowTitleClass,
						ContentFunc: func() string { return label },
					},
					core.Text{
						Class:       badgeClass,
						ContentFunc: func() string { return format(local.Get()) },
					},
				},
			},
			benchSlider(benchSliderProps{
				testID:    testID,
				label:     label,
				value:     local.Get,
				min:       min,
				max:       max,
				step:      step,
				valueText: format,
				onChange: func(value float64) {
					local.Set(value)
				},
				onEnd: func(value, _ float64) {
					onChange(value)
				},
			}),
		},
	}
}

// configRangeSlider edits a low/high pair on one track, as KeyLinker does for
// a stick's or trigger's effective range. Low maps to Center and high maps to
// 100 - Range.
func (m *Model) configRangeSlider(testID string, low, high float64, format func(float64) string, onChange func(low, high float64)) core.Node {
	const (
		rootClass   = "flex flex-col gap-2"
		headerClass = "flex items-center justify-between gap-3"
		valuesClass = "flex items-center gap-2"
	)
	local := core.NewSignal(m.cx, configRangeValue{Low: low, High: high})
	centerLabel := locales.ConfigCenter(m.cx)
	rangeLabel := locales.ConfigRange(m.cx)
	label := centerLabel + " / " + rangeLabel
	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				Class: headerClass,
				Children: []core.Node{
					core.Text{
						Class:       rowTitleClass,
						ContentFunc: func() string { return label },
					},
					core.View{
						Class: valuesClass,
						Children: []core.Node{
							core.Text{
								Class:       badgeClass,
								ContentFunc: func() string { return format(local.Get().Low) },
							},
							core.Text{
								Class:       badgeClass,
								ContentFunc: func() string { return format(local.Get().High) },
							},
						},
					},
				},
			},
			benchSlider(benchSliderProps{
				testID:    testID,
				label:     label,
				lowLabel:  centerLabel,
				highLabel: rangeLabel,
				value:     func() float64 { return local.Get().Low },
				high:      func() float64 { return local.Get().High },
				onChange: func(value float64) {
					next := local.Get()
					next.Low = value
					local.Set(next)
				},
				onHighChange: func(value float64) {
					next := local.Get()
					next.High = value
					local.Set(next)
				},
				min:       0,
				max:       100,
				step:      1,
				valueText: format,
				onEnd: func(low, high float64) {
					onChange(low, high)
				},
			}),
		},
	}
}

type configRangeValue struct {
	Low  float64
	High float64
}

func (m *Model) configSwitch(testID, label string, value bool, onChange func(bool)) core.Node {
	const (
		rowClass   = "flex items-center justify-between gap-3 " + fieldRowClass + " px-3 py-2"
		trackBase  = "flex h-6 w-11 shrink-0 items-center rounded-full p-0.5 transition-colors "
		knobClass  = switchKnobClass
		knobWidth  = 20
		knobHeight = 20
	)
	trackClass := func() string {
		if value {
			return trackBase + "justify-end " + accentFillClass
		}
		return trackBase + "justify-start " + trackOffClass
	}
	return core.View{
		Class: rowClass,
		Children: []core.Node{
			core.Text{
				Class:       bodyTextClass,
				ContentFunc: func() string { return label },
			},
			core.View{
				TestID:    testID,
				Role:      core.RoleSwitch,
				Label:     label,
				Checked:   func() bool { return value },
				ClassFunc: trackClass,
				Style: core.Style{
					Width:  core.Pt(44),
					Height: core.Pt(24),
				},
				OnPress: func(core.PressEvent) {
					onChange(!value)
				},
				Children: []core.Node{
					core.View{
						Class: knobClass,
						Style: core.Style{
							Width:  core.Pt(knobWidth),
							Height: core.Pt(knobHeight),
						},
					},
				},
			},
		},
	}
}

// configCompactSwitch is a small inline helper toggle, not a configuration
// field: it has no bordered row and uses compact type and track sizes.
func (m *Model) configCompactSwitch(testID, label string, value bool, onChange func(bool)) core.Node {
	const (
		rowClass  = "inline-flex items-center gap-2 text-xs " + textMutedClass
		trackBase = "flex h-4 w-7 shrink-0 items-center rounded-full p-0.5 transition-colors "
		knobClass = "size-3 rounded-full bg-white shadow"
	)
	trackClass := func() string {
		if value {
			return trackBase + "justify-end " + accentFillClass
		}
		return trackBase + "justify-start " + trackOffClass
	}
	return core.View{
		Class: rowClass,
		Children: []core.Node{
			core.Text{
				Class:       "text-xs " + textMutedClass,
				ContentFunc: func() string { return label },
			},
			core.View{
				TestID:    testID,
				Role:      core.RoleSwitch,
				Label:     label,
				Checked:   func() bool { return value },
				ClassFunc: trackClass,
				Style: core.Style{
					Width:  core.Pt(28),
					Height: core.Pt(16),
				},
				OnPress: func(core.PressEvent) {
					onChange(!value)
				},
				Children: []core.Node{
					core.View{
						Class: knobClass,
					},
				},
			},
		},
	}
}

func (m *Model) configMiniButton(testID, label string, press func()) core.Node {
	return base.Button{
		TestID: testID,
		Class:  chipClass,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

func (m *Model) configIconButton(testID, label string, icon *core.SVG, press func()) core.Node {
	const iconClass = "size-4"
	return base.Button{
		TestID: testID,
		Class:  iconButtonClass,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   icon,
			},
		},
	}
}

func (m *Model) configDisabledIconButton(testID, label string, icon func() *core.SVG, disabled func() bool, press func()) core.Node {
	const (
		iconClass = "size-4"
	)
	return base.Button{
		TestID: testID,
		Class:  iconButtonClass,
		StyleFunc: func() core.Style {
			if disabled() {
				return core.Style{Opacity: core.Alpha(0.45)}
			}
			return core.Style{}
		},
		Label:    label,
		Disabled: disabled,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   icon(),
			},
		},
	}
}

func (m *Model) loadingCard(message string) core.Node {
	const (
		cardClass = panelClass + " flex items-center gap-3 p-5"
		iconClass = "size-5 " + textAccentClass
	)
	return core.View{
		Class: cardClass,
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   lucide.LoaderCircle(),
			},
			core.Text{
				Class:       mutedTextClass,
				ContentFunc: func() string { return message },
			},
		},
	}
}

// Layout is the physical button-label family drawn by the controller preview.
type Layout uint8

const (
	LayoutXbox Layout = iota
	LayoutNintendo
)

func gamepadOutputKeys() []Button {
	return []Button{
		ButtonA, ButtonB, ButtonX, ButtonY,
		ButtonL1, ButtonR1, ButtonL2, ButtonR2,
		ButtonUp, ButtonDown, ButtonLeft, ButtonRight,
		ButtonMinus, ButtonPlus, ButtonL3, ButtonR3,
		ButtonHome, ButtonL4, ButtonR4, ButtonL5, ButtonR5,
		ButtonML, ButtonMR,
	}
}

func specialOutputKeys() []Button {
	return []Button{ButtonSensor, ButtonNone}
}

// namedKeyNumbers preserves the stable numeric UI test IDs used across the
// configuration screens. They are presentation identifiers, not wire codes.
var namedKeyNumbers = map[Button]uint16{
	ButtonA:      0x01,
	ButtonB:      0x02,
	ButtonX:      0x03,
	ButtonY:      0x04,
	ButtonL1:     0x05,
	ButtonR1:     0x06,
	ButtonL2:     0x07,
	ButtonR2:     0x08,
	ButtonMinus:  0x09,
	ButtonPlus:   0x0a,
	ButtonL3:     0x0b,
	ButtonR3:     0x0c,
	ButtonDown:   0x0d,
	ButtonUp:     0x0e,
	ButtonRight:  0x0f,
	ButtonLeft:   0x10,
	ButtonHome:   0x11,
	ButtonL3D:    0x12,
	ButtonR3D:    0x13,
	ButtonL4:     0x14,
	ButtonR4:     0x15,
	ButtonL5:     0x16,
	ButtonR5:     0x17,
	ButtonML:     0x18,
	ButtonMR:     0x19,
	ButtonSensor: 0xdc,
	ButtonNone:   0x800,
}

// keyNumber returns the stable UI test identifier number for a button.
func keyNumber(key Button) uint16 {
	return namedKeyNumbers[key]
}

func keyName(key Button) string {
	switch key {
	case ButtonA:
		return "A"
	case ButtonB:
		return "B"
	case ButtonX:
		return "X"
	case ButtonY:
		return "Y"
	case ButtonL1:
		return "LB"
	case ButtonR1:
		return "RB"
	case ButtonL2:
		return "LT"
	case ButtonR2:
		return "RT"
	case ButtonMinus:
		return "Select"
	case ButtonPlus:
		return "Start"
	case ButtonL3:
		return "L3"
	case ButtonR3:
		return "R3"
	case ButtonDown:
		return "D-Pad ↓"
	case ButtonUp:
		return "D-Pad ↑"
	case ButtonRight:
		return "D-Pad →"
	case ButtonLeft:
		return "D-Pad ←"
	case ButtonHome:
		return "Home"
	case ButtonL3D:
		return "L3D"
	case ButtonR3D:
		return "R3D"
	case ButtonL4:
		return "L4"
	case ButtonR4:
		return "R4"
	case ButtonL5:
		return "L5"
	case ButtonR5:
		return "R5"
	case ButtonML:
		return "ML"
	case ButtonMR:
		return "MR"
	case ButtonSensor:
		return "Sensor"
	case ButtonNone:
		return "None"
	}
	if key == "" {
		return "—"
	}
	return string(key)
}

func containsKey(keys []Button, key Button) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

func toggleKey(keys []Button, key Button) []Button {
	for i, candidate := range keys {
		if candidate == key {
			return append(append([]Button(nil), keys[:i]...), keys[i+1:]...)
		}
	}
	return append(append([]Button(nil), keys...), key)
}

// stickInputState is the live position of both controller sticks, triggers and
// buttons.
type stickInputState struct {
	Connected    bool
	LeftX        float32
	LeftY        float32
	RightX       float32
	RightY       float32
	LeftTrigger  float32
	RightTrigger float32
	Buttons      [gamepad.ButtonCount]bool
}

// liveInputScreen reports whether the open section shows live controller input.
func (m *Model) liveInputScreen() bool {
	switch m.section() {
	case SectionSticks, SectionButtons, SectionTriggers, SectionMotors:
		return true
	default:
		return false
	}
}

func (m *Model) StartStickTracking() {
	if m.stickStop != nil || !m.liveInputScreen() {
		return
	}
	epoch := m.stickEpoch
	var frame func(time.Time)
	frame = func(time.Time) {
		if epoch != m.stickEpoch || !m.liveInputScreen() {
			if epoch == m.stickEpoch {
				m.stickStop = nil
			}
			return
		}
		m.pollStickInput()
		m.stickStop = m.cx.RequestAnimationFrame(frame)
	}
	m.stickStop = m.cx.RequestAnimationFrame(frame)
}

func (m *Model) StopStickTracking() {
	m.stickEpoch++
	if m.stickStop != nil {
		m.stickStop()
		m.stickStop = nil
	}
	m.stickGameID = -1
	m.stickInput.Set(stickInputState{})
}

func (m *Model) pollStickInput() {
	pad, ok := currentGamepad(m.cx, m.deviceName(), m.capabilities(), m.stickGameID)
	if !ok {
		m.stickGameID = -1
		m.stickInput.Set(stickInputState{})
		return
	}
	m.stickGameID = pad.ID
	var pressed [gamepad.ButtonCount]bool
	for index := range pressed {
		pressed[index] = pad.Buttons[gamepad.Button(index)] >= 0.5
	}
	m.stickInput.Set(stickInputState{
		Connected:    true,
		LeftX:        pad.Axes[gamepad.AxisLeftX],
		LeftY:        pad.Axes[gamepad.AxisLeftY],
		RightX:       pad.Axes[gamepad.AxisRightX],
		RightY:       pad.Axes[gamepad.AxisRightY],
		LeftTrigger:  pad.Buttons[gamepad.ButtonLT],
		RightTrigger: pad.Buttons[gamepad.ButtonRT],
		Buttons:      pressed,
	})
}

func analogTriggerValue(input stickInputState, left bool) float32 {
	if left {
		return input.LeftTrigger
	}
	return input.RightTrigger
}

func (m *Model) stickPositionDot(prefix string, left bool) core.Node {
	return core.Canvas{
		TestID: prefix + "-tracker",
		Label:  locales.ConfigStickLive(m.cx),
		Style: core.Style{
			Position:      core.Absolute,
			Left:          core.Pt(0),
			Top:           core.Pt(0),
			Right:         core.Pt(0),
			Bottom:        core.Pt(0),
			PointerEvents: core.PointerEventsNone,
		},
		Draw: func(d *core.Drawing, size core.Size) {
			input := m.stickInput.Get()
			x, y := input.RightX, input.RightY
			if left {
				x, y = input.LeftX, input.LeftY
			}
			width := float32(size.Width)
			height := float32(size.Height)
			cx := width/2 + x*width*0.38
			cy := height/2 + y*height*0.38
			palette := m.cx.Palette()
			accent, ok := palette.Colors["accent-fill"]
			if !ok {
				accent = palette.Accent
			}
			if !input.Connected {
				accent = accent.Faded(0.35)
			}
			d.SetAlpha(0.22).SetFillColor(accent).BeginPath().Arc(cx, cy, 10, 0, math.Pi*2, false).Fill().SetAlpha(1)
			d.SetFillColor(accent).SetStrokeColor(stickDotRimColor).SetLineWidth(2).BeginPath().Arc(cx, cy, 6, 0, math.Pi*2, false).Fill().Stroke()
		},
	}
}

func (m *Model) stickPositionText(prefix string, left bool) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		input := m.stickInput.Get()
		if !input.Connected {
			return core.Text{TestID: prefix + "-live-value", Class: "text-center text-[10px] " + textMutedClass,
				ContentFunc: func() string { return locales.ConfigStickWaiting(m.cx) }}
		}
		x, y := input.RightX, input.RightY
		if left {
			x, y = input.LeftX, input.LeftY
		}
		return core.Text{TestID: prefix + "-live-value", Class: "text-center text-[10px] font-medium text-accent",
			ContentFunc: func() string { return fmt.Sprintf("X %+.2f   Y %+.2f", x, y) }}
	})
}

// AnalogCurvePoint is one control point of an analog response curve in the
// firmware's 0..255 grid.
type AnalogCurvePoint struct {
	X byte
	Y byte
}

// AnalogCurvePreset names one of KeyLinker's built-in responses.
type AnalogCurvePreset uint8

const (
	AnalogCurvePresetDefault AnalogCurvePreset = iota
	AnalogCurvePresetQuick
	AnalogCurvePresetSlow
	AnalogCurvePresetSmooth
	AnalogCurvePresetFine
	AnalogCurvePresetCustom
)

// Preset returns the curve for a built-in response. Custom has no fixed curve.
func (p AnalogCurvePreset) Preset() (AnalogCurve, bool) {
	switch p {
	case AnalogCurvePresetDefault:
		return AnalogCurveDefault, true
	case AnalogCurvePresetQuick:
		return AnalogCurveQuick, true
	case AnalogCurvePresetSlow:
		return AnalogCurveSlow, true
	case AnalogCurvePresetSmooth:
		return AnalogCurveSmooth, true
	case AnalogCurvePresetFine:
		return AnalogCurveFine, true
	default:
		return AnalogCurve{}, false
	}
}

// AnalogCurvePresetOf returns the built-in response matching the curve, or
// Custom when it does not match any preset.
func AnalogCurvePresetOf(curve AnalogCurve) AnalogCurvePreset {
	presets := [...]AnalogCurvePreset{
		AnalogCurvePresetDefault,
		AnalogCurvePresetQuick,
		AnalogCurvePresetSlow,
		AnalogCurvePresetSmooth,
		AnalogCurvePresetFine,
	}
	for _, preset := range presets {
		if values, ok := preset.Preset(); ok && values == curve {
			return preset
		}
	}
	return AnalogCurvePresetCustom
}

// curvePoints returns both control points of the curve.
func curvePoints(curve AnalogCurve) (AnalogCurvePoint, AnalogCurvePoint) {
	return AnalogCurvePoint{X: curve[0], Y: curve[1]},
		AnalogCurvePoint{X: curve[2], Y: curve[3]}
}

// withFirstCurve moves the first control point while keeping both points
// ordered as the firmware expects.
func withFirstCurve(curve AnalogCurve, point AnalogCurvePoint) AnalogCurve {
	second := AnalogCurvePoint{X: curve[2], Y: curve[3]}
	return AnalogCurve{
		min(point.X, second.X),
		min(point.Y, second.Y),
		second.X,
		second.Y,
	}
}

// withSecondCurve moves the second control point while keeping both points
// ordered as the firmware expects.
func withSecondCurve(curve AnalogCurve, point AnalogCurvePoint) AnalogCurve {
	return AnalogCurve{
		curve[0],
		curve[1],
		max(point.X, curve[0]),
		max(point.Y, curve[1]),
	}
}

const (
	curveGraphWidth   = 230
	curveGraphHeight  = 180
	curveGraphPadding = 14
	curveGridSteps    = 4
)

func (m *Model) curvePresetOptions(prefix string) []ui.Option[AnalogCurvePreset] {
	return []ui.Option[AnalogCurvePreset]{
		{
			Value:  AnalogCurvePresetDefault,
			Label:  locales.ConfigCurveDefault(m.cx),
			TestID: prefix + "-preset-default",
		},
		{
			Value:  AnalogCurvePresetQuick,
			Label:  locales.ConfigCurveQuick(m.cx),
			TestID: prefix + "-preset-quick",
		},
		{
			Value:  AnalogCurvePresetSlow,
			Label:  locales.ConfigCurveSlow(m.cx),
			TestID: prefix + "-preset-slow",
		},
		{
			Value:  AnalogCurvePresetSmooth,
			Label:  locales.ConfigCurveSmooth(m.cx),
			TestID: prefix + "-preset-smooth",
		},
		{
			Value:  AnalogCurvePresetFine,
			Label:  locales.ConfigCurveFine(m.cx),
			TestID: prefix + "-preset-fine",
		},
		{
			Value:  AnalogCurvePresetCustom,
			Label:  locales.ConfigCurveCustom(m.cx),
			TestID: prefix + "-preset-custom",
		},
	}
}

func (m *Model) curveGraph(prefix string, curve AnalogCurve, onChange func(AnalogCurve)) core.Node {
	const (
		rootClass   = "flex w-full flex-col items-center gap-2"
		graphClass  = "relative self-center rounded-lg border border-line bg-inset-soft"
		canvasClass = "h-full w-full"
	)
	graphID := prefix
	selectID := prefix + "-preset"
	selectLabel := locales.ConfigCurve(m.cx)

	values := core.NewSignal(m.cx, curve)
	dragging := core.NewSignal(m.cx, -1)
	drag := -1

	selectNode := ui.Select[AnalogCurvePreset]{
		TestID:  selectID,
		Label:   selectLabel,
		Options: m.curvePresetOptions(prefix),
		Value: func() AnalogCurvePreset {
			return AnalogCurvePresetOf(values.Get())
		},
		OnChange: func(preset AnalogCurvePreset) {
			next, ok := preset.Preset()
			if !ok || next == values.Get() {
				return
			}
			values.Set(next)
			onChange(next)
		},
		Style: core.Style{
			Width:     core.Pt(curveGraphWidth),
			AlignSelf: core.AlignCenter,
		},
	}

	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				TestID: graphID,
				Class:  graphClass,
				Style: core.Style{
					Width:  core.Pt(curveGraphWidth),
					Height: core.Pt(curveGraphHeight),
				},
				PanActivation: core.PanActivation{
					ActiveOffsetX: 1,
					ActiveOffsetY: 1,
				},
				OnPan: func(event core.PanEvent) {
					switch event.Phase {
					case core.GestureBegan:
						nodes := curveNodes(values.Get(), curveGraphWidth, curveGraphHeight)
						drag = nearestCurveNode(event.Position, nodes)
						if drag >= 0 {
							dragging.Set(drag)
						}
					case core.GestureChanged:
						if drag < 0 {
							return
						}
						point := curvePointAt(event.Position, curveGraphWidth, curveGraphHeight)
						values.Set(moveCurve(values.Get(), drag, point))
					case core.GestureEnded:
						if drag < 0 {
							return
						}
						point := curvePointAt(event.Position, curveGraphWidth, curveGraphHeight)
						next := moveCurve(values.Get(), drag, point)
						values.Set(next)
						onChange(next)
						dragging.Set(-1)
						drag = -1
					case core.GestureCancelled:
						dragging.Set(-1)
						drag = -1
					}
				},
				Children: []core.Node{
					core.Canvas{
						Class: canvasClass,
						Style: core.Style{
							PointerEvents: core.PointerEventsNone,
						},
						LabelFunc: func() string {
							return locales.ConfigCurve(m.cx)
						},
						Draw: func(d *core.Drawing, size core.Size) {
							drawCurveGraph(d, size, values.Get(), dragging.Get(), m.cx.Palette())
						},
					},
				},
			},
			selectNode,
		},
	}
}

type curveNode struct {
	x float32
	y float32
}

func curveNodes(curve AnalogCurve, width, height float32) [4]curveNode {
	pad := float32(curveGraphPadding)
	innerWidth, innerHeight := width-2*pad, height-2*pad
	pointX := func(value byte) float32 {
		return pad + innerWidth*float32(value)/255
	}
	pointY := func(value byte) float32 {
		return height - pad - innerHeight*float32(value)/255
	}
	first, second := curvePoints(curve)
	return [4]curveNode{
		{x: pad, y: height - pad},
		{x: pointX(first.X), y: pointY(first.Y)},
		{x: pointX(second.X), y: pointY(second.Y)},
		{x: width - pad, y: pad},
	}
}

func nearestCurveNode(at core.Point, nodes [4]curveNode) int {
	best := -1
	bestDistance := float32(0)
	for _, index := range [...]int{1, 2} {
		dx := nodes[index].x - float32(at.X)
		dy := nodes[index].y - float32(at.Y)
		distance := dx*dx + dy*dy
		if best < 0 || distance < bestDistance {
			best, bestDistance = index, distance
		}
	}
	return best
}

// curvePointAt turns a pointer position into the normalized 0..255 point
// KeyLinker stores on the controller.
func curvePointAt(at core.Point, width, height float32) AnalogCurvePoint {
	pad := float32(curveGraphPadding)
	innerWidth, innerHeight := width-2*pad, height-2*pad
	x := (float32(at.X) - pad) / innerWidth * 255
	y := (1 - (float32(at.Y)-pad)/innerHeight) * 255
	return AnalogCurvePoint{
		X: byte(clampInt(int(math.Round(float64(x))), 0, 255)),
		Y: byte(clampInt(int(math.Round(float64(y))), 0, 255)),
	}
}

// moveCurve updates the control point the user grabbed, keeping both points
// ordered as the firmware expects.
func moveCurve(curve AnalogCurve, index int, point AnalogCurvePoint) AnalogCurve {
	if index == 1 {
		return withFirstCurve(curve, point)
	}
	return withSecondCurve(curve, point)
}

func drawCurveGraph(d *core.Drawing, size core.Size, curve AnalogCurve, active int, palette core.Palette) {
	width, height := float32(size.Width), float32(size.Height)
	pad := float32(curveGraphPadding)
	innerWidth, innerHeight := width-2*pad, height-2*pad
	gridColor := palette.TextMuted.Faded(0.14)
	accent := palette.Accent

	d.SetLineWidth(1)
	for i := 0; i <= curveGridSteps; i++ {
		x := pad + innerWidth*float32(i)/curveGridSteps
		y := pad + innerHeight*float32(i)/curveGridSteps
		d.SetStrokeColor(gridColor).BeginPath().MoveTo(x, pad).LineTo(x, height-pad).Stroke()
		d.SetStrokeColor(gridColor).BeginPath().MoveTo(pad, y).LineTo(width-pad, y).Stroke()
	}

	nodes := curveNodes(curve, width, height)
	d.SetStrokeColor(accent).SetLineWidth(2.5).BeginPath().MoveTo(nodes[0].x, nodes[0].y)
	for _, node := range nodes[1:] {
		d.LineTo(node.x, node.y)
	}
	d.Stroke()

	for i, node := range nodes {
		if i != 1 && i != 2 {
			d.SetFillColor(palette.TextMuted.Faded(0.5))
			d.BeginPath().Arc(node.x, node.y, 2.5, 0, math.Pi*2, false).Fill()
			continue
		}
		if i == active {
			d.SetFillColor(accent)
			d.SetStrokeColor(palette.Surface).SetLineWidth(3)
			d.BeginPath().Arc(node.x, node.y, 7, 0, math.Pi*2, false).Fill().Stroke()
			continue
		}
		d.SetFillColor(palette.Surface).SetStrokeColor(accent).SetLineWidth(2)
		d.BeginPath().Arc(node.x, node.y, 5, 0, math.Pi*2, false).Fill().Stroke()
	}
}

func rawFormat(value float64) string {
	return strconv.FormatFloat(value, 'f', 0, 64)
}

func clampInt(value, low, high int) int {
	return min(max(value, low), high)
}
