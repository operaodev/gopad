// Application entry for the UI package: Root, Shutdown, adaptive shell, sidebar,
// navigation stacks and shared empty states.
package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/operaodev/gopad/locales"
	"time"
)

type shellRoute string

const (
	routeGamepad              shellRoute = "gamepad"
	routeGamepadConfiguration shellRoute = "gamepad-configuration"
	routeConnection           shellRoute = "connection"
	routeSettings             shellRoute = "settings"
	routeLanguage             shellRoute = "language"
	routeTheme                shellRoute = "theme"
	routeGuide                shellRoute = "guide"
)

// mainTab identifies the top-level sections in the adaptive shell.
type mainTab uint8

const (
	tabGamepad mainTab = iota
	tabConnection
	tabSettings
)

// Root starts GoPad with the adaptive main shell and NSGo's BLE backend.
func Root(cx *core.Scope) core.Node {
	cx.SetTheme(Theme())
	return newAppModel(cx, nil).view()
}

// appShell renders the adaptive main navigation around the active section: a
// bottom bar on phones, a leading rail on tablets and a sidebar on desktop.
// The shell keeps each section's state and navigation stack as its form changes.
func (m *appModel) appShell() core.Node {
	tabs := []ui.ShellTab{
		{
			TextFunc:      func() string { return locales.GamepadSection(m.cx) },
			Icon:          m.gamepadIcon,
			IconColor:     func() core.Color { return m.cx.Palette().Accent },
			TestID:        "gamepad-trigger",
			SectionTestID: "tab-section-gamepad",
			Content:       func(cx *core.Scope) core.Node { return m.shellPage(cx, routeGamepad) },
		},
		{
			TextFunc:      func() string { return locales.ConnectionSection(m.cx) },
			Icon:          func() *core.SVG { return lucide.Bluetooth() },
			IconColor:     func() core.Color { return m.cx.Palette().Accent },
			TestID:        "devices-trigger",
			SectionTestID: "tab-section-connection",
			Content:       func(cx *core.Scope) core.Node { return m.shellPage(cx, routeConnection) },
		},
		{
			TextFunc:      func() string { return locales.NavSettings(m.cx) },
			Icon:          func() *core.SVG { return lucide.Settings() },
			TestID:        "settings-trigger",
			SectionTestID: "tab-section-settings",
			Content:       func(cx *core.Scope) core.Node { return m.shellPage(cx, routeSettings) },
		},
	}
	return core.View{
		TestID: "app",
		Class:  appShellClass,
		Children: []core.Node{
			ui.TabShell{
				TestID:   "main-tabs",
				Selected: func() int { return int(m.mainTab.Get()) },
				OnChange: func(i int) { m.setMainTab(mainTab(i)) },
				Widths: []ui.TabShellWidth{
					{MinWidth: 640, Form: ui.TabShellBar, Edge: mobile.TabBarLeading},
					{MinWidth: 900, Form: ui.TabShellSidebar, Edge: mobile.TabBarLeading},
				},
				Tabs: tabs,
			},
		},
	}
}

func (m *appModel) navFor(route shellRoute) *base.Nav[shellRoute] {
	switch route {
	case routeConnection:
		return m.connectionNav
	case routeSettings, routeLanguage, routeTheme:
		return m.settingsNav
	default:
		return m.gamepadNav
	}
}

func shellPageTestID(route shellRoute) string {
	switch route {
	case routeGamepad:
		return "gamepad-page"
	case routeGamepadConfiguration:
		return "configure-page"
	case routeConnection:
		return "connection-page"
	case routeSettings:
		return "settings-page"
	case routeLanguage:
		return "language-page"
	case routeTheme:
		return "theme-page"
	case routeGuide:
		return "gamepad-information-page"
	default:
		return "screen-" + string(route)
	}
}

func shellSubpage(route shellRoute) bool {
	switch route {
	case routeGamepadConfiguration, routeLanguage, routeTheme, routeGuide:
		return true
	default:
		return false
	}
}

