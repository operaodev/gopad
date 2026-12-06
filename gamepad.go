package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

// gamepadButton is the sidebar entry for the gamepad section. Its icon is a
// connected gamepad while a controller is active and the crossed-out one
// otherwise.
func (m *appModel) gamepadButton() core.Node {
	return m.sidebarItem(
		"gamepad-trigger",
		m.gamepadIcon,
		func() string { return locales.GamepadSection(m.cx) },
		"sidebar-gamepad-label",
		func() bool { return m.screen.Get() == screenGamepad },
		m.openGamepad,
	)
}

func (m *appModel) gamepadIcon() *core.SVG {
	if hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) {
		return lucide.Gamepad2()
	}
	return gamepadOffIcon()
}

// gamepadScreen shows the controller's state. With no controller it fills the
// whole content area with the shared empty state; with one it shows the
// connected card and the controller's features.
func (m *appModel) gamepadScreen() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: "gamepad-screen", Class: "min-h-0 flex-1", Children: []core.Node{
				core.View{Class: "mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
					m.pageHeader(pageHeader{
						backTestID:  "gamepad-back",
						back:        m.showDashboard,
						titleTestID: "gamepad-title",
						title:       func() string { return locales.GamepadSection(m.cx) },
						subtitle:    func() string { return locales.GamepadSubtitle(m.cx) },
					}),
					m.connectedHero(),
					m.capabilitiesGrid(),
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

func (m *appModel) capabilitiesGrid() core.Node {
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
		cards := []core.Node{
			m.capabilityCard("gamepad-capability-protocol", locales.ProtocolLabel(m.cx), protocolName(m.connected.Get().Protocol)),
			m.capabilityCard("gamepad-capability-vid", locales.CapabilitiesVid(m.cx), textValue(caps.VID)),
			m.capabilityCard("gamepad-capability-pid", locales.CapabilitiesPid(m.cx), textValue(caps.PID)),
			m.capabilityCard("gamepad-capability-model", locales.CapabilitiesModel(m.cx), intValue(caps.Model)),
			m.capabilityCard("gamepad-capability-version", locales.CapabilitiesVersion(m.cx), textValue(caps.Version)),
			m.capabilityCard("gamepad-capability-firmware-status", locales.CapabilitiesFirmwareStatus(m.cx), m.firmwareStatusValue()),
			m.capabilityCard("gamepad-capability-firmware-latest", locales.CapabilitiesFirmwareLatest(m.cx), m.firmwareLatestValue()),
			m.capabilityCard("gamepad-capability-joysticks", locales.CapabilitiesJoysticks(m.cx), axesValue(caps.JoystickLeft, caps.JoystickRight, caps.Joystick3D)),
			m.capabilityCard("gamepad-capability-triggers", locales.CapabilitiesTriggers(m.cx), axesValue(caps.TriggerLeft, caps.TriggerRight, false)),
			m.capabilityCard("gamepad-capability-buttons", locales.CapabilitiesButtons(m.cx), buttonsValue(m.cx, *caps)),
			m.capabilityCard("gamepad-capability-motors", locales.CapabilitiesMotors(m.cx), intValue(caps.MotorCount)),
			m.capabilityCard("gamepad-capability-macros", locales.CapabilitiesMacros(m.cx), macrosValue(*caps)),
			m.capabilityCard("gamepad-capability-lights", locales.CapabilitiesLights(m.cx), intValue(caps.LightZones)),
			m.capabilityCard("gamepad-capability-turbo", locales.CapabilitiesTurbo(m.cx), boolValue(m.cx, caps.Turbo)),
			m.capabilityCard("gamepad-capability-gyroscope", locales.CapabilitiesGyroscope(m.cx), boolValue(m.cx, caps.Gyroscope)),
			m.capabilityCard("gamepad-capability-eq", locales.CapabilitiesEQ(m.cx), boolValue(m.cx, caps.EQ)),
			m.capabilityCard("gamepad-capability-nfc", locales.CapabilitiesNFC(m.cx), boolValue(m.cx, caps.NFC)),
		}
		return core.View{
			TestID:   "gamepad-capabilities",
			Class:    "grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-3",
			Children: cards,
		}
	})
}

func (m *appModel) capabilitiesStatus(text string) core.Node {
	return core.View{TestID: "gamepad-capabilities-status", Class: cardClass + " p-3", Children: []core.Node{
		core.Text{
			Class:       "text-sm text-[#5c6a76] dark:text-[#8f98a0]",
			ContentFunc: func() string { return text },
		},
	}}
}

func (m *appModel) capabilityCard(testID, title, value string) core.Node {
	return core.View{TestID: testID, Class: cardClass + " flex flex-col gap-1 p-3", Children: []core.Node{
		core.Text{
			Class:       "text-xs font-medium uppercase tracking-wider text-[#5c6a76] dark:text-[#8f98a0]",
			ContentFunc: func() string { return title },
		},
		core.Text{
			TestID:      testID + "-value",
			Class:       "text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
			ContentFunc: func() string { return value },
		},
	}}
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
