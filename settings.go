package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

func (m *appModel) settingsButton() core.Node {
	return m.sidebarItem(
		"settings-trigger",
		func() *core.SVG { return lucide.Settings() },
		func() string { return locales.SettingsButton(m.cx) },
		"sidebar-settings-label",
		func() bool {
			switch m.screen.Get() {
			case screenSettings, screenLanguage, screenTheme:
				return true
			default:
				return false
			}
		},
		m.openSettings,
	)
}

func (m *appModel) settingsScreen() core.Node {
	return core.Scroll{TestID: "settings-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
			m.pageHeader(pageHeader{
				backTestID:  "settings-back",
				back:        m.showDashboard,
				titleTestID: "settings-title",
				title:       func() string { return locales.SettingsScreenTitle(m.cx) },
				subtitle:    func() string { return locales.SettingsScreenSubtitle(m.cx) },
			}),
			core.View{Class: cardClass, Children: []core.Node{
				core.View{Class: cardHeaderClass, Children: []core.Node{
					core.Text{
						Class:       "text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
						ContentFunc: func() string { return locales.AvailableSettings(m.cx) },
					},
				}},
				m.settingsRow(settingsItem{
					testID: "settings-language",
					icon:   func() *core.SVG { return lucide.Languages() },
					title:  func() string { return locales.LanguageTitle(m.cx) },
					detail: func() string { return languageName(m.cx, m.language.Get()) },
					press:  m.openLanguageSettings,
				}),
				m.settingsRow(settingsItem{
					testID: "settings-theme",
					icon:   func() *core.SVG { return lucide.Palette() },
					title:  func() string { return locales.ThemeTitle(m.cx) },
					detail: func() string { return themeName(m.cx, m.themeMode.Get()) },
					press:  m.openThemeSettings,
				}),
			}},
		}},
	}}
}

func (m *appModel) languageScreen() core.Node {
	return core.Scroll{TestID: "language-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
			m.pageHeader(pageHeader{
				backTestID:  "language-back",
				back:        m.showSettings,
				titleTestID: "language-title",
				title:       func() string { return locales.LanguageTitle(m.cx) },
				subtitle:    func() string { return locales.LanguageBody(m.cx) },
			}),
			core.View{Class: cardClass, Children: []core.Node{
				m.languageOptions(),
			}},
		}},
	}}
}

func (m *appModel) themeScreen() core.Node {
	return core.Scroll{TestID: "theme-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
			m.pageHeader(pageHeader{
				backTestID:  "theme-back",
				back:        m.showSettings,
				titleTestID: "theme-title",
				title:       func() string { return locales.ThemeTitle(m.cx) },
				subtitle:    func() string { return locales.ThemeBody(m.cx) },
			}),
			core.View{Class: cardClass, Children: []core.Node{
				m.themeOptions(),
			}},
		}},
	}}
}

type pageHeader struct {
	backTestID  string
	back        func()
	titleTestID string
	title       func() string
	subtitle    func() string
}

func (m *appModel) pageHeader(h pageHeader) core.Node {
	return core.View{Class: "flex items-center gap-3", Children: []core.Node{
		base.Button{
			TestID:    h.backTestID,
			Class:     "flex size-9 shrink-0 items-center justify-center rounded border border-[#cfd8e3] dark:border-[#2a475e] text-[#5c6a76] dark:text-[#8f98a0] hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e] hover:text-[#1b2838] dark:hover:text-[#c6d4df]",
			LabelFunc: func() string { return locales.Back(m.cx) },
			OnPress:   func(core.PressEvent) { h.back() },
			Children:  []core.Node{core.Icon{Class: "size-4", SVG: lucide.ArrowLeft()}},
		},
		core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
			core.Text{
				TestID:      h.titleTestID,
				Class:       "text-xl font-semibold tracking-tight text-[#1b2838] dark:text-[#c6d4df]",
				ContentFunc: h.title,
			},
			core.Text{
				Class:       "text-sm text-[#5c6a76] dark:text-[#8f98a0]",
				ContentFunc: h.subtitle,
			},
		}},
	}}
}

type settingsItem struct {
	testID string
	icon   func() *core.SVG
	title  func() string
	detail func() string
	press  func()
}

func (m *appModel) settingsRow(item settingsItem) core.Node {
	return base.Button{
		TestID:    item.testID,
		Class:     "flex w-full items-center gap-3 border-b border-[#cfd8e3] dark:border-[#2a475e] px-4 py-3 text-left hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e]",
		LabelFunc: item.title,
		OnPress:   func(core.PressEvent) { item.press() },
		Children: []core.Node{
			core.Icon{Class: "size-5 shrink-0 text-[#5c6a76] dark:text-[#8f98a0]", SVG: item.icon()},
			core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
				core.Text{Class: "text-sm text-[#1b2838] dark:text-[#c6d4df]", ContentFunc: item.title},
				core.Text{Class: "text-xs text-[#5c6a76] dark:text-[#8f98a0]", ContentFunc: item.detail},
			}},
			core.Icon{Class: "size-4 shrink-0 text-[#5c6a76] dark:text-[#8f98a0]", SVG: lucide.ChevronRight()},
		},
	}
}

func (m *appModel) languageOptions() core.Node {
	codes := append([]string{""}, locales.Catalog.Languages()...)
	rows := make([]core.Node, 0, len(codes))
	for _, code := range codes {
		rows = append(rows, m.languageRow(code))
	}
	return core.View{Children: rows}
}

func (m *appModel) languageRow(code string) core.Node {
	testID := "language-" + code
	if code == "" {
		testID = "language-system"
	}
	return m.optionRow(
		testID,
		func() string { return languageName(m.cx, code) },
		func() bool { return m.language.Get() == code },
		func() { m.setLanguage(code) },
	)
}

func (m *appModel) themeOptions() core.Node {
	return core.View{Children: []core.Node{
		m.themeRow("dark"),
		m.themeRow("light"),
	}}
}

func (m *appModel) themeRow(mode string) core.Node {
	return m.optionRow(
		"theme-"+mode,
		func() string { return themeName(m.cx, mode) },
		func() bool { return m.themeMode.Get() == mode },
		func() { m.setTheme(mode) },
	)
}

func (m *appModel) optionRow(testID string, label func() string, selected func() bool, press func()) core.Node {
	return base.Button{
		TestID:   testID,
		Role:     core.RoleRadio,
		Selected: selected,
		Class:    "flex w-full items-center justify-between border-b border-[#cfd8e3] dark:border-[#2a475e] px-4 py-3 text-left hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e]",
		StyleFunc: func() core.Style {
			if selected() {
				return m.activeSurfaceStyle()
			}
			return core.Style{}
		},
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children: []core.Node{
			core.Text{Class: "text-sm text-[#1b2838] dark:text-[#c6d4df]", ContentFunc: label},
			core.View{ClassFunc: func() string {
				if selected() {
					return "size-3.5 rounded-sm border-2 border-[#1a9fff] dark:border-[#66c0f4] bg-[#1a9fff] dark:bg-[#66c0f4]"
				}
				return "size-3.5 rounded-sm border border-[#8f98a0]"
			}},
		},
	}
}

func languageName(cx *core.Scope, code string) string {
	switch code {
	case "":
		return locales.SystemLanguage(cx)
	case "en":
		return "English"
	case "es":
		return "Español"
	default:
		return code
	}
}

func themeName(cx *core.Scope, mode string) string {
	if mode == "light" {
		return locales.ThemeLight(cx)
	}
	return locales.ThemeDark(cx)
}
