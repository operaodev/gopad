// Special-function configuration editors: Lights, Vibration, Turbo and Macros.
package ui

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"math"
	"sort"
	"strings"
	"time"
)

type lightPreset struct {
	name string
	r    int
	g    int
	b    int
}

var lightPresets = []lightPreset{
	{"White", 255, 255, 255},
	{"Red", 255, 54, 54},
	{"Orange", 255, 140, 32},
	{"Yellow", 255, 220, 64},
	{"Green", 48, 210, 108},
	{"Cyan", 52, 210, 230},
	{"Blue", 52, 120, 255},
	{"Purple", 166, 100, 245},
	{"Pink", 255, 92, 180},
	{"Off", 0, 0, 0},
}

const lightColorAreaSize = 180

func (m *Model) lightsEditor(state *State) core.Node {
	const (
		editorID    = "config-lights-editor"
		editorClass = "flex flex-col gap-4"
	)
	if len(state.Draft.Lights) == 0 {
		return core.View{
			TestID: editorID,
			Class:  editorClass,
			Children: []core.Node{
				m.configCard(locales.CapabilitiesLights(m.cx), locales.ConfigInvalid(m.cx)),
			},
		}
	}
	selected := clampInt(state.SelectedLight, 0, len(state.Draft.Lights)-1)
	light := state.Draft.Lights[selected]
	update := func(change func(*Lighting)) {
		m.Update(func(state *State) {
			if selected < len(state.Draft.Lights) {
				change(&state.Draft.Lights[selected])
			}
			state.Message = ""
			state.Error = ""
		})
	}
	presetButtons := make([]core.Node, 0, len(lightPresets))
	for _, preset := range lightPresets {
		preset := preset
		presetButtons = append(presetButtons, m.lightPresetButton(preset, light, func() {
			update(func(light *Lighting) {
				light.Color = RGB{R: uint8(preset.r), G: uint8(preset.g), B: uint8(preset.b)}
			})
		}))
	}

	colorSliders := core.View{
		Class: "grid grid-cols-3 gap-3",
		Children: []core.Node{
			m.configSlider("config-light-r", "R", float64(light.Color.R), 0, 255, 1, rawFormat, func(value float64) {
				update(func(light *Lighting) { light.Color.R = uint8(value) })
			}),
			m.configSlider("config-light-g", "G", float64(light.Color.G), 0, 255, 1, rawFormat, func(value float64) {
				update(func(light *Lighting) { light.Color.G = uint8(value) })
			}),
			m.configSlider("config-light-b", "B", float64(light.Color.B), 0, 255, 1, rawFormat, func(value float64) {
				update(func(light *Lighting) { light.Color.B = uint8(value) })
			}),
		},
	}
	preview := base.ColorSwatch{
		TestID: "config-light-preview",
		Color:  func() core.Color { return lightColor(light) },
		Class:  "size-9 shrink-0 rounded-full border border-border shadow-sm",
	}
	colorCard := m.configCardTrailing(
		locales.ConfigColor(m.cx),
		fmt.Sprintf("%d, %d, %d", light.Color.R, light.Color.G, light.Color.B),
		preview,
		m.lightColorPicker(light, func(color core.Color) {
			update(func(light *Lighting) { setLightColor(light, color) })
		}, colorSliders, core.View{Class: "flex flex-wrap gap-3", Children: presetButtons}),
	)

	brightnessChildren := []core.Node{
		m.configSlider("config-light-brightness", locales.ConfigBrightness(m.cx), float64(light.Brightness), 0, 255, 1, rawFormat, func(value float64) {
			update(func(light *Lighting) { light.Brightness = uint8(value) })
		}),
		m.configSlider("config-light-speed", locales.ConfigSpeed(m.cx), float64(light.Speed), 0, 2047, 1, rawFormat, func(value float64) {
			update(func(light *Lighting) { light.Speed = uint16(value) })
		}),
		m.configSwitch("config-light-breathing", locales.ConfigBreathing(m.cx), light.Breathing, func(value bool) {
			update(func(light *Lighting) { light.Breathing = value })
		}),
	}
	if len(state.Draft.Lights) > 1 {
		brightnessChildren = append(brightnessChildren, m.configActionButton(
			"config-light-apply-all",
			locales.ConfigApplyAll(m.cx),
			false,
			false,
			func() {
				m.UpdateDraft(func(snapshot *Snapshot) {
					if selected >= len(snapshot.Lights) {
						return
					}
					source := snapshot.Lights[selected]
					for i := range snapshot.Lights {
						if i == selected {
							continue
						}
						target := &snapshot.Lights[i]
						target.Color = source.Color
						target.Brightness = source.Brightness
						target.Speed = source.Speed
						target.Breathing = source.Breathing
					}
				})
			},
		))
	}

	sections := make([]core.Node, 0, 2)
	if len(state.Draft.Lights) > 1 {
		sections = append(sections, m.lightZoneNav(state.Draft.Lights, selected))
	}
	sections = append(sections, core.View{
		Class: "grid grid-cols-1 gap-4 md:grid-cols-2",
		Children: []core.Node{
			colorCard,
			m.configCard(locales.ConfigLightBehavior(m.cx), "", brightnessChildren...),
		},
	})

	return core.View{
		TestID:   editorID,
		Class:    editorClass,
		Children: sections,
	}
}

func (m *Model) lightZoneNav(lights []Lighting, selected int) core.Node {
	const (
		navClass = "flex flex-wrap gap-1 self-start rounded-lg border border-line bg-inset-soft p-1"
		tabClass = "flex size-11 flex-col items-center justify-center gap-1 rounded-md border-2 text-[11px] font-bold "
	)
	tabs := make([]core.Node, 0, len(lights))
	for index, light := range lights {
		index := index
		class := tabClass + optionSurfaceClass
		if index == selected {
			class = tabClass + optionSelectedClass + " " + selectedRing2Class
		}
		color := core.RGB(uint32(light.Color.R)<<16 | uint32(light.Color.G)<<8 | uint32(light.Color.B))
		tabs = append(tabs, base.Button{
			TestID: fmt.Sprintf("config-light-zone-%d", index),
			Class:  class,
			Label:  locales.ConfigLightZone(m.cx, fmt.Sprintf("%d", index+1)),
			OnPress: func(core.PressEvent) {
				m.Update(func(state *State) {
					state.SelectedLight = index
				})
			},
			Children: []core.Node{
				core.View{
					Class: "size-4 rounded-sm border border-black/25",
					Style: core.Style{Background: color},
				},
				core.Text{
					ContentFunc: func() string { return fmt.Sprintf("%d", index+1) },
				},
			},
		})
	}
	return core.View{Class: navClass, Children: tabs}
}

