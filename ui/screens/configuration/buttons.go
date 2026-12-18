package configuration

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	"github.com/operaodev/gopad/ui/icons"
)

func (m *Model) buttonsEditor(state *State) core.Node {
	const (
		editorID    = "config-buttons-editor"
		editorClass = "flex flex-col gap-4"
		listClass   = "grid grid-cols-1 gap-2 md:grid-cols-2"
	)
	entries := state.Draft.Buttons.Entries
	layout := m.layout()
	rows := make([]core.Node, 0, len(entries))
	for index, pair := range entries {
		rows = append(rows, m.buttonListRow(index, pair, layout, state.PickingButton == index))
	}
	var list core.Node
	if len(rows) == 0 {
		list = core.Text{
			Class:       "text-sm " + textMutedClass,
			ContentFunc: func() string { return locales.ConfigInvalid(m.cx) },
		}
	} else {
		list = core.View{Class: listClass, Children: rows}
	}
	return core.View{
		TestID: editorID,
		Class:  editorClass,
		Children: []core.Node{
			m.configCard(
				locales.CapabilitiesButtons(m.cx),
				locales.ConfigButtonListHint(m.cx),
				list,
			),
			m.buttonCaptureDialog(),
		},
	}
}

// buttonListRow shows one physical button and the output it currently sends.
func (m *Model) buttonListRow(index int, pair services.ButtonMappingEntry, layout Layout, selected bool) core.Node {
	const (
		rowClass      = "flex w-full items-center gap-2 rounded-lg border px-3 py-2 text-left transition-colors "
		selectedClass = "flex w-full items-center gap-2 rounded-lg border px-3 py-2 text-left transition-colors "
		sourceClass   = "flex size-10 shrink-0 items-center justify-center rounded-md transition-colors "
		outputClass   = "flex min-w-0 flex-1 items-center gap-2"
	)
	class := rowClass + optionSurfaceClass
	if selected {
		class = selectedClass + optionSelectedClass + " " + selectedRing2Class
	}
	return base.Button{
		TestID: fmt.Sprintf("config-source-%d", index),
		Class:  class,
		Label:  buttonKeyLabel(layout, pair.Input) + ": " + buttonKeyLabel(layout, pair.Output),
		OnPress: func(core.PressEvent) {
			m.openButtonPicker(index)
		},
		Children: []core.Node{
			core.View{
				TestID: fmt.Sprintf("config-source-key-%d", index),
				ClassFunc: func() string {
					if m.buttonInputPressed(layout, pair.Input) {
						return sourceClass + accentFillClass + " " + textOnAccentClass
					}
					return sourceClass + "bg-surface text-text"
				},
				Pressed:  func() bool { return m.buttonInputPressed(layout, pair.Input) },
				Children: []core.Node{buttonKeyVisual(layout, pair.Input, "size-6")},
			},
			core.Icon{
				Class: "size-4 shrink-0 " + textMutedClass,
				SVG:   lucide.ChevronRight(),
			},
			core.View{
				TestID: fmt.Sprintf("config-remap-%d", index),
				Class:  outputClass,
				Children: []core.Node{
					core.View{
						Class:    "flex min-w-0 items-center gap-2",
						Children: buttonOutputChildren(layout, pair.Output, pair.Output != pair.Input),
					},
				},
			},
		},
	}
}