func (m *appModel) shellTitle(route shellRoute) string {
	switch route {
	case routeGamepad:
		return locales.GamepadSection(m.cx)
	case routeGamepadConfiguration:
		return m.controllerConfigurationTitle()
	case routeConnection:
		return locales.ConnectionSection(m.cx)
	case routeGuide:
		return locales.GamepadInformationTitle(m.cx)
	case routeLanguage:
		return locales.LanguageTitle(m.cx)
	case routeTheme:
		return locales.ThemeTitle(m.cx)
	default:
		return locales.NavSettings(m.cx)
	}
}

func (m *appModel) shellPage(cx *core.Scope, route shellRoute) core.Node {
	nav := m.navFor(route)
	return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route shellRoute, _ func() int) base.NavPage {
		header := ui.NavHeader{BackLabel: locales.Back(cx)}
		animation := core.ScreenDefault
		if shellSubpage(route) {
			header.OnBack = func() { core.TriggerBack(cx) }
			animation = core.ScreenFade
		}
		page := base.NavPage{
			TestID:    shellPageTestID(route),
			TitleFunc: func() string { return m.shellTitle(route) },
			Animation: animation,
			HeaderTitleStyle: core.Style{
				FontSize: 20,
			},
			OnDismiss: func() {
				m.afterShellRouteDismissed(route)
			},
			Children: []core.Node{core.View{
				Class:    "flex min-h-0 flex-1 flex-col",
				Children: []core.Node{m.shellBody(cx, route)},
			}},
		}
		os := cx.Env().OS()
		if os == core.OSAndroid || os == core.OSIOS {
			return ui.NavPage(cx, page, header)
		}
		page.Header = m.shellDesktopHeader(cx, route, header)
		return ui.NavPage(cx, page, ui.NavHeader{})
	})
}

func (m *appModel) afterShellRouteDismissed(route shellRoute) {
	switch route {
	case routeGamepadConfiguration:
		m.leaveControllerConfiguration()
		if m.mainTab.Get() == tabGamepad {
			m.resumeGamepadRoot()
		}
	case routeGuide:
		if m.mainTab.Get() == tabGamepad {
			m.resumeGamepadRoot()
		}
	}
}

func (m *appModel) shellDesktopHeader(cx *core.Scope, route shellRoute, header ui.NavHeader) core.Node {
	children := make([]core.Node, 0, len(header.Leading)+2)
	if header.OnBack != nil {
		children = append(children, ui.IconButton{
			Icon:    lucide.ChevronLeft,
			Label:   header.BackLabel,
			Size:    32,
			OnPress: header.OnBack,
		})
	}
	children = append(children, header.Leading...)
	children = append(children, core.Text{
		ContentFunc: func() string { return m.shellTitle(route) },
		MaxLines:    1,
		Role:        core.RoleHeader,
		Style: ui.TypeTitle.Merge(core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			Color:      core.ColorText,
			FontSize:   20,
		}),
	})
	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          8,
			MinHeight:    core.Pt(56),
			Padding:      core.Symmetric(0, 16),
			PaddingEnv:   core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea},
			Borders:      core.Edges{Bottom: 1},
			Background:   core.ColorBackground,
			BorderColors: core.EdgeColors{Bottom: core.ColorBorder},
		},
		Children: children,
	}
}

func (m *appModel) shellBody(cx *core.Scope, route shellRoute) core.Node {
	switch route {
	case routeGamepad:
		return m.gamepadWindow(
			cx,
			m.openGamepadInformation,
			m.openControllerConfiguration,
		)
	case routeGamepadConfiguration:
		return m.controllerConfigurationScreen()
	case routeConnection:
		return m.connectionScreen()
	case routeSettings:
		return settingsWindow(cx, m,
			m.openLanguageSettings,
			m.openThemeSettings,
		)
	case routeLanguage:
		return languageWindow(cx, m)
	case routeTheme:
		return themeWindow(cx, m)
	case routeGuide:
		return m.gamepadInformationScreen()
	default:
		return core.Group(nil)
	}
}

