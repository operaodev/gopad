package configuration

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/operaodev/gopad/locales"
)

// stickInputState is the live position of both controller sticks, triggers and
// buttons.
type stickInputState struct {
	Connected    bool
	LeftX        float32
	LeftY        float32
	RightX       float32
	RightY       float32
	LeftTrigger  float32
	RightTrigger float32
	Buttons      [gamepad.ButtonCount]bool
}

// liveInputScreen reports whether the open section shows live controller input.
func (m *Model) liveInputScreen() bool {
	switch m.section() {
	case SectionSticks, SectionButtons, SectionTriggers, SectionMotors:
		return true
	default:
		return false
	}
}

func (m *Model) StartStickTracking() {
	if m.stickStop != nil || !m.liveInputScreen() {
		return
	}
	epoch := m.stickEpoch
	var frame func(time.Time)
	frame = func(time.Time) {
		if epoch != m.stickEpoch || !m.liveInputScreen() {
			if epoch == m.stickEpoch {
				m.stickStop = nil
			}
			return
		}
		m.pollStickInput()
		m.stickStop = m.cx.RequestAnimationFrame(frame)
	}
	m.stickStop = m.cx.RequestAnimationFrame(frame)
}

func (m *Model) StopStickTracking() {
	m.stickEpoch++
	if m.stickStop != nil {
		m.stickStop()
		m.stickStop = nil
	}
	m.stickGameID = -1
	m.stickInput.Set(stickInputState{})
}

func (m *Model) pollStickInput() {
	pad, ok := m.input.Pad(m.cx, m.deviceName(), m.stickGameID)
	if !ok {
		m.stickGameID = -1
		m.stickInput.Set(stickInputState{})
		return
	}
	m.stickGameID = pad.ID
	var pressed [gamepad.ButtonCount]bool
	for index := range pressed {
		pressed[index] = pad.Buttons[gamepad.Button(index)] >= 0.5
	}
	m.stickInput.Set(stickInputState{
		Connected:    true,
		LeftX:        pad.Axes[gamepad.AxisLeftX],
		LeftY:        pad.Axes[gamepad.AxisLeftY],
		RightX:       pad.Axes[gamepad.AxisRightX],
		RightY:       pad.Axes[gamepad.AxisRightY],
		LeftTrigger:  pad.Buttons[gamepad.ButtonLT],
		RightTrigger: pad.Buttons[gamepad.ButtonRT],
		Buttons:      pressed,
	})
}

func analogTriggerValue(input stickInputState, left bool) float32 {
	if left {
		return input.LeftTrigger
	}
	return input.RightTrigger
}

func (m *Model) stickPositionDot(prefix string, left bool) core.Node {
	return core.Canvas{
		TestID: prefix + "-tracker",
		Label:  locales.ConfigStickLive(m.cx),
		Style: core.Style{
			Position:      core.Absolute,
			Left:          core.Pt(0),
			Top:           core.Pt(0),
			Right:         core.Pt(0),
			Bottom:        core.Pt(0),
			PointerEvents: core.PointerEventsNone,
		},
		Draw: func(d *core.Drawing, size core.Size) {
			input := m.stickInput.Get()
			x, y := input.RightX, input.RightY
			if left {
				x, y = input.LeftX, input.LeftY
			}
			width := float32(size.Width)
			height := float32(size.Height)
			cx := width/2 + x*width*0.38
			cy := height/2 + y*height*0.38
			palette := m.cx.Palette()
			accent, ok := palette.Colors["accent-fill"]
			if !ok {
				accent = palette.Accent
			}
			if !input.Connected {
				accent = accent.Faded(0.35)
			}
			d.SetAlpha(0.22).SetFillColor(accent).BeginPath().Arc(cx, cy, 10, 0, math.Pi*2, false).Fill().SetAlpha(1)
			d.SetFillColor(accent).SetStrokeColor(stickDotRimColor).SetLineWidth(2).BeginPath().Arc(cx, cy, 6, 0, math.Pi*2, false).Fill().Stroke()
		},
	}
}

func (m *Model) stickPositionText(prefix string, left bool) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		input := m.stickInput.Get()
		if !input.Connected {
			return core.Text{TestID: prefix + "-live-value", Class: "text-center text-[10px] " + textMutedClass,
				ContentFunc: func() string { return locales.ConfigStickWaiting(m.cx) }}
		}
		x, y := input.RightX, input.RightY
		if left {
			x, y = input.LeftX, input.LeftY
		}
		return core.Text{TestID: prefix + "-live-value", Class: "text-center text-[10px] font-medium text-accent",
			ContentFunc: func() string { return fmt.Sprintf("X %+.2f   Y %+.2f", x, y) }}
	})
}
