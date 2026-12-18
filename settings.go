package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/ui/screens"
)

func (m *appModel) settingsButton() core.Node {
	return m.sidebarItem(
		"settings-trigger",
		func() *core.SVG { return lucide.Settings() },
		func() string { return locales.SettingsButton(m.cx) },
		"sidebar-settings-label",
		func() bool {
			switch m.currentScreen() {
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
		Subtitle:     locales.LanguageBody(m.cx),
		Options:      options,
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
		Subtitle:     locales.ThemeBody(m.cx),
		Options:      options,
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
