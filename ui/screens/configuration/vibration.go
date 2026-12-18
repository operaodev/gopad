package configuration

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

type vibrationMotorSpec struct {
	sliderID string
	buttonID string
	label    func(*core.Scope) string
	left     float64
	top      float64
}

// vibrationMotorSpecs keeps the legacy labels and test IDs for the four
// possible firmware motor slots.
var vibrationMotorSpecs = [...]vibrationMotorSpec{
	{"config-vibration-left", "config-vibration-left-motor", locales.ConfigLeft, 22, 72},
	{"config-vibration-right", "config-vibration-right-motor", locales.ConfigRight, 78, 72},
	{"config-vibration-left-shock", "config-vibration-left-shock-motor", locales.ConfigLeftShock, 22, 20},
	{"config-vibration-right-shock", "config-vibration-right-shock-motor", locales.ConfigRightShock, 78, 20},
}

func (m *Model) vibrationEditor(state *State) core.Node {
	const (
		editorID      = "config-vibration-editor"
		editorClass   = "grid grid-cols-1 gap-4 md:grid-cols-2"
		controlsClass = "flex flex-col gap-4"
	)
	vibration := state.Draft.Vibration
	if len(vibration.Motors) == 0 {
		return core.View{
			TestID: editorID,
			Class:  editorClass,
			Children: []core.Node{
				m.configCard(locales.CapabilitiesMotors(m.cx), locales.ConfigInvalid(m.cx)),
			},
		}
	}
	setLevel := func(index int, percent float64) {
		m.UpdateDraft(func(snapshot *Snapshot) {
			if index >= 0 && index < len(snapshot.Vibration.Motors) {
				snapshot.Vibration.Motors[index].Percent = clampUnit(percent / 100)
			}
		})
	}
	shutdownInfinite := vibration.ShutdownInfinite
	shutdown := 0.0
	if !shutdownInfinite {
		shutdown = math.Round(vibration.ShutdownAfter.Seconds())
	}
	shutdownLabel := func(value float64) string {
		if shutdownInfinite {
			return locales.ConfigShutdownOff(m.cx)
		}
		return locales.ConfigSeconds(m.cx, fmt.Sprintf("%.0f", value))
	}

	sliders := make([]core.Node, 0, len(vibration.Motors))
	for index, motor := range vibration.Motors {
		spec := vibrationMotorSpecAt(index)
		sliders = append(sliders, m.configSlider(
			spec.sliderID,
			spec.label(m.cx),
			math.Round(clampUnit(motor.Percent)*100),
			0,
			100,
			1,
			percentFormat,
			func(value float64) { setLevel(index, value) },
		))
	}

	return core.View{
		TestID: editorID,
		Class:  editorClass,
		Children: []core.Node{
			m.configCard(
				locales.CapabilitiesMotors(m.cx),
				"",
				core.View{
					Class: "flex flex-1 items-center justify-center",
					Children: []core.Node{
						m.vibrationStage(vibration),
					},
				},
			),
			core.View{
				Class: controlsClass,
				Children: []core.Node{
					m.configCard(
						locales.ConfigIntensity(m.cx),
						"",
						sliders...,
					),
					m.configCard(
						locales.ConfigTimer(m.cx),
						"",
						m.configSwitch(
							"config-vibration-shutdown-never",
							locales.ConfigShutdownOff(m.cx),
							shutdownInfinite,
							func(value bool) {
								m.UpdateDraft(func(snapshot *Snapshot) {
									snapshot.Vibration.ShutdownInfinite = value
									if value {
										snapshot.Vibration.ShutdownAfter = 0
										return
									}
									snapshot.Vibration.ShutdownAfter = 5 * time.Minute
								})
							},
						),
						m.configSlider(
							"config-vibration-shutdown",
							locales.ConfigShutdown(m.cx),
							shutdown,
							0,
							1800,
							30,
							shutdownLabel,
							func(value float64) {
								m.UpdateDraft(func(snapshot *Snapshot) {
									snapshot.Vibration.ShutdownInfinite = false
									snapshot.Vibration.ShutdownAfter = time.Duration(value) * time.Second
								})
							},
						),
					),
				},
			},
		},
	}
}

func vibrationMotorSpecAt(index int) vibrationMotorSpec {
	if index >= 0 && index < len(vibrationMotorSpecs) {
		return vibrationMotorSpecs[index]
	}
	return vibrationMotorSpec{
		sliderID: fmt.Sprintf("config-vibration-motor-%d", index+1),
		buttonID: fmt.Sprintf("config-vibration-motor-%d-button", index+1),
		label:    func(*core.Scope) string { return fmt.Sprintf("Motor %d", index+1) },
	}
}

