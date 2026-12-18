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
	return m.currentScreen() == screenConfigure
}

// openControllerConfiguration enters controller configuration at Joysticks.
func (m *appModel) openControllerConfiguration() {
	m.enterControllerConfiguration(configui.SectionSticks, false)
}

// selectControllerConfiguration switches to another configuration option in
// place, replacing the current configuration route.
func (m *appModel) selectControllerConfiguration(section configui.Section) {
	m.enterControllerConfiguration(section, true)
}

func (m *appModel) enterControllerConfiguration(section configui.Section, replace bool) {
	if !hasDevice(m.connected.Get()) {
		m.openGamepad()
		return
	}
	m.stopScanning()
	m.stopControllerPreview()
	m.configuration.StopButtonCapture()
	route := configRoute(section)
	if replace && m.configuringController() {
		m.nav.Replace(route)
	} else {
		m.nav.Push(route)
	}
	switch section {
	case configui.SectionSticks, configui.SectionTriggers, configui.SectionButtons, configui.SectionMotors:
		m.cx.Post(m.configuration.StartStickTracking)
	default:
		m.configuration.StopStickTracking()
	}
	m.configuration.Update(func(state *configui.State) {
		state.Message = ""
		state.Error = ""
		state.PickingButton = -1
		state.PickingList = false
		state.EditingMacroStep = -1
		state.DeletingMacroStep = -1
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
				configui.SectionSticks,
			),
			m.controllerConfigurationButton(
				triggersTriggerID,
				triggersLabelID,
				triggerIcon,
				locales.CapabilitiesTriggers,
				configui.SectionTriggers,
			),
			m.controllerConfigurationButton(
				buttonsTriggerID,
				buttonsLabelID,
				lucide.GamepadDirectional,
				locales.CapabilitiesButtons,
				configui.SectionButtons,
			),
			m.controllerConfigurationButton(
				vibrationTriggerID,
				vibrationLabelID,
				lucide.Vibrate,
				locales.ControllerConfigurationVibration,
				configui.SectionMotors,
			),
			m.controllerConfigurationButton(
				turboTriggerID,
				turboLabelID,
				lucide.Zap,
				locales.ControllerConfigurationTurbo,
				configui.SectionTurbo,
			),
			m.controllerConfigurationButton(
				lightsTriggerID,
				lightsLabelID,
				lucide.Lightbulb,
				locales.CapabilitiesLights,
				configui.SectionLights,
			),
			m.controllerConfigurationButton(
				macrosTriggerID,
				macrosLabelID,
				lucide.Layers,
				locales.CapabilitiesMacros,
				configui.SectionMacros,
			),
		},
	}
}

func (m *appModel) controllerConfigurationButton(testID, labelTestID string, icon func() *core.SVG, label func(*core.Scope) string, section configui.Section) core.Node {
	active := func() bool {
		return m.configuringController() && m.currentRoute().Section == section
	}
	return m.sidebarItemHighlightExpanded(
		testID,
		icon,
		func() string { return label(m.cx) },
		labelTestID,
		active,
		active,
		func() bool { return !m.sidebarNarrow() },
		func() { m.selectControllerConfiguration(section) },
	)
}

func (m *appModel) controllerConfigurationScreen() core.Node {
	const (
		screenID = "controller-config-screen"
		scrollID = "controller-config-scroll"
	)
	return screens.Configuration(screens.ConfigurationProps{
		ScreenTestID: screenID,
		ScrollTestID: scrollID,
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

// configurationSection returns the active editor section from the route.
func (m *appModel) configurationSection() configui.Section {
	return m.currentRoute().Section
}

func (m *appModel) controllerConfigurationTitle() string {
	switch m.configurationSection() {
	case configui.SectionTriggers:
		return locales.CapabilitiesTriggers(m.cx)
	case configui.SectionButtons:
		return locales.CapabilitiesButtons(m.cx)
	case configui.SectionMotors:
		return locales.ControllerConfigurationVibration(m.cx)
	case configui.SectionTurbo:
		return locales.ControllerConfigurationTurbo(m.cx)
	case configui.SectionLights:
		return locales.CapabilitiesLights(m.cx)
	case configui.SectionMacros:
		return locales.CapabilitiesMacros(m.cx)
	default:
		return locales.CapabilitiesJoysticks(m.cx)
	}
}