func (m *Model) lightColorPicker(light Lighting, onChange func(core.Color), extra ...core.Node) core.Node {
	const (
		pickerClass = "flex flex-col gap-4"
		areaClass   = "relative"
		frameClass  = "relative self-center rounded-xl border border-border shadow-sm"
		hueClass    = "flex flex-col gap-2"
	)
	children := []core.Node{
		core.View{
			Class: frameClass,
			Style: core.Style{Padding: core.All(12)},
			Children: []core.Node{
				base.ColorArea{
					TestID: "config-light-sv",
					Label:  locales.ConfigColorArea(m.cx),
					Class:  areaClass,
					Style: core.Style{
						Width:  core.Pt(lightColorAreaSize),
						Height: core.Pt(lightColorAreaSize),
					},
					PanelClass: "absolute inset-0",
					PanelStyle: core.Style{CornerRadius: 12},
					ThumbStyle: core.Style{
						Width:        core.Pt(16),
						Height:       core.Pt(16),
						CornerRadius: 8,
						BorderWidth:  2,
						BorderColor:  core.RGBA(0xffffff, 0.95),
						Shadows:      []core.BoxShadow{core.Ring(1, core.RGBA(0x000000, 0.55))},
					},
					FillThumb: true,
				},
			},
		},
		core.View{
			Class: hueClass,
			Children: []core.Node{
				core.Text{
					Class:       rowTitleClass,
					ContentFunc: func() string { return locales.ConfigHue(m.cx) },
				},
				base.ColorSlider{
					TestID:     "config-light-hue",
					Label:      locales.ConfigHue(m.cx),
					ColorSpace: base.ColorHSB,
					Channel:    base.ChannelHue,
					Class:      "w-full",
					Style: core.Style{
						Width:  core.Pct(100),
						Height: core.Pt(30),
					},
					TrackStyle: core.Style{
						Height:       core.Pt(18),
						CornerRadius: 9,
					},
					ThumbStyle: core.Style{
						Width:        core.Pt(14),
						Height:       core.Pt(14),
						CornerRadius: 7,
						Background:   core.RGB(0xffffff),
						BorderWidth:  2,
						BorderColor:  core.RGBA(0x000000, 0.55),
						Shadows: []core.BoxShadow{
							{
								Offset: core.Point{X: 0, Y: 1},
								Blur:   3,
								Color:  core.RGBA(0x000000, 0.35),
							},
						},
					},
				},
			},
		},
	}
	children = append(children, extra...)
	return base.ColorPicker{
		DefaultValue: lightColor(light),
		Format:       base.ColorFormatHex,
		OnChangeEnd: func(value core.Color, _ string) {
			onChange(value)
		},
		Class:    pickerClass,
		Children: children,
	}
}

func (m *Model) lightPresetButton(preset lightPreset, light Lighting, press func()) core.Node {
	selected := int(light.Color.R) == preset.r && int(light.Color.G) == preset.g && int(light.Color.B) == preset.b
	class := "size-10 rounded-full border-2 border-border shadow-sm"
	if selected {
		class += " ring-2 ring-selection-border ring-offset-2 ring-offset-surface"
	}
	color := core.RGB(uint32(preset.r)<<16 | uint32(preset.g)<<8 | uint32(preset.b))
	return base.Button{
		TestID: "config-light-preset-" + preset.name,
		Class:  class,
		Style:  core.Style{Background: color},
		Label:  lightPresetLabel(m.cx, preset.name),
		OnPress: func(core.PressEvent) {
			press()
		},
	}
}

func lightPresetLabel(cx *core.Scope, name string) string {
	switch name {
	case "White":
		return locales.ConfigColorWhite(cx)
	case "Red":
		return locales.ConfigColorRed(cx)
	case "Orange":
		return locales.ConfigColorOrange(cx)
	case "Yellow":
		return locales.ConfigColorYellow(cx)
	case "Green":
		return locales.ConfigColorGreen(cx)
	case "Cyan":
		return locales.ConfigColorCyan(cx)
	case "Blue":
		return locales.ConfigColorBlue(cx)
	case "Purple":
		return locales.ConfigColorPurple(cx)
	case "Pink":
		return locales.ConfigColorPink(cx)
	default:
		return locales.ConfigColorOff(cx)
	}
}

func lightColor(light Lighting) core.Color {
	return core.RGB(uint32(light.Color.R)<<16 | uint32(light.Color.G)<<8 | uint32(light.Color.B))
}

