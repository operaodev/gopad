package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

func (m *appModel) sticksEditor(state *configurationState) core.Node {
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
	update := func(side int, change func(*services.StickSideSettings)) {
		m.updateConfigurationDraft(func(snapshot *configurationSnapshot) {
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
							update(0, func(side *services.StickSideSettings) { setStickInvert(side, key, value) })
						}),
						m.stickControls(
							leftPrefix,
							sticks.Left,
							func(center, rangeValue int) {
								update(0, func(side *services.StickSideSettings) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve services.AnalogCurve) {
								update(0, func(side *services.StickSideSettings) { side.Curve = curve })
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
							update(1, func(side *services.StickSideSettings) { setStickInvert(side, key, value) })
						}),
						m.stickControls(
							rightPrefix,
							sticks.Right,
							func(center, rangeValue int) {
								update(1, func(side *services.StickSideSettings) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve services.AnalogCurve) {
								update(1, func(side *services.StickSideSettings) { side.Curve = curve })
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
						m.configSwitch(swapID, locales.ConfigSwapSticks(m.cx), sticks.Swap, func(value bool) {
							m.updateConfigurationDraft(func(snapshot *configurationSnapshot) { snapshot.Sticks.Swap = value })
						}),
					),
				},
			},
		},
	}
}

func setStickInvert(side *services.StickSideSettings, key string, value bool) {
	switch key {
	case "invertx":
		side.InvertX = value
	case "inverty":
		side.InvertY = value
	}
}

func (m *appModel) stickVisual(prefix string, side services.StickSideSettings, onInvert func(string, bool)) core.Node {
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
					m.cx.Post(m.startStickTracking)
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
					m.configSwitch(invertXID, locales.ConfigInvertX(m.cx), side.InvertX, func(value bool) {
						onInvert("invertx", value)
					}),
					m.configSwitch(invertYID, locales.ConfigInvertY(m.cx), side.InvertY, func(value bool) {
						onInvert("inverty", value)
					}),
				},
			},
		},
	}
}