// vibrationStage places the motor gauges around the centered all-motors button.
func (m *Model) vibrationStage(vibration services.Vibration) core.Node {
	const stageClass = "relative h-80 w-full"
	children := make([]core.Node, 0, len(vibration.Motors)+1)
	for index, motor := range vibration.Motors {
		spec := vibrationMotorSpecAt(index)
		percent := clampUnit(motor.Percent)
		low, high := 0.0, 0.0
		if index%2 == 0 {
			low = percent
		} else {
			high = percent
		}
		children = append(children, m.vibrationMotorButton(
			spec.buttonID,
			spec.label(m.cx),
			percent,
			spec.left,
			spec.top,
			low,
			high,
		))
	}
	children = append(children, m.vibrationAllButton(vibration))
	return core.View{
		Class:    stageClass,
		Children: children,
	}
}

func (m *Model) vibrationMotorButton(testID, label string, percent, leftPct, topPct, low, high float64) core.Node {
	const (
		gaugeClass = "flex size-24 flex-col items-center justify-center gap-0.5 rounded-full border-2 shadow-lg"
		valueClass = "text-sm font-bold"
		labelClass = "max-w-[84px] text-center text-[9px] font-semibold leading-tight"
	)
	level := clampUnit(percent)
	pct := math.Round(level * 100)
	fill := m.vibrationFill()
	palette := m.cx.Palette()
	accent := palette.Accent
	return base.Button{
		TestID: testID,
		Class:  gaugeClass,
		Style: core.Style{
			Position: core.Absolute,
			Left:     core.Pct(float32(leftPct)),
			Top:      core.Pct(float32(topPct)),
			Transform: core.Transform{
				TranslateXPercent: -50,
				TranslateYPercent: -50,
			},
			Background:  fill.Faded(0.05),
			BorderColor: accent.Faded(float32(0.30 + level*0.70)),
			Overflow:    core.Hidden,
		},
		Label: label + " " + percentFormat(pct),
		OnPress: func(core.PressEvent) {
			m.previewRumble(low, high)
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Position:    core.Absolute,
					Left:        core.Pct(0),
					Right:       core.Pct(0),
					Bottom:      core.Pct(0),
					Height:      core.Pct(float32(pct)),
					Background:  fill.Faded(float32(0.18 + level*0.14)),
					Borders:     core.Edges{Top: 1},
					BorderColor: accent.Faded(0.75),
				},
			},
			core.Icon{
				Class: "size-6",
				SVG:   lucide.Engine(),
				Style: core.Style{
					Color: mixColor(palette.TextMuted, accent, level),
				},
			},
			core.Text{
				Class: valueClass,
				Style: core.Style{
					Color: accent,
				},
				ContentFunc: func() string { return percentFormat(pct) },
			},
			core.Text{
				Class: labelClass,
				Style: core.Style{
					Color: palette.Text,
				},
				ContentFunc: func() string { return label },
			},
		},
	}
}

func (m *Model) vibrationAllButton(vibration services.Vibration) core.Node {
	const (
		buttonClass = "flex size-12 items-center justify-center rounded-full border border-selection-border bg-accent-fill text-accent-ink shadow-lg"
		iconClass   = "size-6"
	)
	return base.Button{
		TestID: "config-vibration-all",
		Class:  buttonClass,
		Style: core.Style{
			Position: core.Absolute,
			Left:     core.Pct(50),
			Top:      core.Pct(44),
			Transform: core.Transform{
				TranslateXPercent: -50,
				TranslateYPercent: -50,
			},
		},
		Label: locales.ConfigVibrateAll(m.cx),
		OnPress: func(core.PressEvent) {
			left, right := 0.0, 0.0
			for index, motor := range vibration.Motors {
				percent := clampUnit(motor.Percent)
				if index%2 == 0 {
					left = max(left, percent)
				} else {
					right = max(right, percent)
				}
			}
			m.previewRumble(left, right)
		},
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   lucide.Vibrate(),
			},
		},
	}
}

func (m *Model) vibrationFill() core.Color {
	palette := m.cx.Palette()
	if fill, ok := palette.Colors["accent-fill"]; ok {
		return fill
	}
	return palette.Accent
}

func (m *Model) previewRumble(left, right float64) {
	left = clampUnit(left)
	right = clampUnit(right)
	if m.input.HasHIDRumble() {
		go func() {
			_ = m.input.Rumble(left, right, 350*time.Millisecond)
		}()
		return
	}
	for _, pad := range m.input.Pads(m.cx, m.deviceName()) {
		if !pad.CanRumble {
			continue
		}
		gamepad.Rumble(
			m.cx,
			pad.ID,
			float32(left),
			float32(right),
			350*time.Millisecond,
		)
		return
	}
}

func clampUnit(value float64) float64 {
	return min(max(value, 0), 1)
}

// mixColor blends from into to by amount, from 0 to 1.
func mixColor(from, to core.Color, amount float64) core.Color {
	fr, fg, fb, _ := from.Components()
	tr, tg, tb, _ := to.Components()
	amount = clampUnit(amount)
	channel := func(a, b float64) uint32 {
		return uint32((a+(b-a)*amount)*255 + 0.5)
	}
	return core.RGB(channel(fr, tr)<<16 | channel(fg, tg)<<8 | channel(fb, tb))
}

func percentFormat(value float64) string {
	return fmt.Sprintf("%.0f%%", value)
}