func setLightColor(light *Lighting, color core.Color) {
	value := uint32(color)
	light.Color.R = uint8(value >> 24 & 0xff)
	light.Color.G = uint8(value >> 16 & 0xff)
	light.Color.B = uint8(value >> 8 & 0xff)
}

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
func (m *Model) vibrationStage(vibration Vibration) core.Node {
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

func (m *Model) vibrationAllButton(vibration Vibration) core.Node {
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
	for _, pad := range gamepad.Pads(m.cx) {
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

func (m *Model) turboEditor(state *State) core.Node {
	const (
		editorID    = "config-turbo-editor"
		editorClass = "flex flex-col gap-4"
		keysClass   = "grid grid-cols-2 gap-3 sm:grid-cols-4"
	)
	turbo := state.Draft.Turbo
	cycle := func(key Button) {
		m.UpdateDraft(func(snapshot *Snapshot) {
			for i := range snapshot.Turbo.Entries {
				if snapshot.Turbo.Entries[i].Button != key {
					continue
				}
				switch snapshot.Turbo.Entries[i].Mode {
				case TurboModeOff:
					snapshot.Turbo.Entries[i].Mode = TurboModeManual
				case TurboModeManual:
					snapshot.Turbo.Entries[i].Mode = TurboModeAuto
				default:
					snapshot.Turbo.Entries[i].Mode = TurboModeOff
				}
				return
			}
		})
	}

	keys := make([]core.Node, 0, len(turbo.Entries))
	for _, entry := range turbo.Entries {
		keys = append(keys, m.turboKeyButton(entry.Button, entry.Mode, func() { cycle(entry.Button) }))
	}
	var grid core.Node
	if len(keys) == 0 {
		grid = core.Text{
			Class:       "text-sm " + textMutedClass,
			ContentFunc: func() string { return locales.ConfigInvalid(m.cx) },
		}
	} else {
		grid = core.View{Class: keysClass, Children: keys}
	}

	return core.View{
		TestID: editorID,
		Class:  editorClass,
		Children: []core.Node{
			m.configCard(
				locales.ConfigCombo(m.cx),
				locales.ConfigTurboHint(m.cx),
				core.View{
					Class: "flex flex-col gap-3",
					Children: []core.Node{
						m.turboModeLegend(),
						grid,
					},
				},
			),
			m.configCard(
				locales.ConfigTiming(m.cx),
				"",
				m.configSlider(
					"config-turbo-speed",
					locales.ConfigSpeed(m.cx),
					float64(turbo.Speed),
					float64(TurboSpeedMin),
					float64(TurboSpeedMax),
					1,
					rawFormat,
					func(value float64) {
						m.UpdateDraft(func(snapshot *Snapshot) {
							snapshot.Turbo.Speed = TurboSpeed(value)
						})
					},
				),
			),
		},
	}
}

func (m *Model) turboModeLegend() core.Node {
	const (
		rowClass  = "flex flex-wrap items-center gap-3"
		itemClass = "flex items-center gap-1.5 text-[11px] font-medium " + textMutedClass
		dotClass  = "size-2 rounded-full "
	)
	item := func(class, label string) core.Node {
		return core.View{
			Class: itemClass,
			Children: []core.Node{
				core.View{Class: dotClass + class},
				core.Text{ContentFunc: func() string { return label }},
			},
		}
	}
	return core.View{
		Class: rowClass,
		Children: []core.Node{
			item(trackOffClass, locales.ConfigOff(m.cx)),
			item(accentFillClass, locales.ConfigManual(m.cx)),
			item("bg-warning-border", locales.ConfigAutomatic(m.cx)),
		},
	}
}

func (m *Model) turboKeyButton(key Button, mode TurboMode, press func()) core.Node {
	const (
		buttonClass = "flex min-h-24 flex-col items-center justify-center gap-1.5 rounded-xl border-2 px-2 py-3 transition-colors"
		iconClass   = "size-8"
		labelClass  = "text-[10px] font-semibold"
	)
	modeLabel := locales.ConfigOff(m.cx)
	class := buttonClass + " border-line bg-inset-soft text-text-muted"
	iconColor := core.Color(0)
	switch mode {
	case TurboModeManual:
		class = buttonClass + " border-selection-border bg-selected-fill text-accent"
		iconColor = m.cx.Palette().Accent
		modeLabel = locales.ConfigManual(m.cx)
	case TurboModeAuto:
		class = buttonClass + " border-warning-border bg-warning-surface text-warning-text"
		if color, ok := m.cx.Palette().Colors["warning-text"]; ok {
			iconColor = color
		}
		modeLabel = locales.ConfigAutomatic(m.cx)
	}
	var visual core.Node
	if icon := ControllerSource(key); icon != nil {
		visual = core.Icon{
			Class: iconClass,
			SVG:   icon,
			Style: core.Style{
				Color: iconColor,
			},
		}
	} else {
		visual = core.Text{
			Class:       "text-lg font-bold leading-none",
			ContentFunc: func() string { return keyName(key) },
		}
	}
	return base.Button{
		TestID: fmt.Sprintf("config-turbo-key-%d", keyNumber(key)),
		Class:  class,
		Label:  keyName(key) + ": " + modeLabel,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			visual,
			core.Text{
				Class:       labelClass,
				ContentFunc: func() string { return modeLabel },
			},
		},
	}
}

// TurboMode returns the turbo mode assigned to a button.
func TurboModeOf(entries []TurboMappingEntry, button Button) TurboMode {
	for _, entry := range entries {
		if entry.Button == button {
			return entry.Mode
		}
	}
	return TurboModeOff
}

func (m *Model) macrosEditor(state *State) core.Node {
	slots := macroSlots(state, m.capabilities())
	if len(slots) == 0 {
		return m.configCard(locales.CapabilitiesMacros(m.cx), locales.ConfigInvalid(m.cx))
	}
	selected := state.SelectedMacro
	if !containsInt(slots, selected) {
		selected = slots[0]
	}
	macro, ok := state.Draft.Macros[selected]
	if !ok {
		macro = newMacro(selected)
	}
	dirty := m.Dirty(SectionMacros)
	tabs := make([]Tab, 0, len(slots))
	for _, slot := range slots {
		tabs = append(tabs, Tab{
			Key:      fmt.Sprintf("%d", slot),
			Label:    macroName(slot),
			TestID:   fmt.Sprintf("config-macro-slot-%d", slot),
			Selected: slot == selected,
			Dirty:    slot == selected && dirty,
		})
	}
	add := m.configIconActionButton("config-macro-add-step", locales.ConfigMacroAddStep(m.cx), lucide.ListPlus, false, len(macro.Steps) >= 16, func() {
		m.Update(func(state *State) {
			macro := state.Draft.Macros[selected]
			if len(macro.Steps) >= 16 {
				return
			}
			macro.Steps = append(macro.Steps, MacroStep{
				Duration: 20 * time.Millisecond,
				Pause:    20 * time.Millisecond,
			})
			state.Draft.Macros[selected] = macro
			state.SelectedMacroStep = len(macro.Steps) - 1
			state.EditingMacroStep = len(macro.Steps) - 1
			state.MacroAddAnother = false
			state.Message = ""
			state.Error = ""
		})
	})
	cleared := isDefaultMacro(macro, m.defaultMacroButton(selected))
	clear := m.configIconActionButton("config-macro-clear", locales.ConfigMacroClear(m.cx), lucide.Eraser, false, cleared, func() {
		m.requestClearMacro()
	})
	rows := make([]core.Node, 0, len(macro.Steps))
	for index, step := range macro.Steps {
		rows = append(rows, m.macroStepRow(state, selected, index, step))
	}
	var stepList core.Node
	if len(rows) == 0 {
		stepList = core.Text{
			Class:       "text-sm " + textMutedClass,
			ContentFunc: func() string { return locales.ConfigMacroEmpty(m.cx) },
		}
	} else {
		stepList = core.Scroll{
			TestID: "config-macro-steps-scroll",
			Class:  "w-full",
			Style: core.Style{
				MaxHeight: core.Pt(360),
			},
			Children: []core.Node{
				core.View{Class: "flex flex-col gap-2 pr-1", Children: rows},
			},
		}
	}

	return core.View{
		TestID: "config-macros-editor",
		Class:  "flex flex-col gap-4",
		Children: []core.Node{
			Tabs(tabs, func(key string) {
				slot := 0
				_, _ = fmt.Sscanf(key, "%d", &slot)
				m.Update(func(state *State) {
					state.SelectedMacro = slot
					state.SelectedMacroStep = 0
					state.EditingMacroStep = -1
					state.DeletingMacroStep = -1
					state.MacroAddAnother = false
					state.Message = ""
					state.Error = ""
				})
				m.macroPreviewOffset.Set(0)
				m.macroPreviewRef.ScrollTo(core.Point{}, false)
			}, ""),
			m.configCard(
				locales.ConfigMacroSlot(m.cx, macroName(selected)),
				locales.ConfigMacroReleaseHint(m.cx),
				core.View{
					Class: "flex flex-wrap items-center justify-between gap-3",
					Children: []core.Node{
						core.View{
							Class: "flex items-center gap-2",
							Children: []core.Node{
								core.Text{
									Class: "text-sm font-semibold " + textMutedClass,
									ContentFunc: func() string {
										return locales.ConfigMacroSteps(m.cx)
									},
								},
								core.Text{
									Class: badgeClass,
									ContentFunc: func() string {
										return fmt.Sprintf("%d / 16", len(macro.Steps))
									},
								},
							},
						},
						core.View{
							Class: "flex items-center gap-2",
							Children: []core.Node{
								clear,
								add,
							},
						},
					},
				},
				core.View{
					Class: "flex flex-wrap items-center gap-3",
					Children: []core.Node{
						m.configSwitch("config-macro-loop", locales.ConfigMacroRepeat(m.cx), macro.Loop, func(value bool) {
							m.Update(func(state *State) {
								current := state.Draft.Macros[selected]
								current.Loop = value
								if value {
									if current.Repeat <= 0 {
										current.Repeat = 500 * time.Millisecond
									}
								} else {
									current.Repeat = 0
								}
								state.Draft.Macros[selected] = current
								state.Message = ""
								state.Error = ""
							})
						}),
						core.Show{
							When: func() bool { return macro.Loop },
							Then: func(*core.Scope) core.Node {
								return Stepper(StepperProps{
									TestID: "config-macro-repeat",
									Label:  locales.ConfigMacroRepeatInterval(m.cx),
									Value:  int(macro.Repeat / time.Millisecond),
									Min:    5,
									Max:    20475,
									Step:   5,
									Format: func(value int) string {
										return locales.ConfigMs(m.cx, fmt.Sprintf("%d", value))
									},
									OnChange: func(value int) {
										m.Update(func(state *State) {
											current := state.Draft.Macros[selected]
											current.Repeat = time.Duration(value) * time.Millisecond
											state.Draft.Macros[selected] = current
											state.Message = ""
											state.Error = ""
										})
									},
								})
							},
						},
					},
				},
				m.macroPreview(macro),
				stepList,
			),
		},
	}
}

const (
	macroPreviewStepWidth  core.Points = 144
	macroPreviewStepGap    core.Points = 6
	macroPreviewStepStride             = macroPreviewStepWidth + macroPreviewStepGap
)

// scrollMacroPreviewStep moves the preview exactly one step left or right,
// clamped to the current steps' content.
func (m *Model) scrollMacroPreviewStep(direction int, limit core.Points) bool {
	if direction == 0 || limit <= 0 {
		return false
	}
	offset := m.macroPreviewOffset.Get()
	var target core.Points
	if direction > 0 {
		if offset >= limit-0.5 {
			return false
		}
		next := core.Points(math.Floor(float64(offset/macroPreviewStepStride)) + 1)
		target = next * macroPreviewStepStride
		if target > limit {
			target = limit
		}
	} else {
		if offset <= 0.5 {
			return false
		}
		prev := core.Points(math.Floor(float64(offset / macroPreviewStepStride)))
		if prev*macroPreviewStepStride >= offset {
			prev--
		}
		target = prev * macroPreviewStepStride
		if target < 0 {
			target = 0
		}
	}
	if target == offset {
		return false
	}
	m.macroPreviewOffset.Set(target)
	m.macroPreviewRef.ScrollTo(core.Point{X: target}, false)
	return true
}

func (m *Model) setMacroPreviewViewport(width core.Points) {
	if width < 0 {
		width = 0
	}
	if m.macroPreviewViewport.Get() != width {
		m.macroPreviewViewport.Set(width)
	}
}

// macroPreview renders a compact wrapping strip of macro steps with their
// buttons, directions and hold/pause timings.
func (m *Model) macroPreview(macro Macro) core.Node {
	const (
		containerClass = "flex flex-col gap-2 rounded-lg border border-line bg-inset-soft p-2.5"
		headerClass    = "flex flex-wrap items-center justify-between gap-2"
		labelClass     = "text-[10px] font-semibold uppercase tracking-wider " + textMutedClass
		stripClass     = "flex items-center"
		stepClass      = "flex shrink-0 items-center gap-1.5 rounded-md border border-line bg-surface px-2 py-1.5"
		numberClass    = "flex size-5 shrink-0 items-center justify-center rounded-md bg-inset-soft text-[10px] font-bold " + textMutedClass
		contentClass   = "flex min-w-0 flex-col gap-0.5"
		visualRow      = "flex items-center gap-1"
		tokenClass     = "flex size-5 items-center justify-center rounded border border-line bg-inset-soft px-1 text-[9px] font-bold text-text"
		stickClass     = "rounded border border-selection-border bg-selected-fill px-1.5 py-0.5 text-[9px] font-semibold text-accent"
		timingClass    = "flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[9px] " + textMutedClass
	)
	rightChildren := make([]core.Node, 0, 3)
	if macro.Loop {
		rightChildren = append(rightChildren, core.View{
			Class: "flex items-center gap-1 rounded-md border border-selection-border bg-selected-fill px-2 py-0.5 text-[10px] font-semibold text-accent",
			Children: []core.Node{
				core.Icon{Class: "size-3", SVG: lucide.Repeat()},
				core.Text{ContentFunc: func() string {
					return locales.ConfigMacroRepeat(m.cx) + " · " +
						locales.ConfigMs(m.cx, fmt.Sprintf("%d", macro.Repeat/time.Millisecond))
				}},
			},
		})
	}
	stepCount := core.Points(len(macro.Steps))
	contentWidth := stepCount * macroPreviewStepWidth
	if stepCount > 1 {
		contentWidth += (stepCount - 1) * macroPreviewStepGap
	}
	previewLimit := func() core.Points {
		limit := contentWidth - m.macroPreviewViewport.Get()
		if limit < 0 {
			return 0
		}
		return limit
	}
	rightChildren = append(rightChildren,
		m.configDisabledIconButton(
			"config-macro-preview-left",
			locales.ConfigMacroScrollLeft(m.cx),
			lucide.ChevronLeft,
			func() bool { return m.macroPreviewOffset.Get() <= 0.5 },
			func() { m.scrollMacroPreviewStep(-1, previewLimit()) },
		),
		m.configDisabledIconButton(
			"config-macro-preview-right",
			locales.ConfigMacroScrollRight(m.cx),
			lucide.ChevronRight,
			func() bool { return m.macroPreviewOffset.Get() >= previewLimit()-0.5 },
			func() { m.scrollMacroPreviewStep(1, previewLimit()) },
		),
	)
	headerChildren := []core.Node{
		core.Text{
			Class:       labelClass,
			ContentFunc: func() string { return locales.ConfigMacroPreview(m.cx) },
		},
		core.View{Class: "flex items-center gap-1.5", Children: rightChildren},
	}
	wheel := func(e core.WheelEvent) bool {
		delta := e.Delta.X
		if delta == 0 {
			delta = e.Delta.Y
		}
		if delta == 0 {
			return false
		}
		direction := 1
		if delta < 0 {
			direction = -1
		}
		return m.scrollMacroPreviewStep(direction, previewLimit())
	}
	if len(macro.Steps) == 0 {
		return core.View{
			TestID:  "config-macro-preview",
			Class:   containerClass,
			OnWheel: wheel,
			Children: []core.Node{
				core.View{Class: headerClass, Children: headerChildren},
				core.Text{
					Class:       "text-xs " + textMutedClass,
					ContentFunc: func() string { return locales.ConfigMacroEmpty(m.cx) },
				},
			},
		}
	}
	steps := make([]core.Node, 0, len(macro.Steps))
	for index, step := range macro.Steps {
		visuals := make([]core.Node, 0, len(step.Buttons)+2)
		if macroStepActive(step) {
			for _, key := range step.Buttons {
				if icon := buttonKeyIcon(key); icon != nil {
					visuals = append(visuals, core.View{
						Class:    tokenClass,
						Children: []core.Node{core.Icon{Class: "size-4", SVG: icon}},
					})
				} else {
					visuals = append(visuals, core.View{
						Class: tokenClass,
						Children: []core.Node{core.Text{
							ContentFunc: func() string { return buttonKeyLabel(LayoutXbox, key) },
						}},
					})
				}
			}
			if step.LeftStick != StickNeutral {
				visuals = append(visuals, core.View{
					Class: stickClass,
					Children: []core.Node{core.Text{
						ContentFunc: func() string { return "LS " + stickDirectionGlyph(step.LeftStick) },
					}},
				})
			}
			if step.RightStick != StickNeutral {
				visuals = append(visuals, core.View{
					Class: stickClass,
					Children: []core.Node{core.Text{
						ContentFunc: func() string { return "RS " + stickDirectionGlyph(step.RightStick) },
					}},
				})
			}
		} else {
			visuals = append(visuals, core.View{
				Class: "flex items-center gap-1 text-[10px] " + textMutedClass,
				Children: []core.Node{
					core.Icon{Class: "size-3.5", SVG: lucide.Hourglass()},
					core.Text{ContentFunc: func() string { return locales.ConfigMacroNoActions(m.cx) }},
				},
			})
		}
		steps = append(steps, core.View{
			TestID: fmt.Sprintf("config-macro-preview-step-%d", index),
			Class:  stepClass,
			Style:  core.Style{Width: core.Pt(macroPreviewStepWidth)},
			Children: []core.Node{
				core.Text{
					TestID:  fmt.Sprintf("config-macro-preview-step-%d-number", index),
					Class:   numberClass,
					Content: fmt.Sprintf("%d", index+1),
				},
				core.View{
					Class: contentClass,
					Children: []core.Node{
						core.View{Class: visualRow, Children: visuals},
						core.View{
							Class: timingClass,
							Children: []core.Node{
								core.View{
									Class: "flex items-center gap-1",
									Children: []core.Node{
										core.Icon{
											Class: "size-3 text-accent",
											Label: locales.ConfigMacroHold(m.cx),
											SVG:   lucide.Timer(),
										},
										core.Text{
											TestID: fmt.Sprintf("config-macro-preview-step-%d-hold", index),
											ContentFunc: func() string {
												return locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Duration/time.Millisecond))
											},
										},
									},
								},
								core.View{
									Class: "flex items-center gap-1",
									Children: []core.Node{
										core.Icon{
											Class: "size-3",
											Label: locales.ConfigMacroPause(m.cx),
											SVG:   lucide.Pause(),
										},
										core.Text{
											TestID: fmt.Sprintf("config-macro-preview-step-%d-pause", index),
											ContentFunc: func() string {
												return locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Pause/time.Millisecond))
											},
										},
									},
								},
							},
						},
					},
				},
			},
		})
	}
	return core.View{
		TestID:  "config-macro-preview",
		Class:   containerClass,
		OnWheel: wheel,
		Children: []core.Node{
			core.View{Class: headerClass, Children: headerChildren},
			core.Scroll{
				TestID:        "config-macro-preview-scroll",
				Horizontal:    true,
				HideIndicator: false,
				Class:         "w-full",
				Ref:           m.macroPreviewRef,
				OnLayout: func(bounds core.Bounds) {
					m.setMacroPreviewViewport(bounds.Size.Width)
				},
				OnScroll: func(e core.ScrollEvent) {
					limit := previewLimit()
					offset := e.Offset.X
					if offset < 0 {
						offset = 0
					}
					if offset > limit {
						offset = limit
					}
					if m.macroPreviewOffset.Get() != offset {
						m.macroPreviewOffset.Set(offset)
					}
				},
				Children: []core.Node{
					core.View{
						Class:    stripClass,
						Style:    core.Style{FlexShrink: core.NoShrink, Gap: macroPreviewStepGap},
						OnWheel:  wheel,
						Children: steps,
					},
				},
			},
		},
	}
}