// buttonCaptureDialog asks for the next controller press and assigns it to the
// selected physical button.
func (m *Model) buttonCaptureDialog() core.Node {
	const (
		dialogTestID  = "config-button-capture"
		backdropClass = "bg-black/60"
		popupClass    = "mx-4 w-full max-w-lg rounded-xl border border-border bg-surface p-5 shadow-xl"
		titleClass    = "text-lg font-semibold " + textPrimaryClass
		hintClass     = "text-sm " + textMutedClass
		iconBoxClass  = "flex size-20 items-center justify-center rounded-full border-2 border-selection-border bg-selected-fill text-accent"
		actionsClass  = "flex flex-wrap justify-end gap-2"
		currentClass  = "rounded-lg border border-line bg-inset-soft px-3 py-2 text-sm " + textMutedClass
	)
	return base.Dialog{
		Open: func() bool {
			state := m.Configuration()
			return state.PickingButton >= 0 && state.PickingButton < len(state.Draft.Buttons.Entries)
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				m.closeButtonPicker()
			}
		},
		OnClose: func() {
			m.stopButtonCapture()
		},
		BackdropClass: backdropClass,
		PopupClass:    popupClass,
		TestID:        dialogTestID,
		Label:         locales.ConfigSelectSource(m.cx),
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				state := m.Configuration()
				if state.PickingButton < 0 || state.PickingButton >= len(state.Draft.Buttons.Entries) {
					return core.View{}
				}
				pair := state.Draft.Buttons.Entries[state.PickingButton]
				layout := m.layout()
				inputName := buttonKeyLabel(layout, pair.Input)
				if state.PickingList {
					return m.buttonCaptureList(pair, layout)
				}
				return core.View{
					Class: "flex flex-col gap-4",
					Children: []core.Node{
						core.Text{
							Class:       titleClass,
							ContentFunc: func() string { return locales.ConfigRemapButton(m.cx, inputName) },
						},
						core.View{
							Class: "flex justify-center",
							Children: []core.Node{
								core.View{
									Class:    iconBoxClass,
									Children: []core.Node{buttonKeyVisual(layout, pair.Input, "size-10")},
								},
							},
						},
						core.Text{
							Class: hintClass,
							ContentFunc: func() string {
								return locales.ConfigPressButtonHint(m.cx, inputName)
							},
						},
						core.Text{
							Class: currentClass,
							ContentFunc: func() string {
								return locales.ConfigCurrentOutput(m.cx) + ": " + buttonKeyLabel(layout, pair.Output)
							},
						},
						core.View{
							Class: actionsClass,
							Children: []core.Node{
								m.configMiniButton("config-button-capture-list", locales.ConfigChooseFromList(m.cx), func() {
									m.showButtonCaptureList()
								}),
								m.configMiniButton("config-button-capture-match", locales.ConfigMatchPhysical(m.cx), func() {
									m.pickButtonOutput(pair.Input)
								}),
								m.configMiniButton("config-button-capture-cancel", locales.ConfigCancel(m.cx), func() {
									m.closeButtonPicker()
								}),
							},
						},
					},
				}
			}),
		},
	}
}

func (m *Model) buttonCaptureList(pair services.ButtonMappingEntry, layout Layout) core.Node {
	const (
		titleClass = "text-lg font-semibold " + textPrimaryClass
		hintClass  = "text-sm " + textMutedClass
	)
	pick := func(key services.Button) {
		m.pickButtonOutput(key)
	}
	return core.View{
		Class: "flex flex-col gap-4",
		Children: []core.Node{
			core.Text{
				Class:       titleClass,
				ContentFunc: func() string { return locales.ConfigRemapButton(m.cx, buttonKeyLabel(layout, pair.Input)) },
			},
			core.Text{
				Class:       hintClass,
				ContentFunc: func() string { return locales.ConfigChooseOutputHint(m.cx) },
			},
			core.Text{
				Class: "rounded-lg border border-line bg-inset-soft px-3 py-2 text-sm " + textMutedClass,
				ContentFunc: func() string {
					return locales.ConfigCurrentOutput(m.cx) + ": " + buttonKeyLabel(layout, pair.Output)
				},
			},
			core.Scroll{
				Class: "w-full",
				Style: core.Style{
					MaxHeight: core.Pt(280),
				},
				Children: []core.Node{
					m.buttonOutputGroup(locales.ConfigKeyGamepad(m.cx), "config-button-capture-gamepad", gamepadOutputKeys(), pair.Output, layout, pick),
					m.buttonOutputGroup(locales.ConfigKeySpecial(m.cx), "config-button-capture-special", specialOutputKeys(), pair.Output, layout, pick),
				},
			},
			core.View{
				Class: "flex flex-wrap justify-end gap-2",
				Children: []core.Node{
					m.configMiniButton("config-button-capture-press", locales.ConfigPressButton(m.cx), func() {
						m.showButtonCapturePress()
					}),
					m.configMiniButton("config-button-capture-cancel", locales.ConfigCancel(m.cx), func() {
						m.closeButtonPicker()
					}),
				},
			},
		},
	}
}

func (m *Model) openButtonPicker(index int) {
	m.Update(func(state *State) {
		state.PickingButton = index
		state.PickingList = false
	})
	m.cx.Post(m.startButtonCapture)
}

func (m *Model) showButtonCaptureList() {
	m.stopButtonCapture()
	m.Update(func(state *State) {
		state.PickingList = true
	})
}

