package configuration

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	"github.com/operaodev/gopad/ui/components"
)

func (m *Model) macrosEditor(state *State) core.Node {
	slots := macroSlots(state, m.capabilities())
	if len(slots) == 0 {
		return m.configCard(locales.CapabilitiesMacros(m.cx), locales.ConfigInvalid(m.cx))
	}
	selected := state.SelectedMacro
	if !containsInt(slots, selected) {
		selected = slots[0]
	}
	macro, ok := state.Draft.Macros[selected]
	if !ok {
		macro = newMacro(selected)
	}
	dirty := m.Dirty(SectionMacros)
	tabs := make([]components.Tab, 0, len(slots))
	for _, slot := range slots {
		tabs = append(tabs, components.Tab{
			Key:      fmt.Sprintf("%d", slot),
			Label:    macroName(slot),
			TestID:   fmt.Sprintf("config-macro-slot-%d", slot),
			Selected: slot == selected,
			Dirty:    slot == selected && dirty,
		})
	}
	add := m.configActionButton("config-macro-add-step", locales.ConfigMacroAddStep(m.cx), false, len(macro.Steps) >= 16, func() {
		m.Update(func(state *State) {
			macro := state.Draft.Macros[selected]
			if len(macro.Steps) >= 16 {
				return
			}
			macro.Steps = append(macro.Steps, services.MacroStep{
				Duration: 20 * time.Millisecond,
				Pause:    20 * time.Millisecond,
			})
			state.Draft.Macros[selected] = macro
			state.SelectedMacroStep = len(macro.Steps) - 1
			state.EditingMacroStep = len(macro.Steps) - 1
			state.Message = ""
			state.Error = ""
		})
	})
	cleared := len(macro.Steps) == 1 &&
		!macroStepActive(macro.Steps[0]) &&
		macro.Steps[0].Duration == 20*time.Millisecond &&
		macro.Steps[0].Pause == 20*time.Millisecond
	clear := m.configActionButton("config-macro-clear", locales.ConfigMacroClear(m.cx), false, cleared, func() {
		m.Update(func(state *State) {
			state.Draft.Macros[selected] = newMacro(selected)
			state.SelectedMacroStep = 0
			state.EditingMacroStep = -1
			state.Message = ""
			state.Error = ""
		})
	})
	rows := make([]core.Node, 0, len(macro.Steps))
	for index, step := range macro.Steps {
		rows = append(rows, m.macroStepRow(state, selected, index, step))
	}
	var stepList core.Node
	if len(rows) == 0 {
		stepList = core.Text{
			Class:       "text-sm " + textMutedClass,
			ContentFunc: func() string { return locales.ConfigMacroEmpty(m.cx) },
		}
	} else {
		stepList = core.View{Class: "flex flex-col gap-2", Children: rows}
	}

	return core.View{
		TestID: "config-macros-editor",
		Class:  "flex flex-col gap-4",
		Children: []core.Node{
			components.Tabs(tabs, func(key string) {
				slot := 0
				_, _ = fmt.Sscanf(key, "%d", &slot)
				m.Update(func(state *State) {
					state.SelectedMacro = slot
					state.SelectedMacroStep = 0
					state.EditingMacroStep = -1
					state.DeletingMacroStep = -1
					state.Message = ""
					state.Error = ""
				})
			}, ""),
			m.configCard(
				locales.ConfigMacroSlot(m.cx, macroName(selected)),
				locales.ConfigMacroReleaseHint(m.cx),
				core.View{
					Class: "flex flex-wrap items-center justify-between gap-3",
					Children: []core.Node{
						core.View{
							Class: "flex items-center gap-2",
							Children: []core.Node{
								core.Text{
									Class: "text-sm font-semibold " + textMutedClass,
									ContentFunc: func() string {
										return locales.ConfigMacroSteps(m.cx)
									},
								},
								core.Text{
									Class: badgeClass,
									ContentFunc: func() string {
										return fmt.Sprintf("%d / 16", len(macro.Steps))
									},
								},
							},
						},
						core.View{
							Class: "flex items-center gap-2",
							Children: []core.Node{
								clear,
								add,
							},
						},
					},
				},
				stepList,
			),
			m.macroStepDialog(),
			m.macroDeleteDialog(),
		},
	}
}