// MacroDialogs keeps macro dialogs outside the reactive editor subtree so
// state updates inside a dialog do not recreate the modal and replay its
// open animation.
func (m *Model) MacroDialogs() core.Node {
	return core.Group{m.macroStepDialog(), m.macroDeleteDialog(), m.macroClearDialog()}
}

func (m *Model) macroStepRow(state *State, slot, index int, step MacroStep) core.Node {
	const (
		rowClass     = "flex w-full items-center gap-3 rounded-lg border px-3 py-2.5 text-left transition-colors "
		rowIdle      = "border-line bg-inset-soft text-text-muted"
		rowSelected  = "border-selection-border bg-selected-fill text-accent"
		numberClass  = "flex size-7 shrink-0 items-center justify-center rounded-md text-xs font-bold "
		numberIdle   = "bg-surface text-text-muted"
		numberActive = "bg-accent-soft text-accent"
		mainClass    = "flex min-w-0 flex-1 flex-col gap-0.5"
		titleClass   = "whitespace-nowrap text-sm font-semibold"
		summaryClass = "flex flex-wrap items-center gap-1.5 text-[11px] " + textMutedClass
		openClass    = "flex min-w-0 flex-1 items-center gap-3 text-left"
	)
	active := macroStepActive(step)
	open := state.EditingMacroStep == index
	class := rowClass + rowIdle
	if open {
		class = rowClass + rowSelected
	}
	if !active && !open {
		class += " opacity-65"
	}
	number := numberClass + numberIdle
	if open || active {
		number = numberClass + numberActive
	}
	summary := make([]core.Node, 0, len(step.Buttons)+3)
	if !active {
		summary = append(summary, core.Text{
			Class:       summaryClass,
			ContentFunc: func() string { return locales.ConfigMacroPause(m.cx) },
		})
	} else {
		for _, key := range step.Buttons {
			if icon := buttonKeyIcon(key); icon != nil {
				summary = append(summary, core.Icon{Class: "size-4", SVG: icon})
			}
		}
		if step.LeftStick != StickNeutral {
			summary = append(summary, core.Text{
				Class:       "font-semibold text-accent",
				ContentFunc: func() string { return "LS " + stickDirectionGlyph(step.LeftStick) },
			})
		}
		if step.RightStick != StickNeutral {
			summary = append(summary, core.Text{
				Class:       "font-semibold text-accent",
				ContentFunc: func() string { return "RS " + stickDirectionGlyph(step.RightStick) },
			})
		}
	}
	summary = append(summary, core.Text{
		Class: "font-medium",
		ContentFunc: func() string {
			return locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Duration/time.Millisecond)) +
				" · +" + locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Pause/time.Millisecond))
		},
	})
	openRow := base.Button{
		TestID: fmt.Sprintf("config-macro-step-%d", index),
		Class:  openClass,
		Label:  locales.ConfigMacroStep(m.cx, fmt.Sprintf("%d", index+1)) + ": " + m.macroStepSummary(step),
		OnPress: func(core.PressEvent) {
			m.Update(func(state *State) {
				state.SelectedMacro = slot
				state.SelectedMacroStep = index
				state.EditingMacroStep = index
			})
		},
		Children: []core.Node{
			core.View{Class: number, Children: []core.Node{
				core.Text{ContentFunc: func() string { return fmt.Sprintf("%d", index+1) }},
			}},
			core.View{
				Class: mainClass,
				Children: []core.Node{
					core.Text{
						Class:       titleClass,
						ContentFunc: func() string { return locales.ConfigMacroStep(m.cx, fmt.Sprintf("%d", index+1)) },
					},
					core.View{Class: summaryClass, Children: summary},
				},
			},
			core.Icon{Class: "size-4 shrink-0 " + textMutedClass, SVG: lucide.ChevronRight()},
		},
	}
	macro := state.Draft.Macros[slot]
	return core.View{
		Class: class,
		Children: []core.Node{
			openRow,
			core.Show{When: func() bool { return len(macro.Steps) > 1 }, Then: func(*core.Scope) core.Node {
				return m.configIconButton(
					fmt.Sprintf("config-macro-step-%d-row-delete", index),
					locales.ConfigMacroDelete(m.cx),
					lucide.Trash(),
					func() { m.requestDeleteMacroStep(index) },
				)
			}},
		},
	}
}

