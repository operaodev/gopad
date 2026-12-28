// Button-mapping configuration editors: Joysticks, Triggers and Button mapping,
// including curves and capture dialogs.
package ui

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"math"
	"strings"
	"time"
)

func (m *Model) sticksEditor(state *State) core.Node {
	const (
		editorID      = "config-sticks-editor"
		editorClass   = "mx-auto grid w-full max-w-4xl grid-cols-1 gap-4 md:grid-cols-2"
		columnClass   = "mx-auto flex w-full max-w-xs flex-col items-center gap-4"
		advancedClass = "md:col-span-2"
		leftPrefix    = "config-stick-left"
		rightPrefix   = "config-stick-right"
		swapID        = "config-swap-sticks"
	)
	sticks := state.Draft.Sticks
	update := func(side int, change func(*JoystickSide)) {
		m.UpdateDraft(func(snapshot *Snapshot) {
			if side == 0 {
				change(&snapshot.Sticks.Left)
			} else {
				change(&snapshot.Sticks.Right)
			}
		})
	}
	return core.View{
		TestID: editorID,
		Class:  editorClass,
		Children: []core.Node{
			m.configAnalogCard(
				locales.ConfigLeft(m.cx),
				"",
				core.View{
					Class: columnClass,
					Children: []core.Node{
						m.stickVisual(leftPrefix, sticks.Left, func(key string, value bool) {
							update(0, func(side *JoystickSide) { setStickInvert(side, key, value) })
						}),
						m.stickControls(
							leftPrefix,
							sticks.Left,
							func(center, rangeValue int) {
								update(0, func(side *JoystickSide) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve AnalogCurve) {
								update(0, func(side *JoystickSide) { side.Curve = curve })
							},
						),
					},
				},
			),
			m.configAnalogCard(
				locales.ConfigRight(m.cx),
				"",
				core.View{
					Class: columnClass,
					Children: []core.Node{
						m.stickVisual(rightPrefix, sticks.Right, func(key string, value bool) {
							update(1, func(side *JoystickSide) { setStickInvert(side, key, value) })
						}),
						m.stickControls(
							rightPrefix,
							sticks.Right,
							func(center, rangeValue int) {
								update(1, func(side *JoystickSide) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve AnalogCurve) {
								update(1, func(side *JoystickSide) { side.Curve = curve })
							},
						),
					},
				},
			),
			core.View{
				Class: advancedClass,
				Children: []core.Node{
					m.configCard(
						locales.ConfigAdvanced(m.cx),
						"",
						m.configSwitch(swapID, locales.ConfigSwapSticks(m.cx), sticks.Exchange, func(value bool) {
							m.UpdateDraft(func(snapshot *Snapshot) { snapshot.Sticks.Exchange = value })
						}),
					),
				},
			},
		},
	}
}

func setStickInvert(side *JoystickSide, key string, value bool) {
	switch key {
	case "invertx":
		side.ReverseX = value
	case "inverty":
		side.ReverseY = value
	}
}

func (m *Model) stickVisual(prefix string, side JoystickSide, onInvert func(string, bool)) core.Node {
	const (
		visualClass         = "flex w-full flex-col items-center gap-3"
		circleClass         = "relative flex size-40 items-center justify-center rounded-full border border-border bg-inset-soft"
		ringClass           = "pointer-events-none absolute inset-0"
		verticalLineClass   = "pointer-events-none absolute left-1/2 top-4 bottom-4 w-px bg-line"
		horizontalLineClass = "pointer-events-none absolute top-1/2 left-4 right-4 h-px bg-line"
		invertGridClass     = "grid w-full grid-cols-2 gap-2"
	)
	circleID := prefix + "-circle"
	ringID := prefix + "-range-ring"
	invertXID := prefix + "-invert-x"
	invertYID := prefix + "-invert-y"
	return core.View{
		Class: visualClass,
		Children: []core.Node{
			core.View{
				TestID: circleID,
				Class:  circleClass,
				OnLayout: func(core.Bounds) {
					m.cx.Post(m.StartStickTracking)
				},
				Children: []core.Node{
					core.Canvas{
						TestID: ringID,
						Class:  ringClass,
						Style: core.Style{
							PointerEvents: core.PointerEventsNone,
						},
						Draw: func(d *core.Drawing, size core.Size) {
							drawStickRange(d, size, side, m.cx.Palette())
						},
					},
					core.View{
						Class: verticalLineClass,
					},
					core.View{
						Class: horizontalLineClass,
					},
					m.stickPositionDot(prefix, strings.HasSuffix(prefix, "-left")),
				},
			},
			m.stickPositionText(prefix, strings.HasSuffix(prefix, "-left")),
			core.View{
				Class: invertGridClass,
				Children: []core.Node{
					m.configSwitch(invertXID, locales.ConfigInvertX(m.cx), side.ReverseX, func(value bool) {
						onInvert("invertx", value)
					}),
					m.configSwitch(invertYID, locales.ConfigInvertY(m.cx), side.ReverseY, func(value bool) {
						onInvert("inverty", value)
					}),
				},
			},
		},
	}
}

// drawStickRange paints the effective range as the same kind of ring KeyLinker
// shows behind the live position.
func drawStickRange(d *core.Drawing, size core.Size, side JoystickSide, palette core.Palette) {
	width, height := float32(size.Width), float32(size.Height)
	centerX, centerY := width/2, height/2
	low := float32(clampInt(int(side.Center), 0, 100)) / 100
	high := float32(100-clampInt(int(side.Range), 0, 100)) / 100
	if high < low {
		low, high = high, low
	}
	innerLimit := float32(10)
	outerLimit := min(width, height)/2 - 8
	if outerLimit <= innerLimit {
		return
	}
	inner := innerLimit + (outerLimit-innerLimit)*low
	outer := innerLimit + (outerLimit-innerLimit)*high
	if outer <= inner {
		return
	}
	d.SetStrokeColor(palette.Accent.Faded(0.22)).SetLineWidth(outer - inner)
	d.BeginPath().Arc(centerX, centerY, (inner+outer)/2, 0, math.Pi*2, false).Stroke()
}

func (m *Model) stickControls(
	prefix string,
	side JoystickSide,
	onCenterRange func(center, rangeValue int),
	onCurve func(AnalogCurve),
) core.Node {
	const controlsClass = "flex w-full flex-col gap-3"
	rangeID := prefix + "-range"
	curveID := prefix + "-curve"
	return core.View{
		Class: controlsClass,
		Children: []core.Node{
			m.configRangeSlider(
				rangeID,
				float64(clampInt(int(side.Center), 0, 100)),
				float64(100-clampInt(int(side.Range), 0, 100)),
				rawFormat,
				func(low, high float64) {
					onCenterRange(int(math.Round(low)), 100-int(math.Round(high)))
				},
			),
			m.curveGraph(curveID, side.Curve, onCurve),
		},
	}
}

func (m *Model) triggersEditor(state *State) core.Node {
	const (
		editorID      = "config-triggers-editor"
		editorClass   = "mx-auto grid w-full max-w-4xl grid-cols-1 gap-4 md:grid-cols-2"
		columnClass   = "mx-auto flex w-full max-w-xs flex-col items-center gap-4"
		advancedClass = "md:col-span-2"
		leftPrefix    = "config-trigger-left"
		rightPrefix   = "config-trigger-right"
		leftLabel     = "LT"
		rightLabel    = "RT"
		swapID        = "config-swap-triggers"
	)
	triggers := state.Draft.Triggers
	update := func(side int, change func(*TriggerSide)) {
		m.UpdateDraft(func(snapshot *Snapshot) {
			if side == 0 {
				change(&snapshot.Triggers.Left)
			} else {
				change(&snapshot.Triggers.Right)
			}
		})
	}
	return core.View{
		TestID: editorID,
		Class:  editorClass,
		Children: []core.Node{
			m.configAnalogCard(
				locales.ConfigLeft(m.cx),
				leftLabel,
				core.View{
					Class: columnClass,
					Children: []core.Node{
						m.triggerVisual(leftLabel, triggers.Left, true),
						m.triggerControls(
							leftPrefix,
							triggers.Left,
							func(center, rangeValue int) {
								update(0, func(side *TriggerSide) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve AnalogCurve) {
								update(0, func(side *TriggerSide) { side.Curve = curve })
							},
						),
					},
				},
			),
			m.configAnalogCard(
				locales.ConfigRight(m.cx),
				rightLabel,
				core.View{
					Class: columnClass,
					Children: []core.Node{
						m.triggerVisual(rightLabel, triggers.Right, false),
						m.triggerControls(
							rightPrefix,
							triggers.Right,
							func(center, rangeValue int) {
								update(1, func(side *TriggerSide) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve AnalogCurve) {
								update(1, func(side *TriggerSide) { side.Curve = curve })
							},
						),
					},
				},
			),
			core.View{
				Class: advancedClass,
				Children: []core.Node{
					m.configCard(
						locales.ConfigAdvanced(m.cx),
						"",
						m.configSwitch(swapID, locales.ConfigSwapTriggers(m.cx), triggers.Exchange, func(value bool) {
							m.UpdateDraft(func(snapshot *Snapshot) { snapshot.Triggers.Exchange = value })
						}),
					),
				},
			},
		},
	}
}

func (m *Model) triggerVisual(label string, side TriggerSide, left bool) core.Node {
	const (
		visualClass = "flex w-full flex-col items-center gap-3"
		ovalClass   = "relative flex h-40 w-24 items-end justify-center overflow-hidden rounded-full border-[10px] border-line bg-inset-soft"
		bandClass   = "absolute inset-x-0"
		fillClass   = "absolute inset-x-0 bottom-0 bg-accent-fill"
		inner       = 160
	)
	low := float64(clampInt(int(side.Center), 0, 100)) / 100
	high := float64(100-clampInt(int(side.Range), 0, 100)) / 100
	if high < low {
		low, high = high, low
	}
	bandBottom := low * inner
	bandHeight := (high - low) * inner
	fillID := label + "-live-fill"
	accent := m.cx.Palette().Accent
	return core.View{
		Class: visualClass,
		Children: []core.Node{
			core.View{
				Class: ovalClass,
				Children: []core.Node{
					core.View{
						Class: bandClass,
						Style: core.Style{
							Bottom:     core.Pt(core.Points(bandBottom)),
							Height:     core.Pt(core.Points(bandHeight)),
							Background: accent.Faded(0.22),
						},
					},
					core.View{
						TestID: fillID,
						Class:  fillClass,
						StyleFunc: func() core.Style {
							input := m.stickInput.Get()
							value := float64(analogTriggerValue(input, left))
							if !input.Connected {
								value = 0
							}
							return core.Style{
								Height: core.Pt(core.Points(value * inner)),
							}
						},
					},
				},
			},
			m.triggerPositionText(label, left),
		},
	}
}

func (m *Model) triggerPositionText(label string, left bool) core.Node {
	const (
		waitingClass = "text-center text-[10px] " + textMutedClass
		valueClass   = "text-center text-[10px] font-medium text-accent"
	)
	valueID := label + "-live-value"
	return core.Dynamic(func(*core.Scope) core.Node {
		input := m.stickInput.Get()
		if !input.Connected {
			return core.Text{
				TestID: valueID,
				Class:  waitingClass,
				ContentFunc: func() string {
					return locales.ConfigTriggerWaiting(m.cx)
				},
			}
		}
		value := analogTriggerValue(input, left)
		return core.Text{
			TestID: valueID,
			Class:  valueClass,
			ContentFunc: func() string {
				return fmt.Sprintf("%s %d%%", label, int(math.Round(float64(value)*100)))
			},
		}
	})
}

func (m *Model) triggerControls(
	prefix string,
	side TriggerSide,
	onCenterRange func(center, rangeValue int),
	onCurve func(AnalogCurve),
) core.Node {
	const controlsClass = "flex w-full flex-col gap-3"
	rangeID := prefix + "-range"
	curveID := prefix + "-curve"
	return core.View{
		Class: controlsClass,
		Children: []core.Node{
			m.configRangeSlider(
				rangeID,
				float64(clampInt(int(side.Center), 0, 100)),
				float64(100-clampInt(int(side.Range), 0, 100)),
				rawFormat,
				func(low, high float64) {
					onCenterRange(int(math.Round(low)), 100-int(math.Round(high)))
				},
			),
			m.curveGraph(curveID, side.Curve, onCurve),
		},
	}
}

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
				"",
				locales.ConfigButtonListHint(m.cx),
				list,
			),
			m.buttonCaptureDialog(),
		},
	}
}

