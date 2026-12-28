// Configuration shell, sidebar, page header and the declarative feature registry.
// Adding a section starts here: register its metadata, availability, navigation and editor.
package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/internal/controller"
	"github.com/operaodev/gopad/locales"
)

// configuringController reports whether the controller layout is active.
func (m *appModel) configuringController() bool {
	return m.mainTab.Get() == tabGamepad && m.configurationOpen.Get()
}

// openControllerConfiguration enters the controller configuration screen at
// one section.
func (m *appModel) openControllerConfiguration(section Section) {
	if !hasDevice(m.connected.Get()) {
		m.openGamepad()
		return
	}
	if !m.configurationSectionSupported(section) {
		section = firstSupportedFeature(featureGroupOf(section), m.capabilities.Get())
		if !m.configurationSectionSupported(section) {
			return
		}
	}
	m.stopScanning()
	m.stopControllerPreview()
	m.configuration.StopButtonCapture()
	m.configurationSection.Set(section)
	m.configurationOpen.Set(true)
	m.gamepadNav.Push(routeGamepadConfiguration)
	if section == SectionSticks {
		m.cx.Post(m.configuration.StartStickTracking)
	}
	m.resetConfigurationUIState()
	m.configuration.Ensure()
}

// configurationSectionSupported reports whether the connected controller
// physically supports the features behind a section.
func (m *appModel) configurationSectionSupported(section Section) bool {
	feature, ok := featureForSection(section)
	if !ok {
		return false
	}
	return m.featureSupported(feature)
}

// leaveControllerConfiguration clears the active configuration screen state.
func (m *appModel) leaveControllerConfiguration() {
	m.configuration.StopStickTracking()
	m.configuration.StopButtonCapture()
	m.configurationOpen.Set(false)
}

// selectControllerConfiguration switches the active configuration section in
// place while keeping the shared subnavigation and footer.
func (m *appModel) selectControllerConfiguration(section Section) {
	if !m.configuringController() {
		return
	}
	m.configuration.StopButtonCapture()
	m.configurationSection.Set(section)
	if section == SectionSticks || section == SectionButtons ||
		section == SectionTriggers || section == SectionMotors {
		m.cx.Post(m.configuration.StartStickTracking)
	} else {
		m.configuration.StopStickTracking()
	}
	m.resetConfigurationUIState()
	m.configuration.Ensure()
}

func (m *appModel) resetConfigurationUIState() {
	m.configuration.Update(func(state *State) {
		state.Message = ""
		state.Error = ""
		state.PickingButton = -1
		state.PickingList = false
		state.EditingMacroStep = -1
		state.DeletingMacroStep = -1
		state.MacroAddAnother = false
		state.ClearingMacro = false
	})
}

// configurationSectionValue returns the active section from the app model.
func (m *appModel) configurationSectionValue() Section {
	return m.configurationSection.Get()
}

// controllerConfigurationTabs switches between the supported Button mapping
// editors in place. Special functions are standalone pages and show no tabs.
func (m *appModel) controllerConfigurationTabs() core.Node {
	group := featureGroupOf(m.configurationSection.Get())
	if group != configurationGroupMapping {
		return core.Group(nil)
	}
	features := featureGroupList(group)
	tabs := make([]Tab, 0, len(features))
	supported := make([]gamepadFeature, 0, len(features))
	for _, feature := range features {
		if !m.featureSupported(feature) {
			continue
		}
		supported = append(supported, feature)
		feature := feature
		tabs = append(tabs, Tab{
			Key:         feature.Key,
			Label:       feature.Title(m.cx),
			LabelFunc:   func() string { return feature.Title(m.cx) },
			TestID:      feature.TriggerID,
			LabelTestID: feature.LabelID,
			Selected:    m.configurationSection.Get() == feature.Section,
		})
	}
	if len(tabs) < 2 {
		return core.Group(nil)
	}
	return core.View{
		TestID: "controller-config-tabs",
		Children: []core.Node{Tabs(tabs, func(key string) {
			for _, feature := range supported {
				if feature.Key == key {
					m.selectControllerConfiguration(feature.Section)
					return
				}
			}
		}, "flex w-full items-center gap-1 overflow-x-auto rounded-xl border border-border bg-inset-soft p-1")},
	}
}

