package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

// gamepadButton is the sidebar entry for the gamepad section. Its icon is a
// connected gamepad while a controller is active and the crossed-out one
// otherwise.
func (m *appModel) gamepadButton() core.Node {
	return m.sidebarItemHighlight(
		"gamepad-trigger",
		m.gamepadIcon,
		func() string { return locales.GamepadSection(m.cx) },
		"sidebar-gamepad-label",
		func() bool {
			return m.configuringController() ||
				m.screen.Get() == screenGamepad ||
				m.screen.Get() == screenGamepadInformation ||
				m.screen.Get() == screenGamepadInfo
		},
		func() bool { return hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) },
		m.openGamepad,
	)
}

func (m *appModel) gamepadIcon() *core.SVG {
	return appGamepadIcon()
}

// gamepadScreen shows the controller's state. With no controller it fills the
// whole content area with the shared empty state; with one it shows the
// connected card and the controller's features.
func (m *appModel) gamepadScreen() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-screen", Class: scrollFillClass, Children: []core.Node{
				core.View{Class: pageContentWideClass, Children: []core.Node{
					m.pageHeader(pageHeader{
						titleTestID: "gamepad-title",
						title:       func() string { return locales.GamepadSection(m.cx) },
						subtitle:    func() string { return locales.GamepadSubtitle(m.cx) },
					}),
					m.controllerPreviewCard(),
					m.gamepadOptionsCard(),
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

func (m *appModel) gamepadOptionsCard() core.Node {
	return core.View{TestID: "gamepad-options", Class: cardClass, Children: []core.Node{
		core.View{Class: cardHeaderClass, Children: []core.Node{
			core.Text{Class: cardTitleClass, ContentFunc: func() string { return locales.GamepadOptionsTitle(m.cx) }},
		}},
		m.gamepadOptionRow("gamepad-configure", lucide.SlidersHorizontal(), locales.GamepadConfigure(m.cx), locales.GamepadConfigureDetail(m.cx), false, false, m.openControllerConfiguration),
		m.gamepadOptionRow("gamepad-information", lucide.Info(), locales.GamepadInformation(m.cx), locales.GamepadInformationDetail(m.cx), false, false, m.openGamepadInformation),
		m.gamepadOptionRow("gamepad-disconnect", lucide.Power(), locales.GamepadDisconnect(m.cx), locales.GamepadDisconnectDetail(m.cx), true, true, m.disconnectDevice),
	}}
}

func (m *appModel) gamepadOptionRow(testID string, icon *core.SVG, title, detail string, danger, last bool, press func()) core.Node {
	class := listRowClass
	titleClass := bodyTextClass
	detailClass := smallMutedClass
	iconClass := "size-5 shrink-0 " + textMutedClass
	var trailing core.Node = core.Icon{Class: "size-4 shrink-0 " + textMutedClass, SVG: lucide.ChevronRight()}
	if danger {
		titleClass = "text-sm font-medium " + textDangerClass
		detailClass = "text-xs " + textDangerClass
		iconClass = "size-5 shrink-0 " + textDangerClass
		trailing = core.View{Class: "size-4 shrink-0"}
	}
	if last {
		class += " border-b-0"
	}
	return base.Button{
		TestID: testID,
		Class:  class,
		Label:  title,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Icon{Class: iconClass, SVG: icon},
			core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
				core.Text{Class: titleClass, ContentFunc: func() string { return title }},
				core.Text{Class: detailClass, ContentFunc: func() string { return detail }},
			}},
			trailing,
		},
	}
}