// drawStickRange paints the effective range as the same kind of ring KeyLinker
// shows behind the live position.
func drawStickRange(d *core.Drawing, size core.Size, side services.StickSideSettings, palette core.Palette) {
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

func (m *appModel) stickControls(
	prefix string,
	side services.StickSideSettings,
	onCenterRange func(center, rangeValue int),
	onCurve func(services.AnalogCurve),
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

func (m *appModel) triggersEditor(state *configurationState) core.Node {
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
	update := func(side int, change func(*services.TriggerSideSettings)) {
		m.updateConfigurationDraft(func(snapshot *configurationSnapshot) {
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
								update(0, func(side *services.TriggerSideSettings) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve services.AnalogCurve) {
								update(0, func(side *services.TriggerSideSettings) { side.Curve = curve })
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
								update(1, func(side *services.TriggerSideSettings) {
									side.Center = byte(clampInt(center, 0, 100))
									side.Range = byte(clampInt(rangeValue, 0, 100))
								})
							},
							func(curve services.AnalogCurve) {
								update(1, func(side *services.TriggerSideSettings) { side.Curve = curve })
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
						m.configSwitch(swapID, locales.ConfigSwapTriggers(m.cx), triggers.Swap, func(value bool) {
							m.updateConfigurationDraft(func(snapshot *configurationSnapshot) { snapshot.Triggers.Swap = value })
						}),
					),
				},
			},
		},
	}
}

func (m *appModel) triggerVisual(label string, side services.TriggerSideSettings, left bool) core.Node {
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

func (m *appModel) triggerPositionText(label string, left bool) core.Node {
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

func (m *appModel) triggerControls(
	prefix string,
	side services.TriggerSideSettings,
	onCenterRange func(center, rangeValue int),
	onCurve func(services.AnalogCurve),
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

const (
	curveGraphWidth   = 230
	curveGraphHeight  = 180
	curveGraphPadding = 14
	curveGridSteps    = 4
)

func (m *appModel) curvePresetOptions(prefix string) []ui.Option[services.AnalogCurvePreset] {
	return []ui.Option[services.AnalogCurvePreset]{
		{
			Value:  services.AnalogCurvePresetDefault,
			Label:  locales.ConfigCurveDefault(m.cx),
			TestID: prefix + "-preset-default",
		},
		{
			Value:  services.AnalogCurvePresetQuick,
			Label:  locales.ConfigCurveQuick(m.cx),
			TestID: prefix + "-preset-quick",
		},
		{
			Value:  services.AnalogCurvePresetSlow,
			Label:  locales.ConfigCurveSlow(m.cx),
			TestID: prefix + "-preset-slow",
		},
		{
			Value:  services.AnalogCurvePresetSmooth,
			Label:  locales.ConfigCurveSmooth(m.cx),
			TestID: prefix + "-preset-smooth",
		},
		{
			Value:  services.AnalogCurvePresetFine,
			Label:  locales.ConfigCurveFine(m.cx),
			TestID: prefix + "-preset-fine",
		},
		{
			Value:  services.AnalogCurvePresetCustom,
			Label:  locales.ConfigCurveCustom(m.cx),
			TestID: prefix + "-preset-custom",
		},
	}
}

func (m *appModel) curveGraph(prefix string, curve services.AnalogCurve, onChange func(services.AnalogCurve)) core.Node {
	const (
		rootClass   = "flex w-full flex-col items-center gap-2"
		graphClass  = "relative self-center rounded-lg border border-line bg-inset-soft"
		canvasClass = "h-full w-full"
	)
	graphID := prefix
	selectID := prefix + "-preset"
	selectLabel := locales.ConfigCurve(m.cx)

	values := core.NewSignal(m.cx, curve)
	dragging := core.NewSignal(m.cx, -1)
	drag := -1

	selectNode := ui.Select[services.AnalogCurvePreset]{
		TestID:  selectID,
		Label:   selectLabel,
		Options: m.curvePresetOptions(prefix),
		Value: func() services.AnalogCurvePreset {
			return values.Get().PresetOf()
		},
		OnChange: func(preset services.AnalogCurvePreset) {
			next, ok := preset.Preset()
			if !ok || next == values.Get() {
				return
			}
			values.Set(next)
			onChange(next)
		},
		Style: core.Style{
			Width:     core.Pt(curveGraphWidth),
			AlignSelf: core.AlignCenter,
		},
	}

	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				TestID: graphID,
				Class:  graphClass,
				Style: core.Style{
					Width:  core.Pt(curveGraphWidth),
					Height: core.Pt(curveGraphHeight),
				},
				PanActivation: core.PanActivation{
					ActiveOffsetX: 1,
					ActiveOffsetY: 1,
				},
				OnPan: func(event core.PanEvent) {
					switch event.Phase {
					case core.GestureBegan:
						nodes := curveNodes(values.Get(), curveGraphWidth, curveGraphHeight)
						drag = nearestCurveNode(event.Position, nodes)
						if drag >= 0 {
							dragging.Set(drag)
						}
					case core.GestureChanged:
						if drag < 0 {
							return
						}
						point := curvePointAt(event.Position, curveGraphWidth, curveGraphHeight)
						values.Set(moveCurve(values.Get(), drag, point))
					case core.GestureEnded:
						if drag < 0 {
							return
						}
						point := curvePointAt(event.Position, curveGraphWidth, curveGraphHeight)
						next := moveCurve(values.Get(), drag, point)
						values.Set(next)
						onChange(next)
						dragging.Set(-1)
						drag = -1
					case core.GestureCancelled:
						dragging.Set(-1)
						drag = -1
					}
				},
				Children: []core.Node{
					core.Canvas{
						Class: canvasClass,
						Style: core.Style{
							PointerEvents: core.PointerEventsNone,
						},
						LabelFunc: func() string {
							return locales.ConfigCurve(m.cx)
						},
						Draw: func(d *core.Drawing, size core.Size) {
							drawCurveGraph(d, size, values.Get(), dragging.Get(), m.cx.Palette())
						},
					},
				},
			},
			selectNode,
		},
	}
}

type curveNode struct {
	x float32
	y float32
}

func curveNodes(curve services.AnalogCurve, width, height float32) [4]curveNode {
	pad := float32(curveGraphPadding)
	innerWidth, innerHeight := width-2*pad, height-2*pad
	pointX := func(value byte) float32 {
		return pad + innerWidth*float32(value)/255
	}
	pointY := func(value byte) float32 {
		return height - pad - innerHeight*float32(value)/255
	}
	first, second := curve.Points()
	return [4]curveNode{
		{x: pad, y: height - pad},
		{x: pointX(first.X), y: pointY(first.Y)},
		{x: pointX(second.X), y: pointY(second.Y)},
		{x: width - pad, y: pad},
	}
}

func nearestCurveNode(at core.Point, nodes [4]curveNode) int {
	best := -1
	bestDistance := float32(0)
	for _, index := range [...]int{1, 2} {
		dx := nodes[index].x - float32(at.X)
		dy := nodes[index].y - float32(at.Y)
		distance := dx*dx + dy*dy
		if best < 0 || distance < bestDistance {
			best, bestDistance = index, distance
		}
	}
	return best
}

// curvePointAt turns a pointer position into the normalized 0..255 point
// KeyLinker stores on the controller.
func curvePointAt(at core.Point, width, height float32) services.AnalogCurvePoint {
	pad := float32(curveGraphPadding)
	innerWidth, innerHeight := width-2*pad, height-2*pad
	x := (float32(at.X) - pad) / innerWidth * 255
	y := (1 - (float32(at.Y)-pad)/innerHeight) * 255
	return services.AnalogCurvePoint{
		X: byte(clampInt(int(math.Round(float64(x))), 0, 255)),
		Y: byte(clampInt(int(math.Round(float64(y))), 0, 255)),
	}
}

// moveCurve updates the control point the user grabbed, keeping both points
// ordered as the firmware expects.
func moveCurve(curve services.AnalogCurve, index int, point services.AnalogCurvePoint) services.AnalogCurve {
	if index == 1 {
		return curve.WithFirst(point)
	}
	return curve.WithSecond(point)
}

func drawCurveGraph(d *core.Drawing, size core.Size, curve services.AnalogCurve, active int, palette core.Palette) {
	width, height := float32(size.Width), float32(size.Height)
	pad := float32(curveGraphPadding)
	innerWidth, innerHeight := width-2*pad, height-2*pad
	gridColor := palette.TextMuted.Faded(0.14)
	accent := palette.Accent

	d.SetLineWidth(1)
	for i := 0; i <= curveGridSteps; i++ {
		x := pad + innerWidth*float32(i)/curveGridSteps
		y := pad + innerHeight*float32(i)/curveGridSteps
		d.SetStrokeColor(gridColor).BeginPath().MoveTo(x, pad).LineTo(x, height-pad).Stroke()
		d.SetStrokeColor(gridColor).BeginPath().MoveTo(pad, y).LineTo(width-pad, y).Stroke()
	}

	nodes := curveNodes(curve, width, height)
	d.SetStrokeColor(accent).SetLineWidth(2.5).BeginPath().MoveTo(nodes[0].x, nodes[0].y)
	for _, node := range nodes[1:] {
		d.LineTo(node.x, node.y)
	}
	d.Stroke()

	for i, node := range nodes {
		if i != 1 && i != 2 {
			d.SetFillColor(palette.TextMuted.Faded(0.5))
			d.BeginPath().Arc(node.x, node.y, 2.5, 0, math.Pi*2, false).Fill()
			continue
		}
		if i == active {
			d.SetFillColor(accent)
			d.SetStrokeColor(palette.Surface).SetLineWidth(3)
			d.BeginPath().Arc(node.x, node.y, 7, 0, math.Pi*2, false).Fill().Stroke()
			continue
		}
		d.SetFillColor(palette.Surface).SetStrokeColor(accent).SetLineWidth(2)
		d.BeginPath().Arc(node.x, node.y, 5, 0, math.Pi*2, false).Fill().Stroke()
	}
}

func rawFormat(value float64) string {
	return strconv.FormatFloat(value, 'f', 0, 64)
}

func clampInt(value, low, high int) int {
	return min(max(value, low), high)
}
