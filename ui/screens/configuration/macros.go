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
		macro = newMacro(selected, state.Draft.Layout)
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
						add,
					},
				},
				stepList,
			),
			m.macroStepDialog(),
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
	)
	hasButtons := len(step.Buttons) > 0
	open := state.EditingMacroStep == index
	class := rowClass + rowIdle
	if open {
		class = rowClass + rowSelected
	}
	if !hasButtons && !open {
		class += " opacity-65"
	}
	number := numberClass + numberIdle
	if open || hasButtons {
		number = numberClass + numberActive
	}
	summary := make([]core.Node, 0, len(step.Buttons)+1)
	if !hasButtons {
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
	}
	summary = append(summary, core.Text{
		Class: "font-medium",
		ContentFunc: func() string {
			return locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Duration/time.Millisecond)) +
				" · +" + locales.ConfigMs(m.cx, fmt.Sprintf("%d", step.Pause/time.Millisecond))
		},
	})
	return base.Button{
		TestID: fmt.Sprintf("config-macro-step-%d", index),
		Class:  class,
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
		PopupClass: popupClass,
		TestID:     "config-macro-step-dialog",
		Label:      locales.ConfigMacroEditStep(m.cx),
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
				layout := macroButtonLayout(macro.Layout)
				if len(layout) == 0 {
					layout = macroButtonLayout(state.Draft.Layout)
				}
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
					Min:    20,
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
											return m.configIconButton(fmt.Sprintf("config-macro-step-%d-delete", index), locales.ConfigMacroDelete(m.cx), lucide.X(), func() {
												m.deleteMacroStep(slot, index)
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

func (m *Model) macroKeyPalette(index int, layout services.MacroLayout, step services.MacroStep) core.Node {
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
			TestID: fmt.Sprintf("config-macro-step-%d-key-%d", index, uint16(key)),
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

func (m *Model) duplicateMacroStep(slot, index int) {
	m.Update(func(state *State) {
		macro := state.Draft.Macros[slot]
		if len(macro.Steps) >= 16 || index < 0 || index >= len(macro.Steps) {
			return
		}
		source := macro.Steps[index]
		copyStep := services.MacroStep{
			Duration: source.Duration,
			Pause:    source.Pause,
			Buttons:  append([]services.KeyCode(nil), source.Buttons...),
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
			return
		}
		macro.Steps = append(macro.Steps[:index], macro.Steps[index+1:]...)
		state.Draft.Macros[slot] = macro
		if state.SelectedMacroStep >= len(macro.Steps) {
			state.SelectedMacroStep = len(macro.Steps) - 1
		}
		state.EditingMacroStep = state.SelectedMacroStep
	})
}

func (m *Model) closeMacroStep() {
	m.Update(func(state *State) {
		state.EditingMacroStep = -1
	})
}

func (m *Model) macroStepSummary(step services.MacroStep) string {
	if len(step.Buttons) == 0 {
		return locales.ConfigMacroPause(m.cx)
	}
	names := make([]string, 0, len(step.Buttons))
	for _, key := range step.Buttons {
		names = append(names, keyName(key))
	}
	return strings.Join(names, ", ")
}

// macroButtonLayout removes the two analog-stick placeholders from the
// firmware's macro columns; buttons begin at wire bit 8.
func macroButtonLayout(layout services.MacroLayout) services.MacroLayout {
	out := make(services.MacroLayout, 0, len(layout))
	for _, key := range layout {
		if key == services.KeyL3D || key == services.KeyR3D {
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
			macro = newMacro(slot, snapshot.Layout)
		}
		change(&macro)
		if len(macro.Layout) == 0 {
			macro.Layout = append(services.MacroLayout(nil), snapshot.Layout...)
		}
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
