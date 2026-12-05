package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

// gamepadButton is the sidebar entry for the gamepad section. Its icon is a
// connected gamepad while a controller is active and the crossed-out one
// otherwise.
func (m *appModel) gamepadButton() core.Node {
	return m.sidebarItem(
		"gamepad-trigger",
		m.gamepadIcon,
		func() string { return locales.GamepadSection(m.cx) },
		"sidebar-gamepad-label",
		func() bool { return m.screen.Get() == screenGamepad },
		m.openGamepad,
	)
}

func (m *appModel) gamepadIcon() *core.SVG {
	if hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) {
		return lucide.Gamepad2()
	}
	return gamepadOffIcon()
}

// gamepadScreen shows the controller's state. With no controller it fills the
// whole content area with the shared empty state; with one it shows the
// connected card under the section header.
func (m *appModel) gamepadScreen() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-screen", Class: "min-h-0 flex-1", Children: []core.Node{
				core.View{Class: "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
					m.pageHeader(pageHeader{
						backTestID:  "gamepad-back",
						back:        m.showDashboard,
						titleTestID: "gamepad-title",
						title:       func() string { return locales.GamepadSection(m.cx) },
						subtitle:    func() string { return locales.GamepadSubtitle(m.cx) },
					}),
					m.connectedHero(),
				}},
			}}
		},
		Else: func(*core.Scope) core.Node {
			return core.View{
				TestID:   "gamepad-screen",
				Class:    "flex min-h-0 flex-1 items-center justify-center px-4 py-8",
				Children: []core.Node{m.homeEmptyState()},
			}
		},
	}
}