// gamepadInformationScreen edits the brand and model remembered for the
// controller and opens its manual. With no controller it shows the shared
// empty state.
func (m *appModel) gamepadInformationScreen() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-information-screen", Class: scrollFillClass, Children: []core.Node{
				core.View{Class: pageContentWideClass, Children: []core.Node{
					m.pageHeader(pageHeader{
						backTestID:  "gamepad-information-back",
						back:        m.openGamepad,
						titleTestID: "gamepad-information-title",
						title:       func() string { return locales.GamepadInformationTitle(m.cx) },
						subtitle:    func() string { return locales.GamepadInformationSubtitle(m.cx) },
					}),
					core.View{TestID: "gamepad-information-card", Class: cardClass, Children: []core.Node{
						core.View{Class: cardHeaderClass, Children: []core.Node{
							core.Text{Class: cardTitleClass, ContentFunc: func() string { return locales.GamepadInformationHeader(m.cx) }},
						}},
						core.View{Class: "flex flex-col gap-4 p-4", Children: []core.Node{
							core.View{Class: "flex flex-col gap-1", Children: []core.Node{
								core.Text{Class: inputLabelClass, ContentFunc: func() string { return locales.GamepadBluetoothAddress(m.cx) }},
								base.Input{
									TestID:   "gamepad-info-address",
									Class:    readonlyInputClass,
									Value:    func() string { return m.connected.Get().Address },
									Readonly: true,
								},
							}},
							core.Dynamic(func(*core.Scope) core.Node {
								editing := m.gamepadEditing.Get()
								return core.View{Class: "flex flex-col gap-4", Children: []core.Node{
									m.gamepadInformationField(
										"gamepad-info-brand",
										locales.GamepadBrand(m.cx),
										locales.GamepadBrandPlaceholder(m.cx),
										m.gamepadBrand,
										!editing,
									),
									m.gamepadInformationField(
										"gamepad-info-model",
										locales.GamepadModel(m.cx),
										locales.GamepadModelPlaceholder(m.cx),
										m.gamepadModel,
										!editing,
									),
									core.View{Class: "flex justify-end", Children: []core.Node{
										core.Show{
											When: func() bool { return !m.gamepadEditing.Get() },
											Then: func(*core.Scope) core.Node {
												return m.secondaryButton("gamepad-info-edit", func() string { return locales.GamepadEdit(m.cx) }, m.editGamepadInformation, false)
											},
											Else: func(*core.Scope) core.Node {
												return m.primaryButton("gamepad-info-save", func() string { return locales.GamepadSave(m.cx) }, m.saveGamepadInformation)
											},
										},
									}},
									core.Show{
										When: func() bool { return m.gamepadInfoStatusText() != "" },
										Then: func(*core.Scope) core.Node {
											return core.Text{
												TestID: "gamepad-info-status",
												ClassFunc: func() string {
													switch m.gamepadInfoStatus.Get() {
													case gamepadInfoMissingFields, gamepadInfoSaveFailed, gamepadInfoLoadFailed:
														return "text-sm " + textDangerClass
													default:
														return "text-sm " + textMutedClass
													}
												},
												ContentFunc: m.gamepadInfoStatusText,
											}
										},
									},
								}}
							}),
						}},
					}},
					core.View{TestID: "gamepad-information-options", Class: cardClass, Children: []core.Node{
						m.gamepadOptionRow("gamepad-info-characteristics", lucide.ListChecks(), locales.GamepadViewInfo(m.cx), locales.GamepadViewInfoDetail(m.cx), false, false, m.openGamepadInfo),
						m.gamepadOptionRow("gamepad-info-manual", lucide.BookOpen(), locales.GamepadViewManual(m.cx), locales.GamepadViewManualDetail(m.cx), false, true, m.openGamepadManual),
					}},
				}},
			}}
		},
		Else: func(*core.Scope) core.Node {
			return core.View{
				TestID:   "gamepad-information-screen",
				Class:    "flex min-h-0 flex-1 items-center justify-center px-4 py-8",
				Children: []core.Node{m.homeEmptyState()},
			}
		},
	}
}

