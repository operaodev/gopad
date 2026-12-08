package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/ui/screens"
	configui "github.com/operaodev/gopad/ui/screens/configuration"
)

// configuringController reports whether the sidebar shows controller options.
func (m *appModel) configuringController() bool {
	switch m.screen.Get() {
	case screenConfigureJoysticks, screenConfigureTriggers, screenConfigureButtons,
		screenConfigureVibration, screenConfigureTurbo, screenConfigureLights, screenConfigureMacros:
		return true
	default:
		return false
	}
}

// openControllerConfiguration enters controller configuration at Joysticks.
func (m *appModel) openControllerConfiguration() {
	m.openControllerConfigurationScreen(screenConfigureJoysticks)
}

func (m *appModel) openControllerConfigurationScreen(screen appScreen) {
	if !hasDevice(m.connected.Get()) {
		m.openGamepad()
		return
	}
	m.stopScanning()
	m.stopControllerPreview()
	m.configuration.StopButtonCapture()
	m.screen.Set(screen)
	if screen == screenConfigureJoysticks || screen == screenConfigureTriggers || screen == screenConfigureVibration {
		m.cx.Post(m.configuration.StartStickTracking)
	} else {
		m.configuration.StopStickTracking()
	}
	m.configuration.Update(func(state *configui.State) {
		state.Message = ""
		state.Error = ""
		state.PickingButton = -1
		state.PickingList = false
		state.EditingMacroStep = -1
	})
	m.configuration.Ensure()
}

func (m *appModel) controllerConfigurationSidebar() core.Node {
	const (
		testID = "controller-config-sidebar"
		class  = configurationSidebarClass

		joysticksTriggerID = "config-joysticks-trigger"
		joysticksLabelID   = "sidebar-config-joysticks-label"

		triggersTriggerID = "config-triggers-trigger"
		triggersLabelID   = "sidebar-config-triggers-label"

		buttonsTriggerID = "config-buttons-trigger"
		buttonsLabelID   = "sidebar-config-buttons-label"

		vibrationTriggerID = "config-vibration-trigger"
		vibrationLabelID   = "sidebar-config-vibration-label"

		turboTriggerID = "config-turbo-trigger"
		turboLabelID   = "sidebar-config-turbo-label"

		lightsTriggerID = "config-lights-trigger"
		lightsLabelID   = "sidebar-config-lights-label"

		macrosTriggerID = "config-macros-trigger"
		macrosLabelID   = "sidebar-config-macros-label"
	)

	return core.View{
		TestID: testID,
		Class:  class,
		StyleFunc: func() core.Style {
			width := core.Pt(224)
			if m.sidebarNarrow() {
				width = core.Pt(56)
			}
			return core.Style{Width: width}
		},
		Children: []core.Node{
			m.controllerConfigurationButton(
				joysticksTriggerID,
				joysticksLabelID,
				lucide.Joystick,
				locales.CapabilitiesJoysticks,
				screenConfigureJoysticks,
			),
			m.controllerConfigurationButton(
				triggersTriggerID,
				triggersLabelID,
				triggerIcon,
				locales.CapabilitiesTriggers,
				screenConfigureTriggers,
			),
			m.controllerConfigurationButton(
				buttonsTriggerID,
				buttonsLabelID,
				lucide.GamepadDirectional,
				locales.CapabilitiesButtons,
				screenConfigureButtons,
			),
			m.controllerConfigurationButton(
				vibrationTriggerID,
				vibrationLabelID,
				lucide.Vibrate,
				locales.ControllerConfigurationVibration,
				screenConfigureVibration,
			),
			m.controllerConfigurationButton(
				turboTriggerID,
				turboLabelID,
				lucide.Zap,
				locales.ControllerConfigurationTurbo,
				screenConfigureTurbo,
			),
			m.controllerConfigurationButton(
				lightsTriggerID,
				lightsLabelID,
				lucide.Lightbulb,
				locales.CapabilitiesLights,
				screenConfigureLights,
			),
			m.controllerConfigurationButton(
				macrosTriggerID,
				macrosLabelID,
				lucide.Layers,
				locales.CapabilitiesMacros,
				screenConfigureMacros,
			),
		},
	}
}

func (m *appModel) controllerConfigurationButton(testID, labelTestID string, icon func() *core.SVG, label func(*core.Scope) string, screen appScreen) core.Node {
	return m.sidebarItemHighlightExpanded(
		testID,
		icon,
		func() string { return label(m.cx) },
		labelTestID,
		func() bool { return m.screen.Get() == screen },
		func() bool { return m.screen.Get() == screen },
		func() bool { return !m.sidebarNarrow() },
		func() { m.openControllerConfigurationScreen(screen) },
	)
}

func (m *appModel) controllerConfigurationScreen() core.Node {
	const (
		screenID = "controller-config-screen"
		scrollID = "controller-config-scroll"
		backID   = "controller-config-back"
		titleID  = "controller-config-title"
	)
	return screens.Configuration(screens.ConfigurationProps{
		ScreenTestID: screenID,
		ScrollTestID: scrollID,
		BackTestID:   backID,
		BackLabel:    locales.Back(m.cx),
		OnBack:       m.openGamepad,
		TitleTestID:  titleID,
		Title:        m.controllerConfigurationTitle(),
		Subtitle:     locales.ControllerConfigurationSubtitle(m.cx),
		Editor: core.Dynamic(func(*core.Scope) core.Node {
			return m.configuration.Editor(m.configurationSection())
		}),
		Footer: core.Dynamic(func(*core.Scope) core.Node {
			state := m.configuration.Configuration()
			if !state.Loaded {
				return core.Group(nil)
			}
			return m.configuration.Footer(state, m.configurationSection())
		}),
	})
}

// configurationSection maps the open screen to the editor section.
func (m *appModel) configurationSection() configui.Section {
	switch m.screen.Get() {
	case screenConfigureButtons:
		return configui.SectionButtons
	case screenConfigureTriggers:
		return configui.SectionTriggers
	case screenConfigureVibration:
		return configui.SectionMotors
	case screenConfigureTurbo:
		return configui.SectionTurbo
	case screenConfigureLights:
		return configui.SectionLights
	case screenConfigureMacros:
		return configui.SectionMacros
	default:
		return configui.SectionSticks
	}
}

func (m *appModel) controllerConfigurationTitle() string {
	switch m.screen.Get() {
	case screenConfigureTriggers:
		return locales.CapabilitiesTriggers(m.cx)
	case screenConfigureButtons:
		return locales.CapabilitiesButtons(m.cx)
	case screenConfigureVibration:
		return locales.ControllerConfigurationVibration(m.cx)
	case screenConfigureTurbo:
		return locales.ControllerConfigurationTurbo(m.cx)
	case screenConfigureLights:
		return locales.CapabilitiesLights(m.cx)
	case screenConfigureMacros:
		return locales.CapabilitiesMacros(m.cx)
	default:
		return locales.CapabilitiesJoysticks(m.cx)
	}
}
