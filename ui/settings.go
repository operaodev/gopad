// Settings, language and theme screens.
package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

// settingsWindow lists the app settings categories; each opens its own window.
func settingsWindow(cx *core.Scope, model *appModel, openLanguage, openTheme func()) core.Node {
	return core.Scroll{
		TestID: "settings-screen",
		Class:  "min-h-0 flex-1",
		Children: []core.Node{
			core.View{
				Class: pageContentClass,
				Children: []core.Node{
					core.Text{
						Class:       "text-sm text-text-muted",
						ContentFunc: func() string { return locales.SettingsScreenSubtitle(cx) },
					},
					core.View{
						TestID: "settings-options",
						Class:  "overflow-hidden rounded-xl border border-border bg-surface",
						Children: []core.Node{
							Row(RowProps{
								TestID:  "settings-language",
								Icon:    lucide.Languages,
								Title:   func() string { return locales.LanguageTitle(cx) },
								Detail:  func() string { return languageName(cx, model.language.Get()) },
								OnPress: openLanguage,
							}),
							Row(RowProps{
								TestID:  "settings-theme",
								Icon:    lucide.Palette,
								Title:   func() string { return locales.ThemeTitle(cx) },
								Detail:  func() string { return themeName(cx, model.themeMode.Get()) },
								OnPress: openTheme,
								Last:    true,
							}),
						},
					},
				},
			},
		},
	}
}

// languageWindow lists the app language options.
func languageWindow(cx *core.Scope, model *appModel) core.Node {
	codes := append([]string{""}, locales.Catalog.Languages()...)
	options := make([]ChoiceProps, 0, len(codes))
	for _, code := range codes {
		code := code
		testID := "language-" + code
		if code == "" {
			testID = "language-system"
		}
		options = append(options, ChoiceProps{
			TestID:   testID,
			Label:    func() string { return languageName(cx, code) },
			Selected: func() bool { return model.language.Get() == code },
			OnPress:  func() { model.setLanguage(code) },
		})
	}
	return settingsChoices("language-screen", func() string { return locales.LanguageBody(cx) }, options)
}

// themeWindow shows the light and dark appearance previews.
func themeWindow(cx *core.Scope, model *appModel) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7"
		pageSubtitle = "text-sm text-text-muted"
		gridClass    = "grid grid-cols-1 gap-3 sm:grid-cols-2"
	)
	modes := []string{"dark", "light"}
	children := make([]core.Node, 0, len(modes))
	for _, mode := range modes {
		mode := mode
		children = append(children, core.Dynamic(func(*core.Scope) core.Node {
			return themeOption(mode, themeName(cx, mode), func() bool {
				return model.themeMode.Get() == mode
			}, func() { model.setTheme(mode) })
		}))
	}
	return core.Scroll{
		TestID: "theme-screen",
		Class:  "min-h-0 flex-1",
		Children: []core.Node{
			core.View{
				Class: pageClass,
				Children: []core.Node{
					core.Text{Class: pageSubtitle, ContentFunc: func() string { return locales.ThemeBody(cx) }},
					core.View{Class: gridClass, Children: children},
				},
			},
		},
	}
}

// themeOption is a selectable appearance tile with a miniature preview.
func themeOption(mode, label string, selected func() bool, press func()) core.Node {
	const (
		cardBase = "flex flex-col gap-3 rounded-xl border p-3 text-left transition-colors "
		cardIdle = "border-border bg-surface hover:border-selection-border"
		cardOn   = "border-selection-border bg-selected-fill"
		preview  = "relative h-28 overflow-hidden rounded-lg border border-line p-2"
		rowLine  = "h-1.5 rounded-full"
	)
	dark := mode == "dark"
	canvas := "bg-[#0f1416]"
	panel := "bg-[#161d20]"
	line := "bg-[#283338]"
	bar := "bg-[#2be4de]"
	text := "bg-[#8fa1a5]"
	if !dark {
		canvas = "bg-[#f2f5f5]"
		panel = "bg-[#ffffff]"
		line = "bg-[#d5dedf]"
		bar = "bg-[#067c79]"
		text = "bg-[#56696d]"
	}
	previewChildren := []core.Node{
		core.View{Class: "flex h-full gap-2 rounded-md " + canvas + " p-1.5", Children: []core.Node{
			core.View{Class: "flex w-8 flex-col gap-1 rounded-md p-1 " + panel, Children: []core.Node{
				core.View{Class: "h-1.5 w-4 rounded-full " + bar},
				core.View{Class: "h-1.5 w-5 rounded-full " + line},
				core.View{Class: "h-1.5 w-4 rounded-full " + line},
			}},
			core.View{Class: "flex flex-1 flex-col gap-1.5", Children: []core.Node{
				core.View{Class: "h-2 w-12 rounded-full " + text},
				core.View{Class: "flex flex-1 flex-col justify-center gap-1.5 rounded-md p-1.5 " + panel, Children: []core.Node{
					core.View{Class: "h-1.5 w-3/4 rounded-full " + line},
					core.View{Class: "h-1.5 w-1/2 rounded-full " + line},
					core.View{Class: "h-1.5 w-2/3 rounded-full " + bar},
				}},
			}},
		}},
	}
	class := cardBase + cardIdle
	if selected() {
		class = cardBase + cardOn
	}
	return base.Button{
		TestID:   "theme-" + mode,
		Role:     core.RoleRadio,
		Selected: selected,
		Class:    class,
		Label:    label,
		OnPress:  func(core.PressEvent) { press() },
		Children: []core.Node{
			core.View{Class: preview, Children: previewChildren},
			core.View{Class: "flex items-center justify-between gap-2 px-0.5", Children: []core.Node{
				core.Text{Class: "text-sm font-medium text-text", ContentFunc: func() string { return label }},
				core.View{
					Class: "flex size-5 items-center justify-center rounded-full border " + func() string {
						if selected() {
							return "border-selection-border bg-accent-fill"
						}
						return "border-text-muted/50"
					}(),
					Children: []core.Node{
						core.Show{
							When: selected,
							Then: func(*core.Scope) core.Node {
								return core.Icon{Class: "size-3 text-accent-ink", SVG: lucide.Check()}
							},
						},
					},
				},
			}},
		},
	}
}

func settingsChoices(screenTestID string, subtitle func() string, options []ChoiceProps) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7"
		pageSubtitle = "text-sm text-text-muted"
		cardClass    = "overflow-hidden rounded-xl border border-border bg-surface"
	)
	rows := make([]core.Node, 0, len(options))
	for _, option := range options {
		rows = append(rows, Choice(option))
	}
	return core.Scroll{
		TestID: screenTestID,
		Class:  "min-h-0 flex-1",
		Children: []core.Node{
			core.View{
				Class: pageClass,
				Children: []core.Node{
					core.Text{Class: pageSubtitle, ContentFunc: subtitle},
					core.View{Class: cardClass, Children: rows},
				},
			},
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