func (m *appModel) gamepadInformationField(testID, label, placeholder string, value *core.Signal[string], readonly bool) core.Node {
	class := textInputClass
	if readonly {
		class = readonlyInputClass
	}
	return core.View{Class: "flex flex-col gap-1", Children: []core.Node{
		core.Text{Class: inputLabelClass, ContentFunc: func() string { return label }},
		base.Input{
			TestID:      testID,
			Class:       class,
			Value:       value.Get,
			Placeholder: placeholder,
			MaxLength:   80,
			Readonly:    readonly,
			OnChange: func(text string) {
				value.Set(text)
				m.gamepadInfoStatus.Set(gamepadInfoNone)
			},
		},
	}}
}

func (m *appModel) gamepadInfoStatusText() string {
	switch m.gamepadInfoStatus.Get() {
	case gamepadInfoMissingFields:
		return locales.GamepadInformationMissingFields(m.cx)
	case gamepadInfoSaveFailed:
		return locales.GamepadInformationSaveFailed(m.cx)
	case gamepadInfoLoadFailed:
		return locales.GamepadInformationLoadFailed(m.cx)
	default:
		return ""
	}
}

func (m *appModel) gamepadInfoScreen() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-info-screen", Class: scrollFillClass, Children: []core.Node{
				core.View{Class: pageContentWideClass, Children: []core.Node{
					m.pageHeader(pageHeader{
						backTestID:  "gamepad-info-back",
						back:        m.backFromGamepadInfo,
						titleTestID: "gamepad-info-title",
						title:       func() string { return locales.GamepadInfoTitle(m.cx) },
						subtitle:    func() string { return locales.GamepadInfoSubtitle(m.cx) },
					}),
					m.capabilitiesList(),
				}},
			}}
		},
		Else: func(*core.Scope) core.Node {
			return core.View{
				TestID:   "gamepad-info-screen",
				Class:    "flex min-h-0 flex-1 items-center justify-center px-4 py-8",
				Children: []core.Node{m.homeEmptyState()},
			}
		},
	}
}

func (m *appModel) capabilitiesList() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		if m.capabilitiesLoading.Get() {
			return m.capabilitiesStatus(locales.CapabilitiesLoading(m.cx))
		}
		if m.capabilitiesError.Get() != "" {
			return m.capabilitiesStatus(locales.CapabilitiesUnavailable(m.cx))
		}

		caps := m.capabilities.Get()
		if caps == nil {
			caps = &services.ControllerCapabilities{}
		}
		rows := []core.Node{
			m.capabilityRow("protocol", locales.ProtocolLabel(m.cx), protocolName(m.connected.Get().Protocol)),
			m.capabilityRow("vid", locales.CapabilitiesVid(m.cx), textValue(caps.VID)),
			m.capabilityRow("pid", locales.CapabilitiesPid(m.cx), textValue(caps.PID)),
			m.capabilityRow("model", locales.CapabilitiesModel(m.cx), intValue(caps.Model)),
			m.capabilityRow("version", locales.CapabilitiesVersion(m.cx), textValue(caps.Version)),
			m.capabilityRow("firmware-status", locales.CapabilitiesFirmwareStatus(m.cx), m.firmwareStatusValue()),
			m.capabilityRow("firmware-latest", locales.CapabilitiesFirmwareLatest(m.cx), m.firmwareLatestValue()),
			m.capabilityRow("joysticks", locales.CapabilitiesJoysticks(m.cx), axesValue(caps.JoystickLeft, caps.JoystickRight, caps.Joystick3D)),
			m.capabilityRow("triggers", locales.CapabilitiesTriggers(m.cx), axesValue(caps.TriggerLeft, caps.TriggerRight, false)),
			m.capabilityRow("buttons", locales.CapabilitiesButtons(m.cx), buttonsValue(m.cx, *caps)),
			m.capabilityRow("motors", locales.CapabilitiesMotors(m.cx), intValue(caps.MotorCount)),
			m.capabilityRow("macros", locales.CapabilitiesMacros(m.cx), macrosValue(*caps)),
			m.capabilityRow("lights", locales.CapabilitiesLights(m.cx), intValue(caps.LightZones)),
			m.capabilityRow("turbo", locales.CapabilitiesTurbo(m.cx), boolValue(m.cx, caps.Turbo)),
			m.capabilityRow("gyroscope", locales.CapabilitiesGyroscope(m.cx), boolValue(m.cx, caps.Gyroscope)),
			m.capabilityRow("eq", locales.CapabilitiesEQ(m.cx), boolValue(m.cx, caps.EQ)),
			m.capabilityRow("nfc", locales.CapabilitiesNFC(m.cx), boolValue(m.cx, caps.NFC)),
		}
		return core.View{TestID: "gamepad-capabilities", Class: cardClass, Children: append([]core.Node{
			core.View{Class: cardHeaderClass, Children: []core.Node{
				core.Text{Class: cardTitleClass, ContentFunc: func() string { return locales.GamepadInfoHeader(m.cx) }},
			}},
		}, rows...)}
	})
}