func (m *Model) macroStepDialog() core.Node {
	const (
		popupClass = "mx-4 max-h-[86vh] w-full max-w-2xl rounded-xl border border-border bg-surface p-5 shadow-xl"
		titleClass = "text-lg font-semibold " + textPrimaryClass
		hintClass  = "text-sm " + textMutedClass
	)
	return base.Dialog{
		Open: func() bool {
			state := m.Configuration()
			macro, ok := state.Draft.Macros[state.SelectedMacro]
			return ok && state.EditingMacroStep >= 0 && state.EditingMacroStep < len(macro.Steps)
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				m.closeMacroStep()
			}
		},
		PopupClass:     popupClass,
		TestID:         "config-macro-step-dialog",
		Label:          locales.ConfigMacroEditStep(m.cx),
		BackdropClass:  "bg-black/50",
		BackdropTestID: "config-macro-step-backdrop",
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				state := m.Configuration()
				index := state.EditingMacroStep
				slot := state.SelectedMacro
				macro, ok := state.Draft.Macros[slot]
				if !ok || index < 0 || index >= len(macro.Steps) {
					return core.View{}
				}
				step := macro.Steps[index]
				source := state.Draft.Layout
				layout := macroButtonLayout(source)
				directions := m.macroDirectionControls(index, slot, source, step)
				keys := m.macroKeyPalette(index, layout, step)
				hold := Stepper(StepperProps{
					TestID: fmt.Sprintf("config-macro-step-%d", index),
					Label:  locales.ConfigMacroHold(m.cx),
					Value:  int(step.Duration / time.Millisecond),
					Min:    20,
					Step:   5,
					Format: func(value int) string {
						return locales.ConfigMs(m.cx, fmt.Sprintf("%d", value))
					},
					OnChange: func(value int) {
						m.updateMacroStep(slot, index, func(step *MacroStep) {
							step.Duration = time.Duration(value) * time.Millisecond
						})
					},
				})
				pause := Stepper(StepperProps{
					TestID: fmt.Sprintf("config-macro-step-%d-pause", index),
					Label:  locales.ConfigMacroPause(m.cx),
					Value:  int(step.Pause / time.Millisecond),
					Min:    20,
					Step:   5,
					Format: func(value int) string {
						return locales.ConfigMs(m.cx, fmt.Sprintf("%d", value))
					},
					OnChange: func(value int) {
						m.updateMacroStep(slot, index, func(step *MacroStep) {
							step.Pause = time.Duration(value) * time.Millisecond
						})
					},
				})
				return core.View{
					Class: "flex flex-col gap-4",
					Children: []core.Node{
						core.View{
							Class: "flex items-start justify-between gap-3",
							Children: []core.Node{
								core.View{
									Class: "flex flex-col gap-1",
									Children: []core.Node{
										core.Text{
											Class: titleClass,
											ContentFunc: func() string {
												return locales.ConfigMacroStep(m.cx, fmt.Sprintf("%d", index+1))
											},
										},
										core.Text{
											Class:       hintClass,
											ContentFunc: func() string { return locales.ConfigMacroReleaseHint(m.cx) },
										},
									},
								},
								m.configIconButton(fmt.Sprintf("config-macro-step-%d-close", index), locales.Close(m.cx), lucide.X(), m.closeMacroStep),
							},
						},
						core.View{
							Class:    "flex flex-wrap items-center gap-2",
							Children: []core.Node{hold, pause},
						},
						core.Text{
							Class:       sectionLabelClass,
							ContentFunc: func() string { return locales.ConfigMacroButtons(m.cx) },
						},
						core.Scroll{
							Class: "w-full",
							Style: core.Style{
								MaxHeight: core.Pt(260),
							},
							Children: []core.Node{keys},
						},
						core.Text{
							Class:       sectionLabelClass,
							ContentFunc: func() string { return locales.ConfigMacroDirections(m.cx) },
						},
						directions,
						core.View{
							Class: "flex flex-wrap items-center justify-between gap-2 border-t border-line pt-4",
							Children: []core.Node{
								core.View{
									Class: "flex items-center gap-2",
									Children: []core.Node{
										m.configIconButton(fmt.Sprintf("config-macro-step-%d-copy", index), locales.ConfigMacroDuplicate(m.cx), lucide.Copy(), func() {
											m.duplicateMacroStep(slot, index)
										}),
										core.Show{When: func() bool { return len(macro.Steps) > 1 }, Then: func(*core.Scope) core.Node {
											return m.configIconButton(fmt.Sprintf("config-macro-step-%d-delete", index), locales.ConfigMacroDelete(m.cx), lucide.Trash(), func() {
												m.requestDeleteMacroStep(index)
											})
										}},
									},
								},
								core.View{
									Class: "flex flex-wrap items-center gap-3",
									Children: []core.Node{
										m.configCompactSwitch(
											"config-macro-step-add-another",
											locales.ConfigMacroAddAnother(m.cx),
											state.MacroAddAnother,
											func(value bool) {
												m.Update(func(state *State) {
													state.MacroAddAnother = value
												})
											},
										),
										m.configActionButton("config-macro-step-done", locales.ConfigMacroDone(m.cx), false, false, m.finishMacroStep),
									},
								},
							},
						},
					},
				}
			}),
		},
	}
}

