package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/ui/components"
	"github.com/operaodev/gopad/ui/screens"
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
	return screens.Settings(screens.SettingsProps{
		Title:        locales.SettingsScreenTitle(m.cx),
		Subtitle:     locales.SettingsScreenSubtitle(m.cx),
		SectionTitle: locales.AvailableSettings(m.cx),
		Items: []screens.SettingsItem{
			{
				TestID:  "settings-language",
				Icon:    lucide.Languages,
				Title:   locales.LanguageTitle(m.cx),
				Detail:  languageName(m.cx, m.language.Get()),
				OnPress: m.openLanguageSettings,
			},
			{
				TestID:  "settings-theme",
				Icon:    lucide.Palette,
				Title:   locales.ThemeTitle(m.cx),
				Detail:  themeName(m.cx, m.themeMode.Get()),
				OnPress: m.openThemeSettings,
			},
		},
	})
}

func (m *appModel) languageScreen() core.Node {
	codes := append([]string{""}, locales.Catalog.Languages()...)
	options := make([]screens.Choice, 0, len(codes))
	for _, code := range codes {
		code := code
		testID := "language-" + code
		if code == "" {
			testID = "language-system"
		}
		options = append(options, screens.Choice{
			TestID:   testID,
			Label:    func() string { return languageName(m.cx, code) },
			Selected: func() bool { return m.language.Get() == code },
			OnPress:  func() { m.setLanguage(code) },
		})
	}
	return screens.Choices(screens.ChoicesProps{
		ScreenTestID: "language-screen",
		TitleTestID:  "language-title",
		BackTestID:   "language-back",
		BackLabel:    locales.Back(m.cx),
		Title:        locales.LanguageTitle(m.cx),
		Subtitle:     locales.LanguageBody(m.cx),
		Options:      options,
		OnBack:       m.showSettings,
	})
}

func (m *appModel) themeScreen() core.Node {
	modes := []string{"dark", "light"}
	options := make([]screens.Choice, 0, len(modes))
	for _, mode := range modes {
		mode := mode
		options = append(options, screens.Choice{
			TestID:   "theme-" + mode,
			Label:    func() string { return themeName(m.cx, mode) },
			Selected: func() bool { return m.themeMode.Get() == mode },
			OnPress:  func() { m.setTheme(mode) },
		})
	}
	return screens.Choices(screens.ChoicesProps{
		ScreenTestID: "theme-screen",
		TitleTestID:  "theme-title",
		BackTestID:   "theme-back",
		BackLabel:    locales.Back(m.cx),
		Title:        locales.ThemeTitle(m.cx),
		Subtitle:     locales.ThemeBody(m.cx),
		Options:      options,
		OnBack:       m.showSettings,
	})
}

type pageHeader struct {
	backTestID  string
	back        func()
	titleTestID string
	title       func() string
	subtitle    func() string
}

func (m *appModel) pageHeader(h pageHeader) core.Node {
	return components.PageHeader(components.HeaderProps{
		BackTestID:  h.backTestID,
		BackLabel:   locales.Back(m.cx),
		OnBack:      h.back,
		TitleTestID: h.titleTestID,
		Title:       h.title,
		Subtitle:    h.subtitle,
	})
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