func (m *appModel) capabilitiesStatus(text string) core.Node {
	return core.View{TestID: "gamepad-capabilities-status", Class: cardClass + " p-3", Children: []core.Node{
		core.Text{
			Class:       mutedTextClass,
			ContentFunc: func() string { return text },
		},
	}}
}

func (m *appModel) capabilityRow(testID, title, value string) core.Node {
	return core.View{
		TestID: "gamepad-capability-" + testID,
		Class:  "flex items-center justify-between gap-4 border-b border-border px-4 py-3",
		Children: []core.Node{
			core.Text{
				Class:       "text-xs font-medium uppercase tracking-wider " + textMutedClass,
				ContentFunc: func() string { return title },
			},
			core.Text{
				TestID:      "gamepad-capability-" + testID + "-value",
				Class:       "text-right " + cardTitleClass,
				ContentFunc: func() string { return value },
			},
		},
	}
}

func protocolName(protocol services.Protocol) string {
	switch protocol {
	case services.ProtocolKeyLinker:
		return "KeyLinker"
	case "":
		return "—"
	default:
		return string(protocol)
	}
}

func intValue(value int) string {
	if value <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d", value)
}

func textValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	return value
}

func boolValue(cx *core.Scope, value bool) string {
	if value {
		return locales.CommonYes(cx)
	}
	return locales.CommonNo(cx)
}

func (m *appModel) firmwareStatusValue() string {
	if m.firmwareLoading.Get() {
		return locales.CapabilitiesFirmwareChecking(m.cx)
	}
	status := m.firmware.Get()
	if status == nil {
		return "—"
	}
	return boolValue(m.cx, status.Updated)
}

func (m *appModel) firmwareLatestValue() string {
	if m.firmwareLoading.Get() {
		return "…"
	}
	status := m.firmware.Get()
	if status == nil {
		return "—"
	}
	return textValue(status.Latest)
}

func axesValue(left, right, threeD bool) string {
	var parts []string
	if left {
		parts = append(parts, "L")
	}
	if right {
		parts = append(parts, "R")
	}
	if threeD {
		parts = append(parts, "3D")
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " + ")
}

func buttonsValue(cx *core.Scope, caps services.ControllerCapabilities) string {
	if len(caps.Buttons) == 0 {
		return "—"
	}
	value := fmt.Sprintf("%d", len(caps.Buttons))
	if caps.ChangeKey {
		value += " · " + locales.CapabilitiesRemap(cx)
	}
	return value
}

func macrosValue(caps services.ControllerCapabilities) string {
	if caps.MacroSlots == 0 {
		return "—"
	}
	if len(caps.MacroNames) == 0 {
		return fmt.Sprintf("%d", caps.MacroSlots)
	}
	return fmt.Sprintf("%d · %s", caps.MacroSlots, strings.Join(caps.MacroNames, ", "))
}
