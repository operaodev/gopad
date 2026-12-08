package main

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

func (m *appModel) vibrationEditor(state *configurationState) core.Node {
	const (
		editorID      = "config-vibration-editor"
		editorClass   = "grid grid-cols-1 gap-4 md:grid-cols-2"
		controlsClass = "flex flex-col gap-4"
	)
	motor := state.Draft.Motors
	setLevel := func(which string, percent float64) {
		m.updateConfigurationDraft(func(snapshot *configurationSnapshot) {
			value := configRaw(percent)
			switch which {
			case "left":
				snapshot.Motors.Left = value
			case "right":
				snapshot.Motors.Right = value
			case "leftShock":
				snapshot.Motors.LeftShock = value
			case "rightShock":
				snapshot.Motors.RightShock = value
			}
		})
	}
	shutdownInfinite := motor.ShutdownInfinite()
	shutdown := 0.0
	if !shutdownInfinite {
		shutdown = math.Round(motor.ShutdownAfter().Seconds())
	}
	shutdownLabel := func(value float64) string {
		if shutdownInfinite {
			return locales.ConfigShutdownOff(m.cx)
		}
		return locales.ConfigSeconds(m.cx, fmt.Sprintf("%.0f", value))
	}

	return core.View{
		TestID: editorID,
		Class:  editorClass,
		Children: []core.Node{
			m.configCard(
				locales.ControllerConfigurationVibration(m.cx),
				"",
				core.View{
					Class: "flex flex-1 items-center justify-center",
					Children: []core.Node{
						m.vibrationStage(motor),
					},
				},
			),
			core.View{
				Class: controlsClass,
				Children: []core.Node{
					m.configCard(
						locales.ConfigIntensity(m.cx),
						"",
						m.configSlider(
							"config-vibration-left",
							locales.ConfigLeft(m.cx),
							configPercent(motor.Left),
							0,
							100,
							1,
							percentFormat,
							func(value float64) { setLevel("left", value) },
						),
						m.configSlider(
							"config-vibration-right",
							locales.ConfigRight(m.cx),
							configPercent(motor.Right),
							0,
							100,
							1,
							percentFormat,
							func(value float64) { setLevel("right", value) },
						),
						m.configSlider(
							"config-vibration-left-shock",
							locales.ConfigLeftShock(m.cx),
							configPercent(motor.LeftShock),
							0,
							100,
							1,
							percentFormat,
							func(value float64) { setLevel("leftShock", value) },
						),
						m.configSlider(
							"config-vibration-right-shock",
							locales.ConfigRightShock(m.cx),
							configPercent(motor.RightShock),
							0,
							100,
							1,
							percentFormat,
							func(value float64) { setLevel("rightShock", value) },
						),
					),
					m.configCard(
						locales.ConfigShutdown(m.cx),
						"",
						m.configSwitch(
							"config-vibration-shutdown-never",
							locales.ConfigShutdownOff(m.cx),
							shutdownInfinite,
							func(value bool) {
								m.updateConfigurationDraft(func(snapshot *configurationSnapshot) {
									if value {
										snapshot.Motors.SetShutdownInfinite()
										return
									}
									_ = snapshot.Motors.SetShutdownAfter(5 * time.Minute)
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
								m.updateConfigurationDraft(func(snapshot *configurationSnapshot) {
									_ = snapshot.Motors.SetShutdownAfter(time.Duration(value) * time.Second)
								})
							},
						),
					),
				},
			},
		},
	}
}

// vibrationStage places the four motor gauges around the centered all-motors
// button.
func (m *appModel) vibrationStage(motor services.MotorConfig) core.Node {
	const stageClass = "relative h-80 w-full"
	return core.View{
		Class: stageClass,
		Children: []core.Node{
			m.vibrationMotorButton(
				"config-vibration-left-motor",
				locales.ConfigLeft(m.cx),
				motor.Left,
				22,
				72,
				float64(motor.Left)/255,
				0,
			),
			m.vibrationMotorButton(
				"config-vibration-right-motor",
				locales.ConfigRight(m.cx),
				motor.Right,
				78,
				72,
				0,
				float64(motor.Right)/255,
			),
			m.vibrationMotorButton(
				"config-vibration-left-shock-motor",
				locales.ConfigLeftShock(m.cx),
				motor.LeftShock,
				22,
				20,
				float64(motor.LeftShock)/255,
				0,
			),
			m.vibrationMotorButton(
				"config-vibration-right-shock-motor",
				locales.ConfigRightShock(m.cx),
				motor.RightShock,
				78,
				20,
				0,
				float64(motor.RightShock)/255,
			),
			m.vibrationAllButton(motor),
		},
	}
}

func (m *appModel) vibrationMotorButton(testID, label string, raw int, leftPct, topPct float64, low, high float64) core.Node {
	const (
		gaugeClass = "flex size-24 flex-col items-center justify-center gap-0.5 rounded-full border-2 shadow-lg"
		valueClass = "text-sm font-bold"
		labelClass = "max-w-[84px] text-center text-[9px] font-semibold leading-tight"
	)
	percent := configPercent(raw)
	fill := m.vibrationFill()
	palette := m.cx.Palette()
	accent := palette.Accent
	level := percent / 100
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
		Label: label + " " + percentFormat(percent),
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
					Height:      core.Pct(float32(percent)),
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
				ContentFunc: func() string { return percentFormat(percent) },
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

func (m *appModel) vibrationAllButton(motor services.MotorConfig) core.Node {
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
			left := max(float64(motor.Left), float64(motor.LeftShock)) / 255
			right := max(float64(motor.Right), float64(motor.RightShock)) / 255
			m.previewRumble(left, right)
		},
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   gamepadVibrationIcon(),
			},
		},
	}
}

func (m *appModel) vibrationFill() core.Color {
	palette := m.cx.Palette()
	if fill, ok := palette.Colors["accent-fill"]; ok {
		return fill
	}
	return palette.Accent
}

func (m *appModel) previewRumble(left, right float64) {
	left = clampUnit(left)
	right = clampUnit(right)
	if m.input.HasHIDRumble() {
		go func() {
			_ = m.input.Rumble(left, right, 350*time.Millisecond)
		}()
		return
	}
	for _, pad := range m.input.Pads(m.cx, deviceName(m.connected.Get())) {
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