func (m *Model) macroStepRow(state *State, slot, index int, step services.MacroStep) core.Node {
	const (
		rowClass     = "flex w-full items-center gap-3 rounded-lg border px-3 py-2.5 text-left transition-colors "
		rowIdle      = "border-line bg-inset-soft text-text-muted"
		rowSelected  = "border-selection-border bg-selected-fill text-accent"
		numberClass  = "flex size-7 shrink-0 items-center justify-center rounded-md text-xs font-bold "
		numberIdle   = "bg-surface text-text-muted"
		numberActive = "bg-accent-soft text-accent"
		mainClass    = "flex min-w-0 flex-1 flex-col gap-0.5"
		titleClass   = "whitespace-nowrap text-sm font-semibold"
		summaryClass = "flex flex-wrap items-center gap-1.5 text-[11px] " + textMutedClass
		openClass    = "flex min-w-0 flex-1 items-center gap-3 text-left"
	)
	active := macroStepActive(step)
	open := state.EditingMacroStep == index
	class := rowClass + rowIdle
	if open {
		class = rowClass + rowSelected
	}
	if !active && !open {
		class += " opacity-65"
	}
	number := numberClass + numberIdle
	if open || active {
		number = numberClass + numberActive
	}
	summary := make([]core.Node, 0, len(step.Buttons)+3)
	if !active {
		summary = append(summary, core.Text{
			Class:       summaryClass,
			ContentFunc: func() string { return locales.ConfigMacroPause(m.cx) },
		})
	} else {
		for _, key := range step.Buttons {
			if icon := buttonKeyIcon(key); icon != nil {
				summary = append(summary, core.Icon{Class: "size-4", SVG: icon})
			}
		}
		if step.LeftStick != services.StickNeutral {
			summary = append(summary, core.Text{
				Class:       "font-semibold text-accent",
				ContentFunc: func() string { return "LS " + stickDirectionGlyph(step.LeftStick) },
			})
		}
		if step.RightStick != services.StickNeutral {
			summary = append(summary, core.Text{
				Class:       "font-semibold text-accent",
				ContentFunc: func() string { return "RS " + stickDirectionGlyph(step.RightStick) },
			})
		}
	}
	summary = append(summary, core.Text{
		Class: "font-medium",
		ContentFunc: func() string {
			return locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Duration/time.Millisecond)) +
				" · +" + locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Pause/time.Millisecond))
		},
	})
	openRow := base.Button{
		TestID: fmt.Sprintf("config-macro-step-%d", index),
		Class:  openClass,
		Label:  locales.ConfigMacroStep(m.cx, fmt.Sprintf("%d", index+1)) + ": " + m.macroStepSummary(step),
		OnPress: func(core.PressEvent) {
			m.Update(func(state *State) {
				state.SelectedMacro = slot
				state.SelectedMacroStep = index
				state.EditingMacroStep = index
			})
		},
		Children: []core.Node{
			core.View{Class: number, Children: []core.Node{
				core.Text{ContentFunc: func() string { return fmt.Sprintf("%d", index+1) }},
			}},
			core.View{
				Class: mainClass,
				Children: []core.Node{
					core.Text{
						Class:       titleClass,
						ContentFunc: func() string { return locales.ConfigMacroStep(m.cx, fmt.Sprintf("%d", index+1)) },
					},
					core.View{Class: summaryClass, Children: summary},
				},
			},
			core.Icon{Class: "size-4 shrink-0 " + textMutedClass, SVG: lucide.ChevronRight()},
		},
	}
	macro := state.Draft.Macros[slot]
	return core.View{
		Class: class,
		Children: []core.Node{
			openRow,
			core.Show{When: func() bool { return len(macro.Steps) > 1 }, Then: func(*core.Scope) core.Node {
				return m.configIconButton(
					fmt.Sprintf("config-macro-step-%d-row-delete", index),
					locales.ConfigMacroDelete(m.cx),
					lucide.Trash(),
					func() { m.requestDeleteMacroStep(index) },
				)
			}},
		},
	}
}

