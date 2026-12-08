package configuration

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	"github.com/operaodev/gopad/ui/icons"
)

func (m *Model) turboEditor(state *State) core.Node {
	const (
		editorID    = "config-turbo-editor"
		editorClass = "flex flex-col gap-4"
		keysClass   = "grid grid-cols-2 gap-3 sm:grid-cols-4"
	)
	turbo := state.Draft.Turbo
	cycle := func(key services.KeyCode) {
		m.UpdateDraft(func(snapshot *Snapshot) {
			for i := range snapshot.Turbo.Keys {
				if snapshot.Turbo.Keys[i].Key != key {
					continue
				}
				switch snapshot.Turbo.Keys[i].Mode {
				case services.TurboNone:
					snapshot.Turbo.Keys[i].Mode = services.TurboManual
				case services.TurboManual:
					snapshot.Turbo.Keys[i].Mode = services.TurboAutomatic
				default:
					snapshot.Turbo.Keys[i].Mode = services.TurboNone
				}
				return
			}
			snapshot.Turbo.Keys = append(snapshot.Turbo.Keys, services.TurboKey{Key: key, Mode: services.TurboManual})
		})
	}

	keys := make([]core.Node, 0, len(turbo.Supported))
	for _, key := range turbo.Supported {
		mode := turboMode(turbo.Keys, key)
		keys = append(keys, m.turboKeyButton(key, mode, func() { cycle(key) }))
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
					0,
					255,
					1,
					rawFormat,
					func(value float64) {
						m.UpdateDraft(func(snapshot *Snapshot) {
							snapshot.Turbo.Speed = byte(value)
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

func (m *Model) turboKeyButton(key services.KeyCode, mode services.TurboMode, press func()) core.Node {
	const (
		buttonClass = "flex min-h-24 flex-col items-center justify-center gap-1.5 rounded-xl border-2 px-2 py-3 transition-colors"
		iconClass   = "size-8"
		labelClass  = "text-[10px] font-semibold"
	)
	modeLabel := locales.ConfigOff(m.cx)
	class := buttonClass + " border-line bg-inset-soft text-text-muted"
	iconColor := core.Color(0)
	switch mode {
	case services.TurboManual:
		class = buttonClass + " border-selection-border bg-selected-fill text-accent"
		iconColor = m.cx.Palette().Accent
		modeLabel = locales.ConfigManual(m.cx)
	case services.TurboAutomatic:
		class = buttonClass + " border-warning-border bg-warning-surface text-warning-text"
		if color, ok := m.cx.Palette().Colors["warning-text"]; ok {
			iconColor = color
		}
		modeLabel = locales.ConfigAutomatic(m.cx)
	}
	var visual core.Node
	if icon := icons.ControllerSource(key); icon != nil {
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
		TestID: fmt.Sprintf("config-turbo-key-%d", uint16(key)),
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

// TurboMode returns the turbo mode assigned to a key.
func TurboMode(keys []services.TurboKey, key services.KeyCode) services.TurboMode {
	return turboMode(keys, key)
}

func turboMode(keys []services.TurboKey, key services.KeyCode) services.TurboMode {
	for _, candidate := range keys {
		if candidate.Key == key {
			return candidate.Mode
		}
	}
	return services.TurboNone
}
