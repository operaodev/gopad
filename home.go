package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

// home is the app's shell: the navigation rail and the current screen.
func (m *appModel) home() core.Node {
	return core.View{
		TestID: "app",
		Class:  appShellClass,
		Style:  core.Style{PaddingEnv: core.EnvAll(core.EnvSafeArea)},
		Children: []core.Node{
			m.sidebar(),
			core.Show{
				When: m.configuringController,
				Then: func(*core.Scope) core.Node {
					return m.controllerConfigurationSidebar()
				},
			},
			core.View{Class: "flex min-h-0 min-w-0 flex-1 flex-col", Children: []core.Node{
				m.mainContent(),
			}},
		},
	}
}

func (m *appModel) sidebar() core.Node {
	return core.View{
		TestID: "sidebar",
		Class:  sidebarBaseClass,
		StyleFunc: func() core.Style {
			width := core.Pt(224)
			if !m.sidebarExpanded() {
				width = core.Pt(56)
			}
			return core.Style{
				Width: width,
				Transition: core.Transition{
					Duration:   180 * time.Millisecond,
					Easing:     core.EaseOut,
					Properties: core.TransitionLayout,
				},
			}
		},
		Children: []core.Node{
			m.mainSidebar(),
			core.View{Class: "mt-auto flex flex-col gap-1 px-2 pb-3", Children: []core.Node{
				core.Show{
					When: func() bool { return !m.sidebarNarrow() && !m.configuringController() },
					Then: func(*core.Scope) core.Node {
						return core.View{Class: "flex flex-col gap-1", Children: []core.Node{
							core.View{Class: "mb-1 " + fullDividerClass},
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
		m.gamepadButton(),
		m.connectionButton(),
		m.settingsButton(),
		// Account is disabled for the first release.
		// m.accountButton(),
	}}
}

func (m *appModel) sidebarTrigger(icon core.Node, label func() string, labelTestID string, expanded func() bool) core.Node {
	return core.View{
		ClassFunc: func() string {
			if expanded() {
				return "flex w-full items-center gap-3"
			}
			return "flex w-full items-center justify-center"
		},
		Children: []core.Node{
			icon,
			core.Show{When: expanded, Then: func(*core.Scope) core.Node {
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
	return m.sidebarItemHighlight(testID, icon, label, labelTestID, active, active, press)
}

func (m *appModel) sidebarItemExpanded(testID string, icon func() *core.SVG, label func() string, labelTestID string, active func() bool, press func()) core.Node {
	return m.sidebarItemHighlightExpanded(testID, icon, label, labelTestID, active, active, func() bool { return true }, press)
}

func (m *appModel) sidebarItemHighlight(testID string, icon func() *core.SVG, label func() string, labelTestID string, active, highlight func() bool, press func()) core.Node {
	return m.sidebarItemHighlightExpanded(testID, icon, label, labelTestID, active, highlight, m.sidebarExpanded, press)
}

func (m *appModel) sidebarItemHighlightExpanded(testID string, icon func() *core.SVG, label func() string, labelTestID string, active, highlight, expanded func() bool, press func()) core.Node {
	return m.sidebarButton(testID, core.Icon{
		Class:   "size-5 shrink-0",
		SVGFunc: icon,
		StyleFunc: func() core.Style {
			if active() || highlight() {
				return core.Style{Color: m.cx.Palette().Accent}
			}
			return core.Style{}
		},
	}, label, labelTestID, active, expanded, press)
}

func (m *appModel) sidebarButton(testID string, icon core.Node, label func() string, labelTestID string, active func() bool, expanded func() bool, press func()) core.Node {
	return base.Button{
		TestID: testID,
		Class:  sidebarItemClass,
		StyleFunc: func() core.Style {
			if active() {
				return m.activeSurfaceStyle()
			}
			return core.Style{}
		},
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children:  []core.Node{m.sidebarTrigger(icon, label, labelTestID, expanded)},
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
		case screenGamepadInformation:
			return m.gamepadInformationScreen()
		case screenGamepadInfo:
			return m.gamepadInfoScreen()
		case screenConnection:
			return m.connectionScreen()
		case screenSettings:
			return m.settingsScreen()
		case screenAccount:
			return m.accountScreen()
		case screenLanguage:
			return m.languageScreen()
		case screenTheme:
			return m.themeScreen()
		case screenConfigureJoysticks, screenConfigureTriggers, screenConfigureButtons,
			screenConfigureVibration, screenConfigureTurbo, screenConfigureLights, screenConfigureMacros:
			return m.controllerConfigurationScreen()
		default:
			return m.connectionScreen()
		}
	})
}