// controllerConfigurationSubnav is the phone sub-navigation for Button
// mapping, docked directly above the main bottom tab bar.
func (m *appModel) controllerConfigurationSubnav() core.Node {
	const (
		testID    = "controller-config-subnav"
		barClass  = "flex w-full shrink-0 items-stretch gap-0.5 border-t border-line bg-surface px-2 py-1.5"
		itemClass = "flex min-h-14 flex-1 basis-0 items-center justify-center rounded-lg px-1.5"
	)
	group := featureGroupOf(m.configurationSection.Get())
	if group != configurationGroupMapping {
		return core.Group(nil)
	}
	features := featureGroupList(group)
	items := make([]core.Node, 0, len(features))
	for _, feature := range features {
		feature := feature
		if !m.featureSupported(feature) {
			continue
		}
		active := func() bool { return m.configuringController() && m.configurationSection.Get() == feature.Section }
		ink := func() core.Color {
			pal := m.cx.Palette()
			if active() {
				return pal.Accent
			}
			return pal.TextMuted
		}
		items = append(items, base.Button{
			TestID:    feature.TriggerID,
			LabelFunc: func() string { return feature.Title(m.cx) },
			Role:      core.RoleTab,
			Selected:  active,
			Class:     itemClass,
			StyleFunc: func() core.Style {
				if active() {
					return core.Style{Background: core.ColorSelection}
				}
				return core.Style{}
			},
			OnPress: func(core.PressEvent) { m.selectControllerConfiguration(feature.Section) },
			Children: []core.Node{core.View{
				Class: "flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5",
				Children: []core.Node{
					core.Icon{
						Class:     "size-4 shrink-0",
						SVGFunc:   feature.Icon,
						StyleFunc: func() core.Style { return core.Style{Color: ink()} },
					},
					core.Text{
						TestID:      feature.LabelID,
						Class:       "max-w-full truncate text-center text-[11px] font-medium",
						ContentFunc: func() string { return feature.Title(m.cx) },
						StyleFunc:   func() core.Style { return core.Style{Color: ink()} },
						MaxLines:    1,
					},
				},
			}},
		})
	}
	if len(items) == 0 {
		return core.Group(nil)
	}
	return core.View{TestID: testID, Class: barClass, Children: items}
}

func (m *appModel) controllerConfigurationScreen() core.Node {
	const (
		screenID  = "controller-config-screen"
		scrollID  = "controller-config-scroll"
		pageClass = pageContentWideClass
	)
	return core.View{
		Class: "flex min-h-0 flex-1 flex-col",
		Children: []core.Node{
			core.View{
				TestID: screenID,
				Class:  "flex min-h-0 flex-1 flex-col",
				Children: []core.Node{
					core.Scroll{
						TestID: scrollID,
						Class:  "min-h-0 flex-1",
						Children: []core.Node{
							core.View{
								Class: pageClass,
								Children: []core.Node{
									core.Dynamic(func(*core.Scope) core.Node {
										return core.View{
											Class: "flex flex-col gap-3",
											Children: []core.Node{
												core.Show{
													When: func() bool {
														return !m.phoneLayout() &&
															featureGroupOf(m.configurationSection.Get()) == configurationGroupMapping
													},
													Then: func(*core.Scope) core.Node { return m.controllerConfigurationTabs() },
												},
												m.featurePageHeader(m.configurationSectionValue()),
											},
										}
									}),
									core.Dynamic(func(*core.Scope) core.Node {
										return m.configuration.Editor(m.configurationSectionValue())
									}),
								},
							},
						},
					},
					core.Dynamic(func(*core.Scope) core.Node {
						state := m.configuration.Configuration()
						if !state.Loaded {
							return core.Group(nil)
						}
						return m.configuration.Footer(state, m.configurationSectionValue())
					}),
					core.Show{
						When: func() bool {
							return m.phoneLayout() &&
								featureGroupOf(m.configurationSection.Get()) == configurationGroupMapping
						},
						Then: func(*core.Scope) core.Node { return m.controllerConfigurationSubnav() },
					},
				},
			},
			m.configuration.MacroDialogs(),
		},
	}
}

