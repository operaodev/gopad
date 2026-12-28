// Horizontal slider wrapper over base.Slider with an explicit drag-end
// callback, so editors commit to model state only once the gesture ends.
package ui

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"
)

type benchSliderProps struct {
	testID       string
	label        string
	lowLabel     string
	highLabel    string
	value        func() float64
	high         func() float64
	min          float64
	max          float64
	step         float64
	valueText    func(float64) string
	onChange     func(float64)
	onHighChange func(float64)
	// onEnd receives the final values once the drag or key press ends.
	onEnd func(low, high float64)
}

type benchSliderNode struct {
	props benchSliderProps
}

func benchSlider(props benchSliderProps) core.Node {
	return benchSliderNode{props: props}
}

// Render implements core.Node.
func (n benchSliderNode) Render(cx *core.Scope) core.Node {
	p := n.props
	ranged := p.high != nil
	read := func(fn func() float64) float64 {
		if fn == nil {
			return p.min
		}
		return fn()
	}
	value := func() base.SliderValue {
		if ranged {
			return base.RangeValue(read(p.value), read(p.high))
		}
		return base.SingleValue(read(p.value))
	}
	change := func(v base.SliderValue) {
		now := core.Untracked(cx, value)
		switch {
		case !ranged:
			if p.onChange != nil {
				p.onChange(v.End)
			}
		case v.Start != now.Start:
			if p.onChange != nil {
				p.onChange(v.Start)
			}
		case v.End != now.End:
			if p.onHighChange != nil {
				p.onHighChange(v.End)
			}
		}
	}
	end := func(v base.SliderValue) {
		if p.onEnd == nil {
			return
		}
		if ranged {
			p.onEnd(v.Start, v.End)
			return
		}
		p.onEnd(v.End, v.End)
	}
	const (
		knobW = core.Points(20)
		knobH = core.Points(16)
		railH = core.Points(4)
	)
	label := p.label
	startLabel := ""
	if ranged {
		label = p.label + " " + p.highLabel
		startLabel = p.label + " " + p.lowLabel
	}
	thumbTestID := p.testID + "-thumb"
	startThumbTestID := ""
	if ranged {
		thumbTestID = p.testID + "-high"
		startThumbTestID = p.testID + "-low"
	}
	box := core.Style{MinWidth: core.Pt(80), Width: core.Pct(100)}
	rail := core.Style{
		Height:       core.Pt(railH),
		Margin:       core.Edges{Top: (knobH - railH) / 2, Left: knobW / 2, Right: knobW / 2},
		CornerRadius: railH / 2,
		Background:   nsui.ColorLine,
	}
	step := p.step
	if step < 0 || math.IsNaN(step) {
		step = 0
	}
	return base.Slider{
		Value:            value,
		OnChange:         change,
		OnChangeEnd:      end,
		Min:              func() float64 { return p.min },
		Max:              func() float64 { return p.max },
		Step:             func() float64 { return step },
		Label:            label,
		StartLabel:       startLabel,
		ValueText:        p.valueText,
		TestID:           p.testID,
		ThumbTestID:      thumbTestID,
		StartThumbTestID: startThumbTestID,
		Style:            box.Merge(core.Style{Disabled: nsui.Dimmed()}),
		TrackStyle:       core.Style{Height: core.Pct(100)},
		IndicatorStyle:   rail,
		RangeStyle: core.Style{
			CornerRadius: railH / 2,
			Background:   nsui.ColorAccentFill,
		},
		ThumbStyle: core.Style{
			Width:        core.Pt(knobW),
			Height:       core.Pt(knobH),
			CornerRadius: knobH / 2,
			Background:   nsui.ColorKnob,
			BorderWidth:  1,
			BorderColor:  core.ColorBorder,
			FocusVisible: nsui.FocusRing(2),
			Active: &core.Style{
				Transform: core.Transform{Scale: 1.25, TranslateXPercent: -50, TranslateYPercent: -50},
			},
		},
	}
}