func (m *Model) macroStepDialog() core.Node {
	const (
		popupClass = "mx-4 max-h-[86vh] w-full max-w-2xl rounded-xl border border-border bg-surface p-5 shadow-xl"
		titleClass = "text-lg font-semibold " + textPrimaryClass
		hintClass  = "text-sm " + textMutedClass
	)
	return base.Dialog{
		Open: func() bool {
			state := m.Configuration()
			macro, ok := state.Draft.Macros[state.SelectedMacro]
			return ok && state.EditingMacroStep >= 0 && state.EditingMacroStep < len(macro.Steps)
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				m.closeMacroStep()
			}
		},
		PopupClass:     popupClass,
		TestID:         "config-macro-step-dialog",
		Label:          locales.ConfigMacroEditStep(m.cx),
		BackdropClass:  "bg-black/50",
		BackdropTestID: "config-macro-step-backdrop",
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				state := m.Configuration()
				index := state.EditingMacroStep
				slot := state.SelectedMacro
				macro, ok := state.Draft.Macros[slot]
				if !ok || index < 0 || index >= len(macro.Steps) {
					return core.View{}
				}
				step := macro.Steps[index]
				source := state.Draft.Layout
				layout := macroButtonLayout(source)
				directions := m.macroDirectionControls(index, slot, source, step)
				keys := m.macroKeyPalette(index, layout, step)
				hold := components.Stepper(components.StepperProps{
					TestID: fmt.Sprintf("config-macro-step-%d", index),
					Label:  locales.ConfigMacroHold(m.cx),
					Value:  int(step.Duration / time.Millisecond),
					Min:    20,
					Step:   5,
					Format: func(value int) string {
						return locales.ConfigMs(m.cx, fmt.Sprintf("%d", value))
					},
					OnChange: func(value int) {
						m.updateMacroStep(slot, index, func(step *services.MacroStep) {
							step.Duration = time.Duration(value) * time.Millisecond
						})
					},
				})
				pause := components.Stepper(components.StepperProps{
					TestID: fmt.Sprintf("config-macro-step-%d-pause", index),
					Label:  locales.ConfigMacroPause(m.cx),
					Value:  int(step.Pause / time.Millisecond),
					Min:    0,
					Step:   5,
					Format: func(value int) string {
						return locales.ConfigMs(m.cx, fmt.Sprintf("%d", value))
					},
					OnChange: func(value int) {
						m.updateMacroStep(slot, index, func(step *services.MacroStep) {
							step.Pause = time.Duration(value) * time.Millisecond
						})
					},
				})
				return core.View{
					Class: "flex flex-col gap-4",
					Children: []core.Node{
						core.View{
							Class: "flex items-start justify-between gap-3",
							Children: []core.Node{
								core.View{
									Class: "flex flex-col gap-1",
									Children: []core.Node{
										core.Text{
											Class: titleClass,
											ContentFunc: func() string {
												return locales.ConfigMacroStep(m.cx, fmt.Sprintf("%d", index+1))
											},
										},
										core.Text{
											Class:       hintClass,
											ContentFunc: func() string { return locales.ConfigMacroReleaseHint(m.cx) },
										},
									},
								},
								m.configIconButton(fmt.Sprintf("config-macro-step-%d-close", index), locales.Close(m.cx), lucide.X(), m.closeMacroStep),
							},
						},
						core.View{
							Class:    "flex flex-wrap items-center gap-2",
							Children: []core.Node{hold, pause},
						},
						core.Text{
							Class:       sectionLabelClass,
							ContentFunc: func() string { return locales.ConfigMacroButtons(m.cx) },
						},
						core.Scroll{
							Class: "w-full",
							Style: core.Style{
								MaxHeight: core.Pt(260),
							},
							Children: []core.Node{keys},
						},
						core.Text{
							Class:       sectionLabelClass,
							ContentFunc: func() string { return locales.ConfigMacroDirections(m.cx) },
						},
						directions,
						core.View{
							Class: "flex flex-wrap items-center justify-between gap-2 border-t border-line pt-4",
							Children: []core.Node{
								core.View{
									Class: "flex items-center gap-2",
									Children: []core.Node{
										m.configIconButton(fmt.Sprintf("config-macro-step-%d-copy", index), locales.ConfigMacroDuplicate(m.cx), lucide.Copy(), func() {
											m.duplicateMacroStep(slot, index)
										}),
										core.Show{When: func() bool { return len(macro.Steps) > 1 }, Then: func(*core.Scope) core.Node {
											return m.configIconButton(fmt.Sprintf("config-macro-step-%d-delete", index), locales.ConfigMacroDelete(m.cx), lucide.Trash(), func() {
												m.requestDeleteMacroStep(index)
											})
										}},
									},
								},
								m.configActionButton("config-macro-step-done", locales.ConfigMacroDone(m.cx), false, false, func() {
									m.closeMacroStep()
								}),
							},
						},
					},
				}
			}),
		},
	}
}

