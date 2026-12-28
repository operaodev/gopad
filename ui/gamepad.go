// Gamepad root screen: live preview, Configuration, Special functions and
// Device sections.
package ui

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

// gamepadWindow renders the live controller screen with both the OS gamepad
// preview and the controller configuration areas when connected.
func (m *appModel) gamepadWindow(cx *core.Scope, openInformation func(), openConfiguration func(Section)) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-6xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7 lg:flex-row lg:items-start lg:gap-6"
		pageSubtitle = "text-sm text-text-muted lg:col-span-2"
		emptyClass   = "flex min-h-0 flex-1 items-center justify-center overflow-auto px-6 py-10"
	)
	return core.Show{
		When: func() bool {
			return hasDevice(m.connected.Get()) || m.controllerInput.Get().Connected
		},
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-screen", Class: "min-h-0 flex-1", Children: []core.Node{
				core.View{Class: pageClass, Children: []core.Node{
					core.Text{
						Class:       pageSubtitle + " lg:basis-full",
						ContentFunc: func() string { return locales.GamepadSubtitle(cx) },
					},
					core.View{
						Class:    "min-w-0 flex-1",
						Children: []core.Node{m.controllerPreviewCard()},
					},
					core.Show{
						When: func() bool { return hasDevice(m.connected.Get()) },
						Then: func(*core.Scope) core.Node {
							return core.View{
								Class:    "flex w-full min-w-0 flex-col lg:w-[340px] lg:shrink-0",
								Children: []core.Node{m.gamepadOptions(openInformation, openConfiguration)},
							}
						},
					},
				}},
			}}
		},
		Else: func(*core.Scope) core.Node {
			return core.View{
				TestID:   "gamepad-screen",
				Class:    emptyClass,
				Children: []core.Node{m.homeEmptyState()},
			}
		},
	}
}

// gamepadOptions groups the connected controller actions into configuration,
// supported special functions and device management.
func (m *appModel) gamepadOptions(openInformation func(), openConfiguration func(Section)) core.Node {
	const (
		containerClass = "flex flex-col gap-5"
		groupClass     = "flex flex-col gap-2"
		rowClass       = Card
	)
	mapping, _ := featureForSection(SectionSticks)
	special := featureGroupList(configurationGroupSpecial)
	mappingTitle := func() string { return locales.GamepadButtonMapping(m.cx) }
	mappingDetail := func() string { return locales.GamepadButtonMappingDetail(m.cx) }
	return core.View{
		TestID: "gamepad-options",
		Class:  containerClass,
		Children: []core.Node{
			core.View{
				TestID: "gamepad-options-configuration",
				Class:  groupClass,
				Children: []core.Node{
					m.gamepadGroupLabel(locales.GamepadSectionConfiguration),
					FeatureCard(FeatureCardProps{
						TestID: optionTestID(mapping.Section),
						Icon:   lucide.GamepadDirectional,
						Title:  mappingTitle,
						Detail: mappingDetail,
						OnPress: func() {
							openConfiguration(mapping.Section)
						},
					}),
				},
			},
			core.Show{
				When: func() bool {
					for _, feature := range special {
						if m.featureSupported(feature) {
							return true
						}
					}
					return false
				},
				Then: func(*core.Scope) core.Node {
					rows := make([]core.Node, 0, len(special))
					for _, feature := range special {
						feature := feature
						rows = append(rows, core.Show{
							When: func() bool { return m.featureSupported(feature) },
							Then: func(*core.Scope) core.Node {
								index := 0
								for i, candidate := range special {
									if candidate.Section == feature.Section {
										index = i
										break
									}
								}
								last := true
								for i := index + 1; i < len(special); i++ {
									if m.featureSupported(special[i]) {
										last = false
										break
									}
								}
								return Row(RowProps{
									TestID:  optionTestID(feature.Section),
									Icon:    feature.Icon,
									Title:   func() string { return feature.Title(m.cx) },
									Detail:  func() string { return feature.Summary(m.cx) },
									Last:    last,
									OnPress: func() { openConfiguration(feature.Section) },
								})
							},
						})
					}
					return core.View{
						TestID: "gamepad-options-special",
						Class:  groupClass,
						Children: []core.Node{
							m.gamepadGroupLabel(locales.GamepadSectionSpecial),
							core.View{Class: rowClass, Children: rows},
						},
					}
				},
			},
			core.View{
				TestID: "gamepad-options-device",
				Class:  groupClass,
				Children: []core.Node{
					m.gamepadGroupLabel(locales.GamepadSectionDevice),
					core.View{
						Class: rowClass,
						Children: []core.Node{
							m.gamepadOptionRow(
								"gamepad-information",
								lucide.Info(),
								func() string { return locales.GamepadInformation(m.cx) },
								func() string { return locales.GamepadInformationDetail(m.cx) },
								false,
								false,
								openInformation,
							),
							m.gamepadOptionRow(
								"gamepad-disconnect",
								lucide.Power(),
								func() string { return locales.GamepadDisconnect(m.cx) },
								func() string { return locales.GamepadDisconnectDetail(m.cx) },
								true,
								true,
								m.disconnectDevice,
							),
						},
					},
				},
			},
		},
	}
}

func (m *appModel) gamepadGroupLabel(label func(*core.Scope) string) core.Node {
	return core.Text{
		Class:       "px-1 " + sectionLabelClass,
		ContentFunc: func() string { return label(m.cx) },
	}
}

func (m *appModel) gamepadOptionRow(testID string, icon *core.SVG, title, detail func() string, danger, last bool, press func()) core.Node {
	return Row(RowProps{
		TestID:      testID,
		Icon:        func() *core.SVG { return icon },
		Title:       title,
		Detail:      detail,
		OnPress:     press,
		Danger:      danger,
		Last:        last,
		HideChevron: danger,
	})
}

func (m *appModel) gamepadIcon() *core.SVG {
	return appGamepadIcon()
}