func (m *Model) showButtonCapturePress() {
	m.Update(func(state *State) {
		state.PickingList = false
	})
	m.cx.Post(m.startButtonCapture)
}

func (m *Model) pickButtonOutput(key services.Button) {
	index := m.Configuration().PickingButton
	if index >= 0 {
		m.UpdateDraft(func(snapshot *Snapshot) {
			if index < len(snapshot.Buttons.Entries) {
				snapshot.Buttons.Entries[index].Output = key
			}
		})
	}
	m.closeButtonPicker()
}

func (m *Model) closeButtonPicker() {
	m.stopButtonCapture()
	m.Update(func(state *State) {
		state.PickingButton = -1
		state.PickingList = false
	})
}

// startButtonCapture watches the controller until the next button press.
func (m *Model) startButtonCapture() {
	m.stopButtonCapture()
	if m.section() != SectionButtons {
		return
	}
	epoch := m.buttonEpoch
	var previous [gamepad.ButtonCount]bool
	var frame func(time.Time)
	frame = func(time.Time) {
		if epoch != m.buttonEpoch || m.section() != SectionButtons {
			if epoch == m.buttonEpoch {
				m.buttonStop = nil
			}
			return
		}
		state := m.Configuration()
		if state.PickingButton < 0 || state.PickingList {
			if epoch == m.buttonEpoch {
				m.buttonStop = nil
			}
			return
		}
		if key, ok := m.pollButtonCapture(&previous); ok {
			m.pickButtonOutput(key)
			return
		}
		m.buttonStop = m.cx.RequestAnimationFrame(frame)
	}
	m.buttonStop = m.cx.RequestAnimationFrame(frame)
}

func (m *Model) stopButtonCapture() {
	m.buttonEpoch++
	if m.buttonStop != nil {
		m.buttonStop()
		m.buttonStop = nil
	}
	m.buttonGameID = -1
}

func (m *Model) pollButtonCapture(previous *[gamepad.ButtonCount]bool) (services.Button, bool) {
	pad, ok := m.input.Pad(m.cx, m.deviceName(), m.buttonGameID)
	if !ok {
		return "", false
	}
	m.buttonGameID = pad.ID
	layout := m.layout()
	for index := range gamepad.ButtonCount {
		button := gamepad.Button(index)
		pressed := pad.Buttons[button] >= 0.5
		if pressed && !previous[index] {
			previous[index] = true
			if key, ok := buttonKeyCode(layout, button); ok {
				return key, true
			}
		}
		previous[index] = pressed
	}
	return "", false
}

// buttonInputPressed reports whether the physical button mapped to key is down.
func (m *Model) buttonInputPressed(layout Layout, key services.Button) bool {
	input := m.stickInput.Get()
	if !input.Connected {
		return false
	}
	for index := range gamepad.ButtonCount {
		button, ok := buttonKeyCode(layout, gamepad.Button(index))
		if ok && button == key {
			return input.Buttons[index]
		}
	}
	return false
}

func buttonKeyCode(layout Layout, button gamepad.Button) (services.Button, bool) {
	nintendo := layout == LayoutNintendo
	switch button {
	case gamepad.ButtonSouth:
		if nintendo {
			return services.ButtonB, true
		}
		return services.ButtonA, true
	case gamepad.ButtonEast:
		if nintendo {
			return services.ButtonA, true
		}
		return services.ButtonB, true
	case gamepad.ButtonWest:
		if nintendo {
			return services.ButtonY, true
		}
		return services.ButtonX, true
	case gamepad.ButtonNorth:
		if nintendo {
			return services.ButtonX, true
		}
		return services.ButtonY, true
	case gamepad.ButtonLB:
		return services.ButtonL1, true
	case gamepad.ButtonRB:
		return services.ButtonR1, true
	case gamepad.ButtonLT:
		return services.ButtonL2, true
	case gamepad.ButtonRT:
		return services.ButtonR2, true
	case gamepad.ButtonBack:
		return services.ButtonMinus, true
	case gamepad.ButtonStart:
		return services.ButtonPlus, true
	case gamepad.ButtonLeftStick:
		return services.ButtonL3, true
	case gamepad.ButtonRightStick:
		return services.ButtonR3, true
	case gamepad.ButtonDPadUp:
		return services.ButtonUp, true
	case gamepad.ButtonDPadDown:
		return services.ButtonDown, true
	case gamepad.ButtonDPadLeft:
		return services.ButtonLeft, true
	case gamepad.ButtonDPadRight:
		return services.ButtonRight, true
	case gamepad.ButtonHome:
		return services.ButtonHome, true
	default:
		return "", false
	}
}

