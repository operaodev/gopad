// Controller Information and Characteristics screens: manual identity and
// supported feature list.
package ui

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"net/url"
	"strings"
)

const (
	gamepadManualURL        = "https://manuals.plus/deep-search"
	gamepadManualStorageKey = "gamepadManual"
)

// Guide is the persisted controller manual identity: brand and model.
type Guide struct {
	Brand string `json:"brand"`
	Model string `json:"model"`
}

// ManualURL is the manuals.plus search for the controller's brand and model.
func (g Guide) ManualURL() string {
	query := strings.TrimSpace(g.Brand + " " + g.Model)
	return gamepadManualURL + "?query=" + url.QueryEscape(query) + "&manuals_search_submitted=1"
}

func newGamepadManual(cx *core.Scope) *core.Persisted[Guide] {
	return core.NewPersisted(cx, gamepadManualStorageKey, Guide{}, core.PersistOptions{})
}

// gamepadInformationScreen edits the brand and model remembered for the
// controller, lists its supported features and opens its manual. With no
// controller it shows the shared empty state.
func (m *appModel) gamepadInformationScreen() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-information-screen", Class: scrollFillClass, Children: []core.Node{
				core.View{Class: pageContentWideClass, Children: []core.Node{
					core.Text{
						Class:       "text-sm " + textMutedClass,
						ContentFunc: func() string { return locales.GamepadInformationSubtitle(m.cx) },
					},
					core.View{TestID: "gamepad-information-card", Class: cardClass, Children: []core.Node{
						core.View{Class: cardHeaderClass, Children: []core.Node{
							core.Text{Class: cardTitleClass, ContentFunc: func() string { return locales.GamepadInformationHeader(m.cx) }},
						}},
						core.View{Class: "flex flex-col gap-4 p-4", Children: []core.Node{
							core.Dynamic(func(*core.Scope) core.Node {
								editing := m.gamepadEditing.Get()
								return core.View{Class: "flex flex-col gap-4", Children: []core.Node{
									m.gamepadInformationField(
										"gamepad-info-brand",
										func() string { return locales.GamepadBrand(m.cx) },
										func() string { return locales.GamepadBrandPlaceholder(m.cx) },
										m.gamepadBrand,
										!editing,
									),
									m.gamepadInformationField(
										"gamepad-info-model",
										func() string { return locales.GamepadModel(m.cx) },
										func() string { return locales.GamepadModelPlaceholder(m.cx) },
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
					m.capabilitiesList(),
					core.View{TestID: "gamepad-information-options", Class: cardClass, Children: []core.Node{
						m.gamepadOptionRow("gamepad-info-manual", lucide.BookOpen(), func() string { return locales.GamepadViewManual(m.cx) }, func() string { return locales.GamepadViewManualDetail(m.cx) }, false, true, m.openGamepadManual),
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

func (m *appModel) gamepadInformationField(testID string, label, placeholder func() string, value *core.Signal[string], readonly bool) core.Node {
	class := textInputClass
	if readonly {
		class = readonlyInputClass
	}
	return core.View{Class: "flex flex-col gap-1", Children: []core.Node{
		core.Text{Class: inputLabelClass, ContentFunc: label},
		base.Input{
			TestID:          testID,
			Class:           class,
			Value:           value.Get,
			PlaceholderFunc: placeholder,
			MaxLength:       80,
			Readonly:        readonly,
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

func (m *appModel) capabilitiesList() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		if m.capabilitiesLoading.Get() {
			return m.capabilitiesStatus(locales.CapabilitiesLoading(m.cx))
		}
		if err := m.capabilitiesError.Get(); err != "" {
			return m.capabilitiesStatus(locales.CapabilitiesUnavailable(m.cx) + " " + err)
		}

		caps := m.capabilities.Get()
		if caps == nil {
			caps = &ControllerCapabilities{}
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

func protocolName(protocol Protocol) string {
	switch protocol {
	case ProtocolKeyLinker:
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
	return textValue(status.LatestVersion)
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

func buttonsValue(cx *core.Scope, caps ControllerCapabilities) string {
	if len(caps.Buttons) == 0 {
		return "—"
	}
	value := fmt.Sprintf("%d", len(caps.Buttons))
	if caps.ChangeKey {
		value += " · " + locales.CapabilitiesRemap(cx)
	}
	return value
}

func macrosValue(caps ControllerCapabilities) string {
	if caps.MacroSlots == 0 {
		return "—"
	}
	if len(caps.MacroNames) == 0 {
		return fmt.Sprintf("%d", caps.MacroSlots)
	}
	return fmt.Sprintf("%d · %s", caps.MacroSlots, strings.Join(caps.MacroNames, ", "))
}
