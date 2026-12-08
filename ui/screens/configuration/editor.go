package configuration

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/locales"
)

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

	switch section {
	case SectionButtons:
		return m.buttonsEditor(state)
	case SectionTriggers:
		return m.triggersEditor(state)
	case SectionMotors:
		return m.vibrationEditor(state)
	case SectionTurbo:
		return m.turboEditor(state)
	case SectionLights:
		return m.lightsEditor(state)
	case SectionMacros:
		return m.macrosEditor(state)
	default:
		return m.sticksEditor(state)
	}
}
