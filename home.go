package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

// home is the app's shell: the navigation rail and the current screen.
func (m *appModel) home() core.Node {
	return core.View{
		TestID: "app",
		Class:  "flex h-full w-full bg-[#f2f3f5] dark:bg-[#171a21] text-[#1b2838] dark:text-[#c6d4df]",
		Style:  core.Style{PaddingEnv: core.EnvAll(core.EnvSafeArea)},
		Children: []core.Node{
			m.sidebar(),
			core.View{Class: "flex min-h-0 min-w-0 flex-1 flex-col", Children: []core.Node{
				m.mainContent(),
			}},
		},
	}
}

func (m *appModel) sidebar() core.Node {
	return core.View{
		TestID: "sidebar",
		ClassFunc: func() string {
			if m.sidebarExpanded() {
				return "flex h-full w-56 shrink-0 flex-col border-r border-[#cfd8e3] dark:border-[#2a475e] bg-white dark:bg-[#1b2838]"
			}
			return "flex h-full w-14 shrink-0 flex-col border-r border-[#cfd8e3] dark:border-[#2a475e] bg-white dark:bg-[#1b2838]"
		},
		Children: []core.Node{
			core.Show{
				When: m.configuringController,
				Then: func(*core.Scope) core.Node {
					return m.controllerConfigurationSidebar()
				},
				Else: func(*core.Scope) core.Node {
					return m.mainSidebar()
				},
			},
			core.View{Class: "mt-auto flex flex-col gap-1 px-2 pb-3", Children: []core.Node{
				core.Show{
					When: func() bool { return !m.sidebarNarrow() },
					Then: func(*core.Scope) core.Node {
						return core.View{Class: "flex flex-col gap-1", Children: []core.Node{
							core.View{Class: "mb-1 h-px w-full bg-[#dce6ef] dark:bg-[#2a475e]"},
							m.sidebarToggle(),
						}}
					},
				},
			}},
		},
	}
}

func (m *appModel) mainSidebar() core.Node {
	return core.View{TestID: "main-sidebar", Class: "flex flex-col gap-1 px-2 pt-3", Children: []core.Node{
		m.sidebarItem(
			"sidebar-gopad-main",
			func() *core.SVG { return lucide.Gamepad2() },
			func() string { return locales.AppName(m.cx) },
			"sidebar-gopad-main-label",
			func() bool { return m.screen.Get() == screenDashboard },
			m.showDashboard,
		),
		core.View{Class: "mx-1.5 my-2 h-px bg-[#dce6ef] dark:bg-[#2a475e]"},
		m.gamepadButton(),
		m.connectionButton(),
		m.settingsButton(),
		m.accountPopover(),
	}}
}

func (m *appModel) sidebarTrigger(icon func() *core.SVG, label func() string, labelTestID string) core.Node {
	return core.View{
		ClassFunc: func() string {
			if m.sidebarExpanded() {
				return "flex w-full items-center gap-3"
			}
			return "flex w-full items-center justify-center"
		},
		Children: []core.Node{
			core.Icon{Class: "size-5 shrink-0", SVGFunc: icon},
			core.Show{When: m.sidebarExpanded, Then: func(*core.Scope) core.Node {
				return core.Text{
					TestID:      labelTestID,
					Class:       "truncate text-sm",
					ContentFunc: label,
				}
			}},
		},
	}
}

func (m *appModel) sidebarItem(testID string, icon func() *core.SVG, label func() string, labelTestID string, active func() bool, press func()) core.Node {
	return base.Button{
		TestID: testID,
		Class:  "flex h-10 w-full items-center rounded px-1.5 text-[#5c6a76] dark:text-[#8f98a0] hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e] hover:text-[#1b2838] dark:hover:text-[#c6d4df]",
		StyleFunc: func() core.Style {
			if active() {
				return m.activeSurfaceStyle()
			}
			return core.Style{}
		},
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children:  []core.Node{m.sidebarTrigger(icon, label, labelTestID)},
	}
}

func (m *appModel) sidebarToggle() core.Node {
	icon := func() *core.SVG {
		if m.sidebarExpanded() {
			return lucide.PanelLeftClose()
		}
		return lucide.PanelLeftOpen()
	}
	label := func() string {
		if m.sidebarExpanded() {
			return locales.SidebarCollapse(m.cx)
		}
		return locales.SidebarExpand(m.cx)
	}
	return m.sidebarItem(
		"sidebar-toggle",
		icon,
		label,
		"sidebar-toggle-label",
		func() bool { return false },
		m.toggleSidebar,
	)
}

func (m *appModel) mainContent() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		switch m.screen.Get() {
		case screenGamepad:
			return m.gamepadScreen()
		case screenConnection:
			return m.connectionScreen()
		case screenSettings:
			return m.settingsScreen()
		case screenLanguage:
			return m.languageScreen()
		case screenTheme:
			return m.themeScreen()
		case screenConfigureJoysticks, screenConfigureTriggers, screenConfigureButtons,
			screenConfigureVibration, screenConfigureTurbo, screenConfigureLights, screenConfigureMacros:
			return m.controllerConfigurationScreen()
		default:
			return m.body()
		}
	})
}