func (m *Model) macroKeyPalette(index int, layout MacroLayout, step MacroStep) core.Node {
	buttons := make([]core.Node, 0, len(layout))
	for _, key := range layout {
		key := key
		selected := containsKey(step.Buttons, key)
		class := "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-semibold " + optionSurfaceClass
		if selected {
			class = "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-bold " + accentFillClass + " " + textOnAccentClass + " " + selectedRing3Class
		}
		visual := make([]core.Node, 0, 1)
		if icon := buttonKeyIcon(key); icon != nil {
			visual = append(visual, core.Icon{Class: "size-6", SVG: icon})
		} else {
			visual = append(visual, core.Text{
				Class:       "truncate",
				ContentFunc: func() string { return buttonKeyLabel(LayoutXbox, key) },
			})
		}
		buttons = append(buttons, base.Button{
			TestID: fmt.Sprintf("config-macro-step-%d-key-%d", index, keyNumber(key)),
			Class:  class,
			Label:  buttonKeyLabel(LayoutXbox, key),
			OnPress: func(core.PressEvent) {
				m.updateMacroStep(m.Configuration().SelectedMacro, index, func(step *MacroStep) {
					step.Buttons = toggleKey(step.Buttons, key)
				})
			},
			Children: visual,
		})
	}
	return core.View{Class: "flex flex-wrap gap-2", Children: buttons}
}

func (m *Model) macroDirectionControls(index, slot int, layout MacroLayout, step MacroStep) core.Node {
	pads := make([]core.Node, 0, 3)
	if dpad := macroDPadLayout(layout); len(dpad) > 0 {
		pads = append(pads, DirectionPad(DirectionPadProps{
			TestID: fmt.Sprintf("config-macro-step-%d-dpad", index),
			Label:  locales.ConfigMacroDPad(m.cx),
			Name: func(direction Direction) string {
				return directionName(m.cx, direction)
			},
			Selected: func(direction Direction) bool {
				return dpadSelected(direction, step.Buttons, dpad)
			},
			OnSelect: func(direction Direction) {
				m.updateMacroStep(slot, index, func(step *MacroStep) {
					step.Buttons = removeKeys(step.Buttons, dpad)
					step.Buttons = append(step.Buttons, dpadDirectionKeys(direction, dpad)...)
				})
			},
		}))
	}
	pads = append(pads,
		m.macroStickPad(index, slot, true, step.LeftStick),
		m.macroStickPad(index, slot, false, step.RightStick),
	)
	return core.View{
		Class:    "flex flex-wrap justify-around gap-3",
		Children: pads,
	}
}

func (m *Model) macroStickPad(index, slot int, left bool, current StickDirection) core.Node {
	label := locales.ConfigMacroLeftStick(m.cx)
	prefix := "left-stick"
	if !left {
		label = locales.ConfigMacroRightStick(m.cx)
		prefix = "right-stick"
	}
	return DirectionPad(DirectionPadProps{
		TestID: fmt.Sprintf("config-macro-step-%d-%s", index, prefix),
		Label:  label,
		Name: func(direction Direction) string {
			return directionName(m.cx, direction)
		},
		Selected: func(direction Direction) bool {
			return stickDirection(direction) == current
		},
		OnSelect: func(direction Direction) {
			m.updateMacroStep(slot, index, func(step *MacroStep) {
				if left {
					step.LeftStick = stickDirection(direction)
					return
				}
				step.RightStick = stickDirection(direction)
			})
		},
	})
}