// featurePageHeader gives each configuration page a consistent identity
// without repeating the navigation title.
func (m *appModel) featurePageHeader(section Section) core.Node {
	const headerClass = "min-w-0 text-sm text-text-muted"
	feature, ok := featureForSection(section)
	if !ok {
		return core.Text{
			Class:       headerClass,
			ContentFunc: func() string { return locales.ControllerConfigurationSubtitle(m.cx) },
		}
	}
	summary := func() string {
		if feature.Summary != nil {
			return feature.Summary(m.cx)
		}
		return locales.ControllerConfigurationSubtitle(m.cx)
	}
	return core.Text{
		TestID:      "config-page-header",
		Class:       headerClass,
		ContentFunc: summary,
	}
}

func (m *appModel) controllerConfigurationTitle() string {
	current := m.configurationSection.Get()
	if feature, ok := featureForSection(current); ok {
		return feature.Title(m.cx)
	}
	return locales.CapabilitiesJoysticks(m.cx)
}

// configurationGroup identifies the configuration area a feature belongs to.
type configurationGroup uint8

const (
	configurationGroupMapping configurationGroup = iota
	configurationGroupSpecial
)

// gamepadFeature is the declarative description of one configuration screen.
// The same entry drives the Gamepad option list, the Button mapping sidebar,
// availability filtering, page titles and editor dispatch.
type gamepadFeature struct {
	Group     configurationGroup
	Section   Section
	Key       string
	TriggerID string
	LabelID   string
	Icon      func() *core.SVG
	Title     func(*core.Scope) string
	Summary   func(*core.Scope) string
	Supported func(*ControllerCapabilities) bool
	Editor    func(*Model, *State) core.Node
}

