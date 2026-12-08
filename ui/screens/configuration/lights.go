package configuration

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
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
	update := func(change func(*services.Light)) {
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
			update(func(light *services.Light) {
				light.R, light.G, light.B = preset.r, preset.g, preset.b
			})
		}))
	}

	colorSliders := core.View{
		Class: "grid grid-cols-3 gap-3",
		Children: []core.Node{
			m.configSlider("config-light-r", "R", float64(light.R), 0, 255, 1, rawFormat, func(value float64) {
				update(func(light *services.Light) { light.R = int(value) })
			}),
			m.configSlider("config-light-g", "G", float64(light.G), 0, 255, 1, rawFormat, func(value float64) {
				update(func(light *services.Light) { light.G = int(value) })
			}),
			m.configSlider("config-light-b", "B", float64(light.B), 0, 255, 1, rawFormat, func(value float64) {
				update(func(light *services.Light) { light.B = int(value) })
			}),
		},
	}
	colorCard := m.configCard(
		locales.ConfigColor(m.cx),
		fmt.Sprintf("%d, %d, %d", light.R, light.G, light.B),
		m.lightColorPicker(light, func(color core.Color) {
			update(func(light *services.Light) { setLightColor(light, color) })
		}, colorSliders, core.View{Class: "flex flex-wrap gap-3", Children: presetButtons}),
	)

	brightnessChildren := []core.Node{
		m.configSlider("config-light-brightness", locales.ConfigBrightness(m.cx), float64(light.Brightness), 0, 255, 1, rawFormat, func(value float64) {
			update(func(light *services.Light) { light.Brightness = int(value) })
		}),
		m.configSlider("config-light-speed", locales.ConfigSpeed(m.cx), float64(light.Speed), 0, 2047, 1, rawFormat, func(value float64) {
			update(func(light *services.Light) { light.SetSpeed(int(value)) })
		}),
		m.configSwitch("config-light-breathing", locales.ConfigBreathing(m.cx), light.Breathing, func(value bool) {
			update(func(light *services.Light) { light.SetBreathing(value) })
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
						target.R, target.G, target.B = source.R, source.G, source.B
						target.Brightness = source.Brightness
						target.SetSpeed(source.Speed)
						target.SetBreathing(source.Breathing)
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

func (m *Model) lightZoneNav(lights []services.Light, selected int) core.Node {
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
		color := core.RGB(uint32(light.R)<<16 | uint32(light.G)<<8 | uint32(light.B))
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

func (m *Model) lightColorPicker(light services.Light, onChange func(core.Color), extra ...core.Node) core.Node {
	const (
		pickerClass  = "flex flex-col gap-4"
		previewClass = "flex h-24 items-center justify-center rounded-2xl border border-border"
		areaClass    = "relative self-center rounded-xl border border-border shadow-sm"
		hueClass     = "flex flex-col gap-2"
	)
	children := []core.Node{
		base.ColorSwatch{
			TestID: "config-light-preview",
			Class:  previewClass,
			Children: []core.Node{
				core.Icon{Class: "size-8 drop-shadow " + onColorTextClass, SVG: lucide.Lightbulb()},
			},
		},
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

func (m *Model) lightPresetButton(preset lightPreset, light services.Light, press func()) core.Node {
	selected := light.R == preset.r && light.G == preset.g && light.B == preset.b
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

func lightColor(light services.Light) core.Color {
	return core.RGB(uint32(light.R)<<16 | uint32(light.G)<<8 | uint32(light.B))
}

func setLightColor(light *services.Light, color core.Color) {
	value := uint32(color)
	light.R = int(value >> 24 & 0xff)
	light.G = int(value >> 16 & 0xff)
	light.B = int(value >> 8 & 0xff)
}