func (m *Model) macroKeyPalette(index int, layout MacroLayout, step services.MacroStep) core.Node {
	buttons := make([]core.Node, 0, len(layout))
	for _, key := range layout {
		key := key
		selected := containsKey(step.Buttons, key)
		class := "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-semibold " + optionSurfaceClass
		if selected {
			class = "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-bold " + accentFillClass + " " + textOnAccentClass + " " + selectedRing3Class
		}
		visual := make([]core.Node, 0, 1)
		if icon := buttonKeyIcon(key); icon != nil {
			visual = append(visual, core.Icon{Class: "size-6", SVG: icon})
		} else {
			visual = append(visual, core.Text{
				Class:       "truncate",
				ContentFunc: func() string { return buttonKeyLabel(LayoutXbox, key) },
			})
		}
		buttons = append(buttons, base.Button{
			TestID: fmt.Sprintf("config-macro-step-%d-key-%d", index, keyNumber(key)),
			Class:  class,
			Label:  buttonKeyLabel(LayoutXbox, key),
			OnPress: func(core.PressEvent) {
				m.updateMacroStep(m.Configuration().SelectedMacro, index, func(step *services.MacroStep) {
					step.Buttons = toggleKey(step.Buttons, key)
				})
			},
			Children: visual,
		})
	}
	return core.View{Class: "flex flex-wrap gap-2", Children: buttons}
}

func (m *Model) macroDirectionControls(index, slot int, layout MacroLayout, step services.MacroStep) core.Node {
	pads := make([]core.Node, 0, 3)
	if dpad := macroDPadLayout(layout); len(dpad) > 0 {
		pads = append(pads, components.DirectionPad(components.DirectionPadProps{
			TestID: fmt.Sprintf("config-macro-step-%d-dpad", index),
			Label:  locales.ConfigMacroDPad(m.cx),
			Name: func(direction components.Direction) string {
				return directionName(m.cx, direction)
			},
			Selected: func(direction components.Direction) bool {
				return dpadSelected(direction, step.Buttons, dpad)
			},
			OnSelect: func(direction components.Direction) {
				m.updateMacroStep(slot, index, func(step *services.MacroStep) {
					step.Buttons = removeKeys(step.Buttons, dpad)
					step.Buttons = append(step.Buttons, dpadDirectionKeys(direction, dpad)...)
				})
			},
		}))
	}
	pads = append(pads,
		m.macroStickPad(index, slot, true, step.LeftStick),
		m.macroStickPad(index, slot, false, step.RightStick),
	)
	return core.View{
		Class:    "flex flex-wrap justify-around gap-3",
		Children: pads,
	}
}