// Shutdown closes the active BLE link before an interrupt exit, such as
// nsgo dev's hot-reload restart, which otherwise skips scope cleanup.
func Shutdown() {
	shutdownActiveModel()
}

// shutdownActiveModel closes the active BLE link before an interrupt exit,
// such as nsgo dev's hot-reload restart, which otherwise skips scope cleanup.
func shutdownActiveModel() {
	model := activeModel.Load()
	if model == nil {
		return
	}
	done := make(chan struct{})
	model.cx.Post(func() {
		model.closeBLEConnection(true)
		close(done)
	})
	select {
	case <-done:
	case <-time.After(1800 * time.Millisecond):
	}
}

func (m *appModel) homeEmptyState() core.Node {
	return core.Show{
		When: func() bool {
			return m.bluetooth.Get() == bluetoothOff && !hasDevice(m.connecting.Get())
		},
		Then: func(*core.Scope) core.Node { return m.bluetoothOffHero() },
		Else: func(*core.Scope) core.Node { return m.noControllerHero() },
	}
}

func (m *appModel) noControllerHero() core.Node {
	return core.View{
		TestID: "home-disconnected",
		Class:  "flex w-full max-w-md flex-col items-center gap-4 text-center",
		Children: []core.Node{
			core.View{
				Class: "flex size-20 items-center justify-center rounded-2xl border border-line bg-surface",
				Children: []core.Node{core.Icon{
					TestID: "home-gamepad-off",
					Class:  "size-10",
					StyleFunc: func() core.Style {
						pal := m.cx.Palette()
						if hasDevice(m.connecting.Get()) {
							return core.Style{Color: pal.Accent}
						}
						return core.Style{Color: pal.TextMuted}
					},
					SVGFunc: func() *core.SVG {
						return appGamepadIcon()
					},
				}},
			},
			core.View{Class: "flex flex-col items-center gap-1", Children: []core.Node{
				core.Text{
					TestID: "home-disconnected-title",
					Class:  pageTitleClass,
					ContentFunc: func() string {
						if hasDevice(m.connecting.Get()) {
							return locales.ConnectingTo(m.cx, deviceName(m.connecting.Get()))
						}
						return locales.NoControllerTitle(m.cx)
					},
				},
				core.Text{
					TestID: "home-disconnected-body",
					Class:  "max-w-md " + mutedTextClass,
					ContentFunc: func() string {
						if hasDevice(m.connecting.Get()) {
							return locales.ConnectingBody(m.cx)
						}
						return locales.NoControllerBody(m.cx)
					},
				},
			}},
			m.primaryButton("home-find", func() string {
				if hasDevice(m.connecting.Get()) {
					return locales.ManageController(m.cx)
				}
				return locales.FindController(m.cx)
			}, m.openConnection),
		},
	}
}

func (m *appModel) bluetoothOffHero() core.Node {
	return core.View{
		TestID: "home-bluetooth-off",
		Class:  "flex w-full max-w-md flex-col items-center gap-4 text-center",
		Children: []core.Node{
			core.View{
				Class: "flex size-20 items-center justify-center rounded-2xl border border-line bg-surface",
				Children: []core.Node{core.Icon{
					TestID: "home-bluetooth-off-icon",
					Class:  "size-10",
					StyleFunc: func() core.Style {
						pal := m.cx.Palette()
						color, ok := pal.Colors["danger-text"]
						if !ok {
							color = pal.Danger
						}
						return core.Style{Color: color}
					},
					SVG: lucide.BluetoothOff(),
				}},
			},
			core.View{Class: "flex flex-col items-center gap-1", Children: []core.Node{
				core.Text{
					TestID:      "home-bluetooth-off-title",
					Class:       pageTitleClass,
					ContentFunc: func() string { return locales.BluetoothOff(m.cx) },
				},
				core.Text{
					TestID:      "home-bluetooth-off-body",
					Class:       "max-w-md " + mutedTextClass,
					ContentFunc: func() string { return locales.BluetoothOffDetail(m.cx) },
				},
			}},
			m.primaryButton("home-find", func() string { return locales.ScanAgain(m.cx) }, m.openConnection),
		},
	}
}
