package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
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
	m.screen.Set(screen)
	if screen == screenConfigureJoysticks || screen == screenConfigureTriggers || screen == screenConfigureVibration {
		m.cx.Post(m.startStickTracking)
	} else {
		m.stopStickTracking()
	}
	m.updateConfiguration(func(state *configurationState) {
		state.Message = ""
		state.Error = ""
		state.PickingButton = -1
		state.PickingGlobal = -1
	})
	m.ensureControllerConfiguration()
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
				gamepadVibrationIcon,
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
	return m.sidebarItemExpanded(
		testID,
		icon,
		func() string { return label(m.cx) },
		labelTestID,
		func() bool { return m.screen.Get() == screen },
		func() { m.openControllerConfigurationScreen(screen) },
	)
}

func (m *appModel) controllerConfigurationScreen() core.Node {
	const (
		screenID    = "controller-config-screen"
		screenClass = "flex min-h-0 flex-1 flex-col"
		backID      = "controller-config-back"
		titleID     = "controller-config-title"
	)
	return core.View{
		TestID: screenID,
		Class:  screenClass,
		Children: []core.Node{
			core.Scroll{
				TestID: "controller-config-scroll",
				Class:  scrollFillClass,
				Children: []core.Node{
					core.View{
						Class: pageContentFullClass,
						Children: []core.Node{
							m.pageHeader(pageHeader{
								backTestID:  backID,
								back:        m.openGamepad,
								titleTestID: titleID,
								title:       m.controllerConfigurationTitle,
								subtitle: func() string {
									return locales.ControllerConfigurationSubtitle(m.cx)
								},
							}),
							core.Dynamic(func(*core.Scope) core.Node {
								return m.controllerConfigurationEditor()
							}),
						},
					},
				},
			},
			core.Dynamic(func(*core.Scope) core.Node {
				state := m.configuration()
				if !state.Loaded {
					return core.Group(nil)
				}
				return m.configurationFooter(state, m.configurationSectionForScreen())
			}),
		},
	}
}

// controllerConfigurationEditor rebuilds only the section editor, leaving the
// surrounding scroll view in place so its offset survives every adjustment.
func (m *appModel) controllerConfigurationEditor() core.Node {
	state := m.configuration()
	section := m.configurationSectionForScreen()

	switch {
	case state.Loading:
		return m.configurationLoadingCard(locales.ConfigLoading(m.cx))
	case !state.Loaded:
		if state.Error != "" {
			return core.View{
				Class: "flex flex-col gap-3",
				Children: []core.Node{
					m.configurationLoadingCard(locales.ConfigUnavailable(m.cx) + " " + state.Error),
					core.View{
						Class: "flex justify-end",
						Children: []core.Node{
							m.configActionButton("config-retry", locales.ConfigRetry(m.cx), false, false, m.ensureControllerConfiguration),
						},
					},
				},
			}
		}
		return m.configurationLoadingCard(locales.ConfigLoading(m.cx))
	}

	switch section {
	case configButtons:
		return m.buttonsEditor(state)
	case configTriggers:
		return m.triggersEditor(state)
	case configMotors:
		return m.vibrationEditor(state)
	case configTurbo:
		return m.turboEditor(state)
	case configLights:
		return m.lightsEditor(state)
	case configMacros:
		return m.macrosEditor(state)
	default:
		return m.sticksEditor(state)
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