// buttonListRow shows one physical button and the output it currently sends.
func (m *Model) buttonListRow(index int, pair ButtonMappingEntry, layout Layout, selected bool) core.Node {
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

func (m *Model) buttonCaptureList(pair ButtonMappingEntry, layout Layout) core.Node {
	const (
		titleClass = "text-lg font-semibold " + textPrimaryClass
		hintClass  = "text-sm " + textMutedClass
	)
	pick := func(key Button) {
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

func (m *Model) pickButtonOutput(key Button) {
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

func (m *Model) pollButtonCapture(previous *[gamepad.ButtonCount]bool) (Button, bool) {
	pad, ok := currentGamepad(m.cx, m.deviceName(), m.capabilities(), m.buttonGameID)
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
func (m *Model) buttonInputPressed(layout Layout, key Button) bool {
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

func buttonKeyCode(layout Layout, button gamepad.Button) (Button, bool) {
	nintendo := layout == LayoutNintendo
	switch button {
	case gamepad.ButtonSouth:
		if nintendo {
			return ButtonB, true
		}
		return ButtonA, true
	case gamepad.ButtonEast:
		if nintendo {
			return ButtonA, true
		}
		return ButtonB, true
	case gamepad.ButtonWest:
		if nintendo {
			return ButtonY, true
		}
		return ButtonX, true
	case gamepad.ButtonNorth:
		if nintendo {
			return ButtonX, true
		}
		return ButtonY, true
	case gamepad.ButtonLB:
		return ButtonL1, true
	case gamepad.ButtonRB:
		return ButtonR1, true
	case gamepad.ButtonLT:
		return ButtonL2, true
	case gamepad.ButtonRT:
		return ButtonR2, true
	case gamepad.ButtonBack:
		return ButtonMinus, true
	case gamepad.ButtonStart:
		return ButtonPlus, true
	case gamepad.ButtonLeftStick:
		return ButtonL3, true
	case gamepad.ButtonRightStick:
		return ButtonR3, true
	case gamepad.ButtonDPadUp:
		return ButtonUp, true
	case gamepad.ButtonDPadDown:
		return ButtonDown, true
	case gamepad.ButtonDPadLeft:
		return ButtonLeft, true
	case gamepad.ButtonDPadRight:
		return ButtonRight, true
	case gamepad.ButtonHome:
		return ButtonHome, true
	default:
		return "", false
	}
}

func buttonKeyLabel(layout Layout, key Button) string {
	nintendo := layout == LayoutNintendo
	switch key {
	case ButtonL1:
		if nintendo {
			return "L"
		}
		return "LB"
	case ButtonR1:
		if nintendo {
			return "R"
		}
		return "RB"
	case ButtonL2:
		if nintendo {
			return "ZL"
		}
		return "LT"
	case ButtonR2:
		if nintendo {
			return "ZR"
		}
		return "RT"
	case ButtonMinus:
		return "-"
	case ButtonPlus:
		return "+"
	default:
		return keyName(key)
	}
}

func (m *Model) buttonOutputGroup(title, prefix string, keys []Button, current Button, layout Layout, onPick func(Button)) core.Node {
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

func (m *Model) buttonOutputPalette(prefix string, keys []Button, current Button, layout Layout, onPick func(Button)) core.Node {
	children := make([]core.Node, 0, len(keys))
	for _, key := range keys {
		key := key
		children = append(children, m.buttonOutputKeyButton(prefix, key, current, layout, onPick))
	}
	return core.View{Class: "flex flex-wrap gap-2", Children: children}
}

func (m *Model) buttonOutputKeyButton(prefix string, key, current Button, layout Layout, onPick func(Button)) core.Node {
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

func buttonOutputChildren(layout Layout, key Button, changed bool) []core.Node {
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

func buttonKeyVisual(layout Layout, key Button, class string) core.Node {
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

func buttonKeyIcon(key Button) *core.SVG {
	switch key {
	case ButtonUp:
		return lucide.ArrowUp()
	case ButtonDown:
		return lucide.ArrowDown()
	case ButtonLeft:
		return lucide.ArrowLeft()
	case ButtonRight:
		return lucide.ArrowRight()
	case ButtonMinus:
		return lucide.Minus()
	case ButtonPlus:
		return lucide.Plus()
	case ButtonHome:
		return lucide.House()
	case ButtonNone:
		return lucide.Ban()
	case ButtonSensor:
		return lucide.Activity()
	}
	return ControllerSource(key)
}
