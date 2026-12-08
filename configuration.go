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
	if screen == screenConfigureJoysticks || screen == screenConfigureTriggers {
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
	return core.Dynamic(func(*core.Scope) core.Node {
		state := m.configuration()
		section := m.configurationSectionForScreen()

		var editor core.Node
		switch {
		case state.Loading:
			editor = m.configurationLoadingCard(locales.ConfigLoading(m.cx))
		case !state.Loaded:
			if state.Error != "" {
				editor = core.View{Class: "flex flex-col gap-3", Children: []core.Node{
					m.configurationLoadingCard(locales.ConfigUnavailable(m.cx) + " " + state.Error),
					core.View{Class: "flex justify-end", Children: []core.Node{
						m.configActionButton("config-retry", locales.ConfigRetry(m.cx), false, false, m.ensureControllerConfiguration),
					}},
				}}
			} else {
				editor = m.configurationLoadingCard(locales.ConfigLoading(m.cx))
			}
		default:
			switch section {
			case configButtons:
				editor = m.buttonsEditor(state)
			case configTriggers:
				editor = m.triggersEditor(state)
			case configMotors:
				editor = m.vibrationEditor(state)
			case configTurbo:
				editor = m.turboEditor(state)
			case configLights:
				editor = m.lightsEditor(state)
			case configMacros:
				editor = m.macrosEditor(state)
			default:
				editor = m.sticksEditor(state)
			}
		}

		children := []core.Node{
			core.Scroll{Class: scrollFillClass, Children: []core.Node{
				core.View{Class: pageContentFullClass, Children: []core.Node{
					m.pageHeader(pageHeader{
						backTestID:  "controller-config-back",
						back:        m.openGamepad,
						titleTestID: "controller-config-title",
						title:       m.controllerConfigurationTitle,
						subtitle:    func() string { return locales.ControllerConfigurationSubtitle(m.cx) },
					}),
					editor,
				}},
			}},
		}
		if state.Loaded {
			children = append(children, m.configurationFooter(state, section))
		}
		return core.View{TestID: "controller-config-screen", Class: "flex min-h-0 flex-1 flex-col", Children: children}
	})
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