func (m *Model) macroStickPad(index, slot int, left bool, current services.StickDirection) core.Node {
	label := locales.ConfigMacroLeftStick(m.cx)
	prefix := "left-stick"
	if !left {
		label = locales.ConfigMacroRightStick(m.cx)
		prefix = "right-stick"
	}
	return components.DirectionPad(components.DirectionPadProps{
		TestID: fmt.Sprintf("config-macro-step-%d-%s", index, prefix),
		Label:  label,
		Name: func(direction components.Direction) string {
			return directionName(m.cx, direction)
		},
		Selected: func(direction components.Direction) bool {
			return stickDirection(direction) == current
		},
		OnSelect: func(direction components.Direction) {
			m.updateMacroStep(slot, index, func(step *services.MacroStep) {
				if left {
					step.LeftStick = stickDirection(direction)
					return
				}
				step.RightStick = stickDirection(direction)
			})
		},
	})
}

func directionName(cx *core.Scope, direction components.Direction) string {
	switch direction {
	case components.DirectionUp:
		return locales.ConfigDirectionUp(cx)
	case components.DirectionUpRight:
		return locales.ConfigDirectionUpRight(cx)
	case components.DirectionRight:
		return locales.ConfigDirectionRight(cx)
	case components.DirectionDownRight:
		return locales.ConfigDirectionDownRight(cx)
	case components.DirectionDown:
		return locales.ConfigDirectionDown(cx)
	case components.DirectionDownLeft:
		return locales.ConfigDirectionDownLeft(cx)
	case components.DirectionLeft:
		return locales.ConfigDirectionLeft(cx)
	case components.DirectionUpLeft:
		return locales.ConfigDirectionUpLeft(cx)
	default:
		return locales.ConfigDirectionNeutral(cx)
	}
}

func stickDirectionName(cx *core.Scope, direction services.StickDirection) string {
	return directionName(cx, directionFromStick(direction))
}

func stickDirectionGlyph(direction services.StickDirection) string {
	switch direction {
	case services.StickUp:
		return "↑"
	case services.StickUpRight:
		return "↗"
	case services.StickRight:
		return "→"
	case services.StickDownRight:
		return "↘"
	case services.StickDown:
		return "↓"
	case services.StickDownLeft:
		return "↙"
	case services.StickLeft:
		return "←"
	case services.StickUpLeft:
		return "↖"
	default:
		return "•"
	}
}

func stickDirection(direction components.Direction) services.StickDirection {
	switch direction {
	case components.DirectionUp:
		return services.StickUp
	case components.DirectionUpRight:
		return services.StickUpRight
	case components.DirectionRight:
		return services.StickRight
	case components.DirectionDownRight:
		return services.StickDownRight
	case components.DirectionDown:
		return services.StickDown
	case components.DirectionDownLeft:
		return services.StickDownLeft
	case components.DirectionLeft:
		return services.StickLeft
	case components.DirectionUpLeft:
		return services.StickUpLeft
	default:
		return services.StickNeutral
	}
}

func directionFromStick(direction services.StickDirection) components.Direction {
	switch direction {
	case services.StickUp:
		return components.DirectionUp
	case services.StickUpRight:
		return components.DirectionUpRight
	case services.StickRight:
		return components.DirectionRight
	case services.StickDownRight:
		return components.DirectionDownRight
	case services.StickDown:
		return components.DirectionDown
	case services.StickDownLeft:
		return components.DirectionDownLeft
	case services.StickLeft:
		return components.DirectionLeft
	case services.StickUpLeft:
		return components.DirectionUpLeft
	default:
		return components.DirectionNeutral
	}
}