func buttonKeyLabel(layout Layout, key services.Button) string {
	nintendo := layout == LayoutNintendo
	switch key {
	case services.ButtonL1:
		if nintendo {
			return "L"
		}
		return "LB"
	case services.ButtonR1:
		if nintendo {
			return "R"
		}
		return "RB"
	case services.ButtonL2:
		if nintendo {
			return "ZL"
		}
		return "LT"
	case services.ButtonR2:
		if nintendo {
			return "ZR"
		}
		return "RT"
	case services.ButtonMinus:
		return "-"
	case services.ButtonPlus:
		return "+"
	default:
		return keyName(key)
	}
}

func (m *Model) buttonOutputGroup(title, prefix string, keys []services.Button, current services.Button, layout Layout, onPick func(services.Button)) core.Node {
	return core.View{
		Class: "flex flex-col gap-2",
		Children: []core.Node{
			core.Text{
				Class:       sectionLabelClass,
				ContentFunc: func() string { return title },
			},
			m.buttonOutputPalette(prefix, keys, current, layout, onPick),
		},
	}
}

func (m *Model) buttonOutputPalette(prefix string, keys []services.Button, current services.Button, layout Layout, onPick func(services.Button)) core.Node {
	children := make([]core.Node, 0, len(keys))
	for _, key := range keys {
		key := key
		children = append(children, m.buttonOutputKeyButton(prefix, key, current, layout, onPick))
	}
	return core.View{Class: "flex flex-wrap gap-2", Children: children}
}

func (m *Model) buttonOutputKeyButton(prefix string, key, current services.Button, layout Layout, onPick func(services.Button)) core.Node {
	const (
		baseClass     = "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-semibold " + optionSurfaceClass
		selectedClass = "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-bold " + accentFillClass + " " + textOnAccentClass + " " + selectedRing3Class
	)
	class := baseClass
	if key == current {
		class = selectedClass
	}
	label := buttonKeyLabel(layout, key)
	var children []core.Node
	if icon := buttonKeyIcon(key); icon != nil {
		children = append(children, core.Icon{Class: "size-6", SVG: icon})
	} else {
		children = append(children, core.Text{
			Class:       "truncate",
			ContentFunc: func() string { return label },
		})
	}
	return base.Button{
		TestID: fmt.Sprintf("%s-%d", prefix, keyNumber(key)),
		Class:  class,
		Label:  label,
		OnPress: func(core.PressEvent) {
			onPick(key)
		},
		Children: children,
	}
}

func buttonOutputChildren(layout Layout, key services.Button, changed bool) []core.Node {
	iconClass := "size-6"
	labelClass := "truncate text-xs font-semibold " + textMutedClass
	if changed {
		iconClass += " " + textAccentClass
		labelClass = "truncate text-xs font-semibold " + textAccentClass
	}
	if icon := buttonKeyIcon(key); icon != nil {
		return []core.Node{core.Icon{Class: iconClass, SVG: icon}}
	}
	return []core.Node{core.Text{
		Class:       labelClass,
		ContentFunc: func() string { return buttonKeyLabel(layout, key) },
	}}
}

func buttonKeyVisual(layout Layout, key services.Button, class string) core.Node {
	if icon := buttonKeyIcon(key); icon != nil {
		return core.Icon{Class: class, SVG: icon}
	}
	return core.Text{
		Class: "text-[11px] font-bold leading-none",
		ContentFunc: func() string {
			return buttonKeyLabel(layout, key)
		},
	}
}

func buttonKeyIcon(key services.Button) *core.SVG {
	switch key {
	case services.ButtonUp:
		return lucide.ArrowUp()
	case services.ButtonDown:
		return lucide.ArrowDown()
	case services.ButtonLeft:
		return lucide.ArrowLeft()
	case services.ButtonRight:
		return lucide.ArrowRight()
	case services.ButtonMinus:
		return lucide.Minus()
	case services.ButtonPlus:
		return lucide.Plus()
	case services.ButtonHome:
		return lucide.House()
	case services.ButtonNone:
		return lucide.Ban()
	case services.ButtonSensor:
		return lucide.Activity()
	}
	return icons.ControllerSource(key)
}
