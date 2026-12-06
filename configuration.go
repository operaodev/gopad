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
	m.closeAccount()
	m.screen.Set(screen)
}

func (m *appModel) controllerConfigurationSidebar() core.Node {
	return core.View{TestID: "controller-config-sidebar", Class: "flex flex-col gap-1 px-2 pt-3", Children: []core.Node{
		m.sidebarItem(
			"sidebar-gopad",
			func() *core.SVG { return lucide.Gamepad2() },
			func() string { return locales.AppName(m.cx) },
			"sidebar-gopad-label",
			func() bool { return false },
			m.openGamepad,
		),
		core.View{Class: "mx-1.5 my-2 h-px bg-[#dce6ef] dark:bg-[#2a475e]"},
		m.controllerConfigurationButton(
			"config-joysticks-trigger",
			"sidebar-config-joysticks-label",
			func() *core.SVG { return lucide.Joystick() },
			func() string { return locales.CapabilitiesJoysticks(m.cx) },
			screenConfigureJoysticks,
		),
		m.controllerConfigurationButton(
			"config-triggers-trigger",
			"sidebar-config-triggers-label",
			func() *core.SVG { return triggerIcon() },
			func() string { return locales.CapabilitiesTriggers(m.cx) },
			screenConfigureTriggers,
		),
		m.controllerConfigurationButton(
			"config-buttons-trigger",
			"sidebar-config-buttons-label",
			func() *core.SVG { return lucide.GamepadDirectional() },
			func() string { return locales.CapabilitiesButtons(m.cx) },
			screenConfigureButtons,
		),
		m.controllerConfigurationButton(
			"config-vibration-trigger",
			"sidebar-config-vibration-label",
			func() *core.SVG { return lucide.Vibrate() },
			func() string { return locales.ControllerConfigurationVibration(m.cx) },
			screenConfigureVibration,
		),
		m.controllerConfigurationButton(
			"config-turbo-trigger",
			"sidebar-config-turbo-label",
			func() *core.SVG { return lucide.Zap() },
			func() string { return locales.ControllerConfigurationTurbo(m.cx) },
			screenConfigureTurbo,
		),
		m.controllerConfigurationButton(
			"config-lights-trigger",
			"sidebar-config-lights-label",
			func() *core.SVG { return lucide.Lightbulb() },
			func() string { return locales.CapabilitiesLights(m.cx) },
			screenConfigureLights,
		),
		m.controllerConfigurationButton(
			"config-macros-trigger",
			"sidebar-config-macros-label",
			func() *core.SVG { return lucide.Layers() },
			func() string { return locales.CapabilitiesMacros(m.cx) },
			screenConfigureMacros,
		),
	}}
}

func (m *appModel) controllerConfigurationButton(testID, labelTestID string, icon func() *core.SVG, label func() string, screen appScreen) core.Node {
	return m.sidebarItem(
		testID,
		icon,
		label,
		labelTestID,
		func() bool { return m.screen.Get() == screen },
		func() { m.openControllerConfigurationScreen(screen) },
	)
}

func (m *appModel) controllerConfigurationScreen() core.Node {
	return core.Scroll{TestID: "controller-config-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
			m.pageHeader(pageHeader{
				backTestID:  "controller-config-back",
				back:        m.openGamepad,
				titleTestID: "controller-config-title",
				title:       m.controllerConfigurationTitle,
				subtitle:    func() string { return locales.ControllerConfigurationSubtitle(m.cx) },
			}),
			m.settingsPlaceholder(),
		}},
	}}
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