func macroDPadLayout(layout MacroLayout) []services.Button {
	order := []services.Button{
		services.ButtonUp,
		services.ButtonRight,
		services.ButtonDown,
		services.ButtonLeft,
	}
	keys := make([]services.Button, 0, len(order))
	for _, key := range order {
		if containsKey(layout, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func dpadDirectionKeys(direction components.Direction, available []services.Button) []services.Button {
	var wanted []services.Button
	switch direction {
	case components.DirectionUp:
		wanted = []services.Button{services.ButtonUp}
	case components.DirectionUpRight:
		wanted = []services.Button{services.ButtonUp, services.ButtonRight}
	case components.DirectionRight:
		wanted = []services.Button{services.ButtonRight}
	case components.DirectionDownRight:
		wanted = []services.Button{services.ButtonDown, services.ButtonRight}
	case components.DirectionDown:
		wanted = []services.Button{services.ButtonDown}
	case components.DirectionDownLeft:
		wanted = []services.Button{services.ButtonDown, services.ButtonLeft}
	case components.DirectionLeft:
		wanted = []services.Button{services.ButtonLeft}
	case components.DirectionUpLeft:
		wanted = []services.Button{services.ButtonUp, services.ButtonLeft}
	}
	keys := make([]services.Button, 0, len(wanted))
	for _, key := range wanted {
		if containsKey(available, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func dpadSelected(direction components.Direction, buttons []services.Button, available []services.Button) bool {
	return sameKeySet(filterKeys(buttons, available), dpadDirectionKeys(direction, available))
}

func filterKeys(keys, allowed []services.Button) []services.Button {
	out := make([]services.Button, 0, len(keys))
	for _, key := range keys {
		if containsKey(allowed, key) {
			out = append(out, key)
		}
	}
	return out
}

func sameKeySet(left, right []services.Button) bool {
	if len(left) != len(right) {
		return false
	}
	for _, key := range left {
		if !containsKey(right, key) {
			return false
		}
	}
	return true
}

func removeKeys(keys, remove []services.Button) []services.Button {
	out := make([]services.Button, 0, len(keys))
	for _, key := range keys {
		if !containsKey(remove, key) {
			out = append(out, key)
		}
	}
	return out
}

func isDPadKey(key services.Button) bool {
	switch key {
	case services.ButtonUp, services.ButtonRight, services.ButtonDown, services.ButtonLeft:
		return true
	default:
		return false
	}
}

func (m *Model) macroDeleteDialog() core.Node {
	const (
		popupClass   = "mx-4 w-full max-w-sm rounded-xl border border-border bg-surface p-5 shadow-xl"
		titleClass   = "text-base font-semibold " + textPrimaryClass
		messageClass = "text-sm " + textMutedClass
		actionsClass = "flex flex-wrap justify-end gap-2"
	)
	return base.Dialog{
		Open: func() bool {
			state := m.Configuration()
			return state.DeletingMacroStep >= 0
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				m.cancelDeleteMacroStep()
			}
		},
		BackdropClass:            "bg-black/60",
		BackdropTestID:           "config-macro-delete-backdrop",
		PopupClass:               popupClass,
		TestID:                   "config-macro-delete-dialog",
		Role:                     core.RoleAlertDialog,
		Label:                    locales.ConfigMacroDeleteStepTitle(m.cx),
		AccessibilityDescription: locales.ConfigMacroDeleteStepMessage(m.cx),
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				state := m.Configuration()
				slot := state.SelectedMacro
				index := state.DeletingMacroStep
				macro, ok := state.Draft.Macros[slot]
				if !ok || index < 0 || index >= len(macro.Steps) {
					return core.View{}
				}
				return core.View{
					Class: "flex flex-col gap-4",
					Children: []core.Node{
						core.Text{
							Class:       titleClass,
							ContentFunc: func() string { return locales.ConfigMacroDeleteStepTitle(m.cx) },
						},
						core.Text{
							Class:       messageClass,
							ContentFunc: func() string { return locales.ConfigMacroDeleteStepMessage(m.cx) },
						},
						core.View{
							Class: actionsClass,
							Children: []core.Node{
								m.configActionButton("config-macro-delete-cancel", locales.Close(m.cx), false, false, m.cancelDeleteMacroStep),
								m.configDangerActionButton("config-macro-delete-confirm", locales.ConfigMacroDelete(m.cx), func() {
									m.deleteMacroStep(slot, index)
									m.cancelDeleteMacroStep()
								}),
							},
						},
					},
				}
			}),
		},
	}
}

func (m *Model) requestDeleteMacroStep(index int) {
	m.Update(func(state *State) {
		state.DeletingMacroStep = index
	})
}

func (m *Model) cancelDeleteMacroStep() {
	m.Update(func(state *State) {
		state.DeletingMacroStep = -1
	})
}

func (m *Model) duplicateMacroStep(slot, index int) {
	m.Update(func(state *State) {
		macro := state.Draft.Macros[slot]
		if len(macro.Steps) >= 16 || index < 0 || index >= len(macro.Steps) {
			return
		}
		source := macro.Steps[index]
		copyStep := services.MacroStep{
			Duration:   source.Duration,
			Pause:      source.Pause,
			Buttons:    append([]services.Button(nil), source.Buttons...),
			LeftStick:  source.LeftStick,
			RightStick: source.RightStick,
		}
		macro.Steps = append(macro.Steps[:index+1], append([]services.MacroStep{copyStep}, macro.Steps[index+1:]...)...)
		state.Draft.Macros[slot] = macro
		state.SelectedMacroStep = index + 1
		state.EditingMacroStep = index + 1
	})
}

func (m *Model) deleteMacroStep(slot, index int) {
	m.Update(func(state *State) {
		macro := state.Draft.Macros[slot]
		if index < 0 || index >= len(macro.Steps) || len(macro.Steps) <= 1 {
			state.DeletingMacroStep = -1
			return
		}
		editorOpen := state.EditingMacroStep >= 0
		macro.Steps = append(macro.Steps[:index], macro.Steps[index+1:]...)
		state.Draft.Macros[slot] = macro
		if index < state.SelectedMacroStep {
			state.SelectedMacroStep--
		}
		if state.SelectedMacroStep >= len(macro.Steps) {
			state.SelectedMacroStep = len(macro.Steps) - 1
		}
		if editorOpen {
			if index < state.EditingMacroStep {
				state.EditingMacroStep--
			}
			if state.EditingMacroStep >= len(macro.Steps) {
				state.EditingMacroStep = len(macro.Steps) - 1
			}
		}
		state.DeletingMacroStep = -1
	})
}

func (m *Model) closeMacroStep() {
	m.Update(func(state *State) {
		state.EditingMacroStep = -1
		state.DeletingMacroStep = -1
	})
}

func (m *Model) macroStepSummary(step services.MacroStep) string {
	names := make([]string, 0, len(step.Buttons)+2)
	for _, key := range step.Buttons {
		names = append(names, keyName(key))
	}
	if step.LeftStick != services.StickNeutral {
		names = append(names, "LS "+stickDirectionName(m.cx, step.LeftStick))
	}
	if step.RightStick != services.StickNeutral {
		names = append(names, "RS "+stickDirectionName(m.cx, step.RightStick))
	}
	if len(names) == 0 {
		return locales.ConfigMacroPause(m.cx)
	}
	return strings.Join(names, ", ")
}

// macroButtonLayout removes the analog-stick placeholders and the d-pad keys
// from the firmware's macro columns. The d-pad has its own direction control,
// and buttons begin at wire bit 8.
func macroButtonLayout(layout MacroLayout) MacroLayout {
	out := make(MacroLayout, 0, len(layout))
	for _, key := range layout {
		if key == services.ButtonL3D || key == services.ButtonR3D || isDPadKey(key) {
			continue
		}
		out = append(out, key)
	}
	return out
}

func macroSlots(state *State, caps *services.ControllerCapabilities) []int {
	slots := supportedMacroSlots(caps)
	if len(slots) == 0 {
		for slot := range state.Draft.Macros {
			slots = append(slots, slot)
		}
		sort.Ints(slots)
	}
	return slots
}

func containsInt(values []int, value int) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func (m *Model) updateMacro(slot int, change func(*services.Macro)) {
	m.UpdateDraft(func(snapshot *Snapshot) {
		macro, ok := snapshot.Macros[slot]
		if !ok {
			macro = newMacro(slot)
		}
		change(&macro)
		snapshot.Macros[slot] = macro
	})
}

func (m *Model) updateMacroStep(slot, index int, change func(*services.MacroStep)) {
	m.updateMacro(slot, func(macro *services.Macro) {
		if index >= 0 && index < len(macro.Steps) {
			change(&macro.Steps[index])
		}
	})
}