func directionName(cx *core.Scope, direction Direction) string {
	switch direction {
	case DirectionUp:
		return locales.ConfigDirectionUp(cx)
	case DirectionUpRight:
		return locales.ConfigDirectionUpRight(cx)
	case DirectionRight:
		return locales.ConfigDirectionRight(cx)
	case DirectionDownRight:
		return locales.ConfigDirectionDownRight(cx)
	case DirectionDown:
		return locales.ConfigDirectionDown(cx)
	case DirectionDownLeft:
		return locales.ConfigDirectionDownLeft(cx)
	case DirectionLeft:
		return locales.ConfigDirectionLeft(cx)
	case DirectionUpLeft:
		return locales.ConfigDirectionUpLeft(cx)
	default:
		return locales.ConfigDirectionNeutral(cx)
	}
}

func stickDirectionName(cx *core.Scope, direction StickDirection) string {
	return directionName(cx, directionFromStick(direction))
}

func stickDirectionGlyph(direction StickDirection) string {
	switch direction {
	case StickUp:
		return "↑"
	case StickUpRight:
		return "↗"
	case StickRight:
		return "→"
	case StickDownRight:
		return "↘"
	case StickDown:
		return "↓"
	case StickDownLeft:
		return "↙"
	case StickLeft:
		return "←"
	case StickUpLeft:
		return "↖"
	default:
		return "•"
	}
}

func stickDirection(direction Direction) StickDirection {
	switch direction {
	case DirectionUp:
		return StickUp
	case DirectionUpRight:
		return StickUpRight
	case DirectionRight:
		return StickRight
	case DirectionDownRight:
		return StickDownRight
	case DirectionDown:
		return StickDown
	case DirectionDownLeft:
		return StickDownLeft
	case DirectionLeft:
		return StickLeft
	case DirectionUpLeft:
		return StickUpLeft
	default:
		return StickNeutral
	}
}

func directionFromStick(direction StickDirection) Direction {
	switch direction {
	case StickUp:
		return DirectionUp
	case StickUpRight:
		return DirectionUpRight
	case StickRight:
		return DirectionRight
	case StickDownRight:
		return DirectionDownRight
	case StickDown:
		return DirectionDown
	case StickDownLeft:
		return DirectionDownLeft
	case StickLeft:
		return DirectionLeft
	case StickUpLeft:
		return DirectionUpLeft
	default:
		return DirectionNeutral
	}
}

func macroDPadLayout(layout MacroLayout) []Button {
	order := []Button{
		ButtonUp,
		ButtonRight,
		ButtonDown,
		ButtonLeft,
	}
	keys := make([]Button, 0, len(order))
	for _, key := range order {
		if containsKey(layout, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func dpadDirectionKeys(direction Direction, available []Button) []Button {
	var wanted []Button
	switch direction {
	case DirectionUp:
		wanted = []Button{ButtonUp}
	case DirectionUpRight:
		wanted = []Button{ButtonUp, ButtonRight}
	case DirectionRight:
		wanted = []Button{ButtonRight}
	case DirectionDownRight:
		wanted = []Button{ButtonDown, ButtonRight}
	case DirectionDown:
		wanted = []Button{ButtonDown}
	case DirectionDownLeft:
		wanted = []Button{ButtonDown, ButtonLeft}
	case DirectionLeft:
		wanted = []Button{ButtonLeft}
	case DirectionUpLeft:
		wanted = []Button{ButtonUp, ButtonLeft}
	}
	keys := make([]Button, 0, len(wanted))
	for _, key := range wanted {
		if containsKey(available, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func dpadSelected(direction Direction, buttons []Button, available []Button) bool {
	return sameKeySet(filterKeys(buttons, available), dpadDirectionKeys(direction, available))
}

func filterKeys(keys, allowed []Button) []Button {
	out := make([]Button, 0, len(keys))
	for _, key := range keys {
		if containsKey(allowed, key) {
			out = append(out, key)
		}
	}
	return out
}

func sameKeySet(left, right []Button) bool {
	if len(left) != len(right) {
		return false
	}
	for _, key := range left {
		if !containsKey(right, key) {
			return false
		}
	}
	return true
}

func removeKeys(keys, remove []Button) []Button {
	out := make([]Button, 0, len(keys))
	for _, key := range keys {
		if !containsKey(remove, key) {
			out = append(out, key)
		}
	}
	return out
}

func isDPadKey(key Button) bool {
	switch key {
	case ButtonUp, ButtonRight, ButtonDown, ButtonLeft:
		return true
	default:
		return false
	}
}

func (m *Model) defaultMacroButton(slot int) Button {
	for _, info := range m.capabilities().MacroInfos {
		if info.ID == slot {
			return info.Button
		}
	}
	return ""
}

func isDefaultMacro(macro Macro, button Button) bool {
	if macro.Loop || macro.Repeat != 0 || len(macro.Steps) != 1 || button == "" {
		return false
	}
	step := macro.Steps[0]
	return step.Duration == 100*time.Millisecond &&
		step.Pause == 20*time.Millisecond &&
		step.LeftStick == StickNeutral &&
		step.RightStick == StickNeutral &&
		len(step.Buttons) == 1 &&
		step.Buttons[0] == button
}

func defaultMacroForButton(button Button) Macro {
	return Macro{
		Steps: []MacroStep{{
			Duration: 100 * time.Millisecond,
			Pause:    20 * time.Millisecond,
			Buttons:  []Button{button},
		}},
	}
}

func (m *Model) requestClearMacro() {
	m.Update(func(state *State) {
		state.ClearingMacro = true
	})
}

func (m *Model) cancelClearMacro() {
	m.Update(func(state *State) {
		state.ClearingMacro = false
	})
}

func (m *Model) confirmClearMacro() {
	state := m.Configuration()
	slot := state.SelectedMacro
	button := m.defaultMacroButton(slot)
	m.Update(func(state *State) {
		state.ClearingMacro = false
		if button == "" {
			return
		}
		state.Draft.Macros[slot] = defaultMacroForButton(button)
		state.SelectedMacroStep = 0
		state.EditingMacroStep = -1
		state.DeletingMacroStep = -1
		state.MacroAddAnother = false
		state.Message = ""
		state.Error = ""
	})
}

func (m *Model) macroClearDialog() core.Node {
	const (
		popupClass   = "mx-4 w-full max-w-sm rounded-xl border border-border bg-surface p-5 shadow-xl"
		titleClass   = "text-base font-semibold " + textPrimaryClass
		messageClass = "text-sm " + textMutedClass
		actionsClass = "flex flex-wrap justify-end gap-2"
	)
	return base.Dialog{
		Open: func() bool {
			return m.Configuration().ClearingMacro
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				m.cancelClearMacro()
			}
		},
		BackdropClass:            "bg-black/60",
		BackdropTestID:           "config-macro-clear-backdrop",
		PopupClass:               popupClass,
		TestID:                   "config-macro-clear-dialog",
		Role:                     core.RoleAlertDialog,
		Label:                    locales.ConfigMacroClearTitle(m.cx),
		AccessibilityDescription: locales.ConfigMacroClearMessage(m.cx),
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				return core.View{
					Class: "flex flex-col gap-4",
					Children: []core.Node{
						core.Text{
							Class:       titleClass,
							ContentFunc: func() string { return locales.ConfigMacroClearTitle(m.cx) },
						},
						core.Text{
							Class:       messageClass,
							ContentFunc: func() string { return locales.ConfigMacroClearMessage(m.cx) },
						},
						core.View{
							Class: actionsClass,
							Children: []core.Node{
								m.configActionButton("config-macro-clear-cancel", locales.Close(m.cx), false, false, m.cancelClearMacro),
								m.configDangerActionButton("config-macro-clear-confirm", locales.ConfigMacroClear(m.cx), func() {
									m.confirmClearMacro()
								}),
							},
						},
					},
				}
			}),
		},
	}
}

func (m *Model) macroDeleteDialog() core.Node {
	const (
		popupClass   = "mx-4 w-full max-w-sm rounded-xl border border-border bg-surface p-5 shadow-xl"
		titleClass   = "text-base font-semibold " + textPrimaryClass
		messageClass = "text-sm " + textMutedClass
		actionsClass = "flex flex-wrap justify-end gap-2"
	)
	return base.Dialog{
		Open: func() bool {
			state := m.Configuration()
			return state.DeletingMacroStep >= 0
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				m.cancelDeleteMacroStep()
			}
		},
		BackdropClass:            "bg-black/60",
		BackdropTestID:           "config-macro-delete-backdrop",
		PopupClass:               popupClass,
		TestID:                   "config-macro-delete-dialog",
		Role:                     core.RoleAlertDialog,
		Label:                    locales.ConfigMacroDeleteStepTitle(m.cx),
		AccessibilityDescription: locales.ConfigMacroDeleteStepMessage(m.cx),
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				state := m.Configuration()
				slot := state.SelectedMacro
				index := state.DeletingMacroStep
				macro, ok := state.Draft.Macros[slot]
				if !ok || index < 0 || index >= len(macro.Steps) {
					return core.View{}
				}
				return core.View{
					Class: "flex flex-col gap-4",
					Children: []core.Node{
						core.Text{
							Class:       titleClass,
							ContentFunc: func() string { return locales.ConfigMacroDeleteStepTitle(m.cx) },
						},
						core.Text{
							Class:       messageClass,
							ContentFunc: func() string { return locales.ConfigMacroDeleteStepMessage(m.cx) },
						},
						core.View{
							Class: actionsClass,
							Children: []core.Node{
								m.configActionButton("config-macro-delete-cancel", locales.Close(m.cx), false, false, m.cancelDeleteMacroStep),
								m.configDangerActionButton("config-macro-delete-confirm", locales.ConfigMacroDelete(m.cx), func() {
									m.deleteMacroStep(slot, index)
									m.cancelDeleteMacroStep()
								}),
							},
						},
					},
				}
			}),
		},
	}
}