func gamepadFeatureList() []gamepadFeature {
	return []gamepadFeature{
		{
			Group:     configurationGroupMapping,
			Section:   SectionSticks,
			Key:       "joysticks",
			TriggerID: "config-joysticks-trigger",
			LabelID:   "sidebar-config-joysticks-label",
			Icon:      lucide.Joystick,
			Title:     locales.CapabilitiesJoysticks,
			Summary:   locales.GamepadSticksDetail,
			Supported: coreControllerSection,
			Editor:    func(m *Model, state *State) core.Node { return m.sticksEditor(state) },
		},
		{
			Group:     configurationGroupMapping,
			Section:   SectionTriggers,
			Key:       "triggers",
			TriggerID: "config-triggers-trigger",
			LabelID:   "sidebar-config-triggers-label",
			Icon:      triggerIcon,
			Title:     locales.CapabilitiesTriggers,
			Summary:   locales.GamepadTriggersDetail,
			Supported: coreControllerSection,
			Editor:    func(m *Model, state *State) core.Node { return m.triggersEditor(state) },
		},
		{
			Group:     configurationGroupMapping,
			Section:   SectionButtons,
			Key:       "buttons",
			TriggerID: "config-buttons-trigger",
			LabelID:   "sidebar-config-buttons-label",
			Icon:      lucide.GamepadDirectional,
			Title:     locales.ControllerConfigurationButtonMapping,
			Summary:   locales.GamepadButtonsDetail,
			Supported: coreControllerSection,
			Editor:    func(m *Model, state *State) core.Node { return m.buttonsEditor(state) },
		},
		{
			Group:     configurationGroupSpecial,
			Section:   SectionLights,
			Key:       "lights",
			TriggerID: "config-lights-trigger",
			LabelID:   "sidebar-config-lights-label",
			Icon:      lucide.Lightbulb,
			Title:     locales.CapabilitiesLights,
			Summary:   locales.GamepadLightsDetail,
			Supported: sectionSupport(controller.SectionLighting),
			Editor:    func(m *Model, state *State) core.Node { return m.lightsEditor(state) },
		},
		{
			Group:     configurationGroupSpecial,
			Section:   SectionMotors,
			Key:       "vibration",
			TriggerID: "config-vibration-trigger",
			LabelID:   "sidebar-config-vibration-label",
			Icon:      lucide.Vibrate,
			Title:     locales.ControllerConfigurationVibration,
			Summary:   locales.GamepadVibrationDetail,
			Supported: sectionSupport(controller.SectionVibration),
			Editor:    func(m *Model, state *State) core.Node { return m.vibrationEditor(state) },
		},
		{
			Group:     configurationGroupSpecial,
			Section:   SectionTurbo,
			Key:       "turbo",
			TriggerID: "config-turbo-trigger",
			LabelID:   "sidebar-config-turbo-label",
			Icon:      lucide.Zap,
			Title:     locales.ControllerConfigurationTurbo,
			Summary:   locales.GamepadTurboDetail,
			Supported: sectionSupport(controller.SectionTurbo),
			Editor:    func(m *Model, state *State) core.Node { return m.turboEditor(state) },
		},
		{
			Group:     configurationGroupSpecial,
			Section:   SectionMacros,
			Key:       "macros",
			TriggerID: "config-macros-trigger",
			LabelID:   "sidebar-config-macros-label",
			Icon:      lucide.Layers,
			Title:     locales.CapabilitiesMacros,
			Summary:   locales.GamepadMacrosDetail,
			Supported: sectionSupport(controller.SectionMacros),
			Editor:    func(m *Model, state *State) core.Node { return m.macrosEditor(state) },
		},
	}
}

func coreControllerSection(*ControllerCapabilities) bool { return true }

func sectionSupport(id controller.SectionID) func(*ControllerCapabilities) bool {
	return func(caps *ControllerCapabilities) bool {
		return caps != nil && caps.Supports(id)
	}
}

func featureForSection(section Section) (gamepadFeature, bool) {
	for _, feature := range gamepadFeatureList() {
		if feature.Section == section {
			return feature, true
		}
	}
	return gamepadFeature{}, false
}

func featureGroupList(group configurationGroup) []gamepadFeature {
	all := gamepadFeatureList()
	out := make([]gamepadFeature, 0, len(all))
	for _, feature := range all {
		if feature.Group == group {
			out = append(out, feature)
		}
	}
	return out
}

func featureGroupDefault(group configurationGroup) Section {
	features := featureGroupList(group)
	for _, feature := range features {
		if feature.Supported == nil || feature.Supported(nil) {
			return feature.Section
		}
	}
	if len(features) > 0 {
		return features[0].Section
	}
	return SectionSticks
}

func featureGroupOf(section Section) configurationGroup {
	if feature, ok := featureForSection(section); ok {
		return feature.Group
	}
	return configurationGroupMapping
}

func (m *appModel) featureSupported(feature gamepadFeature) bool {
	if feature.Supported == nil {
		return true
	}
	return feature.Supported(m.capabilities.Get())
}

func firstSupportedFeature(group configurationGroup, caps *ControllerCapabilities) Section {
	for _, feature := range featureGroupList(group) {
		if feature.Supported == nil || feature.Supported(caps) {
			return feature.Section
		}
	}
	return featureGroupDefault(group)
}

// optionTestID maps a section to its Gamepad option entry.
func optionTestID(section Section) string {
	switch section {
	case SectionSticks:
		return "gamepad-configure-mapping"
	case SectionLights:
		return "gamepad-configure-lights"
	case SectionMotors:
		return "gamepad-configure-vibration"
	case SectionTurbo:
		return "gamepad-configure-turbo"
	case SectionMacros:
		return "gamepad-configure-macros"
	default:
		return ""
	}
}