func (m *Model) requestDeleteMacroStep(index int) {
	m.Update(func(state *State) {
		state.DeletingMacroStep = index
	})
}

func (m *Model) cancelDeleteMacroStep() {
	m.Update(func(state *State) {
		state.DeletingMacroStep = -1
	})
}

func (m *Model) duplicateMacroStep(slot, index int) {
	m.Update(func(state *State) {
		macro := state.Draft.Macros[slot]
		if len(macro.Steps) >= 16 || index < 0 || index >= len(macro.Steps) {
			return
		}
		source := macro.Steps[index]
		copyStep := MacroStep{
			Duration:   source.Duration,
			Pause:      source.Pause,
			Buttons:    append([]Button(nil), source.Buttons...),
			LeftStick:  source.LeftStick,
			RightStick: source.RightStick,
		}
		macro.Steps = append(macro.Steps[:index+1], append([]MacroStep{copyStep}, macro.Steps[index+1:]...)...)
		state.Draft.Macros[slot] = macro
		state.SelectedMacroStep = index + 1
		state.EditingMacroStep = index + 1
		state.MacroAddAnother = false
	})
}

func (m *Model) deleteMacroStep(slot, index int) {
	m.Update(func(state *State) {
		macro := state.Draft.Macros[slot]
		if index < 0 || index >= len(macro.Steps) || len(macro.Steps) <= 1 {
			state.DeletingMacroStep = -1
			return
		}
		editorOpen := state.EditingMacroStep >= 0
		macro.Steps = append(macro.Steps[:index], macro.Steps[index+1:]...)
		state.Draft.Macros[slot] = macro
		if index < state.SelectedMacroStep {
			state.SelectedMacroStep--
		}
		if state.SelectedMacroStep >= len(macro.Steps) {
			state.SelectedMacroStep = len(macro.Steps) - 1
		}
		if editorOpen {
			if index < state.EditingMacroStep {
				state.EditingMacroStep--
			}
			if state.EditingMacroStep >= len(macro.Steps) {
				state.EditingMacroStep = len(macro.Steps) - 1
			}
		}
		state.DeletingMacroStep = -1
	})
}

func (m *Model) closeMacroStep() {
	m.Update(func(state *State) {
		state.EditingMacroStep = -1
		state.DeletingMacroStep = -1
		state.MacroAddAnother = false
	})
}

// finishMacroStep closes the step dialog, or appends and opens a fresh step
// when "add another step" is enabled.
func (m *Model) finishMacroStep() {
	state := m.Configuration()
	slot := state.SelectedMacro
	macro, ok := state.Draft.Macros[slot]
	if !state.MacroAddAnother || !ok || len(macro.Steps) >= 16 {
		m.closeMacroStep()
		return
	}
	m.Update(func(state *State) {
		macro := state.Draft.Macros[slot]
		if len(macro.Steps) >= 16 {
			return
		}
		macro.Steps = append(macro.Steps, MacroStep{
			Duration: 20 * time.Millisecond,
			Pause:    20 * time.Millisecond,
		})
		state.Draft.Macros[slot] = macro
		state.SelectedMacro = slot
		state.SelectedMacroStep = len(macro.Steps) - 1
		state.EditingMacroStep = len(macro.Steps) - 1
		state.DeletingMacroStep = -1
		state.Message = ""
		state.Error = ""
	})
}

func (m *Model) macroStepSummary(step MacroStep) string {
	names := make([]string, 0, len(step.Buttons)+2)
	for _, key := range step.Buttons {
		names = append(names, keyName(key))
	}
	if step.LeftStick != StickNeutral {
		names = append(names, "LS "+stickDirectionName(m.cx, step.LeftStick))
	}
	if step.RightStick != StickNeutral {
		names = append(names, "RS "+stickDirectionName(m.cx, step.RightStick))
	}
	if len(names) == 0 {
		return locales.ConfigMacroPause(m.cx)
	}
	return strings.Join(names, ", ")
}

// macroButtonLayout removes the analog-stick placeholders and the d-pad keys
// from the firmware's macro columns. The d-pad has its own direction control,
// and buttons begin at wire bit 8.
func macroButtonLayout(layout MacroLayout) MacroLayout {
	out := make(MacroLayout, 0, len(layout))
	for _, key := range layout {
		if key == ButtonL3D || key == ButtonR3D || isDPadKey(key) {
			continue
		}
		out = append(out, key)
	}
	return out
}

func macroSlots(state *State, caps *ControllerCapabilities) []int {
	slots := supportedMacroSlots(caps)
	if len(slots) == 0 {
		for slot := range state.Draft.Macros {
			slots = append(slots, slot)
		}
		sort.Ints(slots)
	}
	return slots
}

func containsInt(values []int, value int) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func (m *Model) updateMacro(slot int, change func(*Macro)) {
	m.UpdateDraft(func(snapshot *Snapshot) {
		macro, ok := snapshot.Macros[slot]
		if !ok {
			macro = newMacro(slot)
		}
		change(&macro)
		snapshot.Macros[slot] = macro
	})
}

func (m *Model) updateMacroStep(slot, index int, change func(*MacroStep)) {
	m.updateMacro(slot, func(macro *Macro) {
		if index >= 0 && index < len(macro.Steps) {
			change(&macro.Steps[index])
		}
	})
}
