package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	configui "github.com/operaodev/gopad/ui/screens/configuration"
)

// controllerLayout is the physical button-label family drawn by the preview.
type controllerLayout = configui.Layout

const (
	controllerLayoutXbox     = configui.LayoutXbox
	controllerLayoutNintendo = configui.LayoutNintendo
)

// controllerPreviewState is one frame of the connected controller's live state.
type controllerPreviewState struct {
	Connected bool
	Family    gamepad.Family
	Name      string
	VendorID  uint16
	ProductID uint16
	Buttons   [gamepad.ButtonCount]float32
	Axes      [gamepad.AxisCount]float32
	// Gyro holds the rotation in degrees per second around X, Y and Z, with x
	// right, y up and z toward the player.
	Gyro [3]float32
}

func (m *appModel) startControllerPreview() {
	if m.controllerStop != nil || m.currentScreen() != screenGamepad || !hasDevice(m.connected.Get()) {
		return
	}
	epoch := m.controllerEpoch
	var frame func(time.Time)
	frame = func(time.Time) {
		if epoch != m.controllerEpoch || m.currentScreen() != screenGamepad || !hasDevice(m.connected.Get()) {
			if epoch == m.controllerEpoch {
				m.controllerStop = nil
			}
			return
		}
		m.pollControllerPreview()
		m.controllerStop = m.cx.RequestAnimationFrame(frame)
	}
	m.controllerStop = m.cx.RequestAnimationFrame(frame)
}

func (m *appModel) stopControllerPreview() {
	m.controllerEpoch++
	if m.controllerStop != nil {
		m.controllerStop()
		m.controllerStop = nil
	}
	m.controllerGameID = -1
	m.controllerInput.Set(controllerPreviewState{})
}

func (m *appModel) pollControllerPreview() {
	if !hasDevice(m.connected.Get()) {
		m.controllerGameID = -1
		m.controllerInput.Set(controllerPreviewState{})
		return
	}
	pad, ok := m.input.Pad(m.cx, deviceName(m.connected.Get()), m.controllerGameID)
	if !ok {
		m.controllerGameID = -1
		m.controllerInput.Set(controllerPreviewState{})
		return
	}
	m.controllerGameID = pad.ID
	motion, _ := m.input.Motion()
	m.controllerInput.Set(controllerPreviewState{
		Connected: true,
		Family:    pad.Family,
		Name:      pad.Name,
		VendorID:  pad.VendorID,
		ProductID: pad.ProductID,
		Buttons:   pad.Buttons,
		Axes:      pad.Axes,
		Gyro:      [3]float32{motion.GyroX, motion.GyroY, motion.GyroZ},
	})
}

// controllerCapabilities returns the last read capabilities, or an empty set.
func (m *appModel) controllerCapabilities() *services.ControllerCapabilities {
	caps := m.capabilities.Get()
	if caps == nil {
		return &services.ControllerCapabilities{}
	}
	return caps
}

func (m *appModel) displayControllerLayout() configui.Layout {
	return m.detectedControllerLayout(m.controllerInput.Get())
}

// detectedControllerLayout collects every identity signal available and lets
// explicit Nintendo evidence win over the Xbox family that Windows reports for
// every XInput device. There is no persisted manual override.
func (m *appModel) detectedControllerLayout(state controllerPreviewState) controllerLayout {
	nintendo, xbox := false, false
	observe := func(family gamepad.Family) {
		switch family {
		case gamepad.FamilyNintendo:
			nintendo = true
		case gamepad.FamilyXbox:
			xbox = true
		}
	}

	observe(state.Family)
	if state.Connected {
		observe(gamepad.DetectFamily(state.VendorID, state.ProductID, state.Name))
	}
	if caps := m.capabilities.Get(); caps != nil {
		observe(gamepad.DetectFamily(parseControllerHexID(caps.VID), parseControllerHexID(caps.PID), ""))
	}
	// The Bluetooth name is the only Nintendo hint for controllers that the OS
	// does not expose as a gamepad, such as a Switch Pro over BLE.
	connectedName := deviceName(m.connected.Get())
	observe(gamepad.DetectFamily(0, 0, connectedName))
	if !state.Connected && gamepad.DetectFamily(0, 0, connectedName) != gamepad.FamilyXbox {
		observe(m.input.Family())
	}

	if nintendo {
		return controllerLayoutNintendo
	}
	if xbox {
		return controllerLayoutXbox
	}
	return controllerLayoutXbox
}

func parseControllerHexID(value string) uint16 {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.TrimPrefix(value, "0x")
	parsed, err := strconv.ParseUint(value, 16, 16)
	if err != nil {
		return 0
	}
	return uint16(parsed)
}

func (m *appModel) controllerPreviewCard() core.Node {
	return core.View{
		TestID: "controller-preview-card",
		Class:  cardClass + " flex flex-col gap-3 p-4",
		Children: []core.Node{
			core.View{Class: "flex min-w-0 flex-col gap-0.5", Children: []core.Node{
				core.Text{
					Class:       sectionTitleClass,
					ContentFunc: func() string { return locales.ControllerPreviewTitle(m.cx) },
				},
				core.Text{
					TestID: "controller-preview-layout",
					Class:  "text-sm font-medium text-accent",
					ContentFunc: func() string {
						if m.detectedControllerLayout(m.controllerInput.Get()) == controllerLayoutNintendo {
							return locales.ControllerPreviewNintendo(m.cx)
						}
						return locales.ControllerPreviewXbox(m.cx)
					},
				},
			}},
			core.Canvas{
				TestID: "controller-preview",
				Class:  "w-full",
				StyleFunc: func() core.Style {
					if m.sidebarNarrow() {
						return core.Style{Height: core.Pt(220), PointerEvents: core.PointerEventsNone}
					}
					return core.Style{Height: core.Pt(380), PointerEvents: core.PointerEventsNone}
				},
				LabelFunc: func() string { return m.controllerPreviewSummary() },
				Draw: func(d *core.Drawing, size core.Size) {
					state := m.controllerInput.Get()
					drawControllerPreview(d, size, state, m.detectedControllerLayout(state), m.controllerPreviewPalette())
				},
			},
			core.View{Class: "grid grid-cols-1 gap-2 sm:grid-cols-2", Children: []core.Node{
				m.controllerPreviewValueRow("controller-preview-left-trigger", locales.ControllerPreviewLeftTrigger(m.cx), func() string {
					return controllerTriggerValue(m.controllerInput.Get().Buttons[gamepad.ButtonLT])
				}),
				m.controllerPreviewValueRow("controller-preview-right-trigger", locales.ControllerPreviewRightTrigger(m.cx), func() string {
					return controllerTriggerValue(m.controllerInput.Get().Buttons[gamepad.ButtonRT])
				}),
				m.controllerPreviewValueRow("controller-preview-left-stick", locales.ControllerPreviewLeftStick(m.cx), func() string {
					return controllerStickValue(m.controllerInput.Get().Axes[gamepad.AxisLeftX], m.controllerInput.Get().Axes[gamepad.AxisLeftY])
				}),
				m.controllerPreviewValueRow("controller-preview-right-stick", locales.ControllerPreviewRightStick(m.cx), func() string {
					return controllerStickValue(m.controllerInput.Get().Axes[gamepad.AxisRightX], m.controllerInput.Get().Axes[gamepad.AxisRightY])
				}),
			}},
			core.Show{
				When: func() bool {
					return m.detectedControllerLayout(m.controllerInput.Get()) == controllerLayoutNintendo
				},
				Then: func(*core.Scope) core.Node {
					return base.Collapsible{
						TestID: "controller-preview-gyro-details",
						Open:   m.gyroOpen.Get,
						Children: []core.Node{
							m.controllerGyroToggle(),
						},
						Content: core.View{
							TestID: "controller-preview-gyro",
							Class:  "flex w-full flex-col gap-2 pt-1",
							Children: []core.Node{
								m.controllerGyroRow("x", "X", lucide.MoveHorizontal(), 0),
								m.controllerGyroRow("y", "Y", lucide.MoveVertical(), 1),
								m.controllerGyroRow("z", "Z", lucide.Rotate3d(), 2),
							},
						},
					}
				},
			},
		},
	}
}

func (m *appModel) controllerGyroToggle() core.Node {
	return base.Button{
		TestID:    "controller-gyro-toggle",
		Class:     "flex w-full items-center justify-between gap-2 px-1 py-1 text-left " + hoverTextPrimary,
		LabelFunc: func() string { return locales.ControllerPreviewGyro(m.cx) },
		Expanded:  m.gyroOpen.Get,
		OnPress: func(core.PressEvent) {
			m.gyroOpen.Set(!m.gyroOpen.Get())
		},
		Children: []core.Node{
			core.Text{
				Class:       sectionLabelClass,
				ContentFunc: func() string { return locales.ControllerPreviewGyro(m.cx) },
			},
			core.Icon{
				Class: "size-4 shrink-0 " + textMutedClass,
				SVGFunc: func() *core.SVG {
					if m.gyroOpen.Get() {
						return lucide.ChevronDown()
					}
					return lucide.ChevronRight()
				},
			},
		},
	}
}

func (m *appModel) controllerGyroRow(axis, label string, icon *core.SVG, index int) core.Node {
	return core.View{Class: "flex items-center gap-3", Children: []core.Node{
		core.Icon{Class: "size-4 shrink-0 " + textMutedClass, SVG: icon},
		core.Text{Class: "w-3 shrink-0 text-xs font-semibold " + textMutedClass, Content: label},
		core.Canvas{
			TestID: "controller-gyro-" + axis,
			Class:  "h-3 flex-1",
			Draw: func(d *core.Drawing, size core.Size) {
				value := m.controllerInput.Get().Gyro[index]
				width, height := float32(size.Width), float32(size.Height)
				centerY := height / 2
				palette := m.cx.Palette()
				track := palette.TextMuted.Faded(0.28)
				accent := palette.Accent
				if fill, ok := palette.Colors["accent-fill"]; ok {
					accent = fill
				}
				d.SetFillColor(track).BeginPath().RoundRect(0, centerY-1.5, width, 3, 1.5).Fill()
				d.SetFillColor(palette.TextMuted.Faded(0.65)).FillRect(width/2-0.5, centerY-5, 1, 10)
				offset := clampControllerMotion(value / 400)
				x := width/2 + offset*(width/2-8)
				d.SetFillColor(accent).BeginPath().Arc(x, centerY, 4, 0, math.Pi*2, false).Fill()
			},
		},
		core.Text{
			TestID: "controller-gyro-" + axis + "-value",
			Class:  "w-16 shrink-0 text-right text-xs tabular-nums " + textMutedClass,
			ContentFunc: func() string {
				return controllerGyroValue(m.controllerInput.Get().Gyro[index])
			},
		},
	}}
}

func controllerGyroValue(value float32) string {
	if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) || math.Abs(float64(value)) < 0.05 {
		value = 0
	}
	return fmt.Sprintf("%.1f°/S", value)
}

func (m *appModel) controllerPreviewSummary() string {
	state := m.controllerInput.Get()
	if !state.Connected {
		return locales.ControllerPreviewWaiting(m.cx)
	}
	layout := m.detectedControllerLayout(state)
	var pressed []string
	add := func(value float32, label string) {
		if value >= 0.5 {
			pressed = append(pressed, label)
		}
	}
	add(state.Buttons[gamepad.ButtonSouth], controllerFaceLabel(layout, gamepad.ButtonSouth))
	add(state.Buttons[gamepad.ButtonEast], controllerFaceLabel(layout, gamepad.ButtonEast))
	add(state.Buttons[gamepad.ButtonWest], controllerFaceLabel(layout, gamepad.ButtonWest))
	add(state.Buttons[gamepad.ButtonNorth], controllerFaceLabel(layout, gamepad.ButtonNorth))
	add(state.Buttons[gamepad.ButtonLB], controllerShoulderLabel(layout, true))
	add(state.Buttons[gamepad.ButtonRB], controllerShoulderLabel(layout, false))
	if state.Buttons[gamepad.ButtonLT] > 0.05 {
		pressed = append(pressed, controllerTriggerLabel(layout, true))
	}
	if state.Buttons[gamepad.ButtonRT] > 0.05 {
		pressed = append(pressed, controllerTriggerLabel(layout, false))
	}
	add(state.Buttons[gamepad.ButtonBack], controllerBackLabel(layout))
	add(state.Buttons[gamepad.ButtonStart], controllerStartLabel(layout))
	add(state.Buttons[gamepad.ButtonLeftStick], "L3")
	add(state.Buttons[gamepad.ButtonRightStick], "R3")
	add(state.Buttons[gamepad.ButtonHome], controllerHomeLabel(layout))
	add(state.Buttons[gamepad.ButtonDPadUp], "↑")
	add(state.Buttons[gamepad.ButtonDPadDown], "↓")
	add(state.Buttons[gamepad.ButtonDPadLeft], "←")
	add(state.Buttons[gamepad.ButtonDPadRight], "→")
	if len(pressed) == 0 {
		pressed = append(pressed, locales.ControllerPreviewIdle(m.cx))
	}
	return strings.Join(pressed, " · ")
}

func (m *appModel) controllerPreviewValueRow(testID, label string, value func() string) core.Node {
	return core.View{
		TestID: testID,
		Class:  "flex items-center justify-between gap-3 rounded-lg border border-line bg-live-surface px-3 py-2",
		Children: []core.Node{
			core.Text{
				Class:       bodyTextClass,
				ContentFunc: func() string { return label },
			},
			core.Text{
				TestID:      testID + "-value",
				Class:       "text-sm font-semibold text-text-muted",
				ContentFunc: value,
			},
		},
	}
}

func controllerTriggerValue(value float32) string {
	return fmt.Sprintf("%d", int(math.Round(float64(clampControllerValue(value))*255)))
}

func controllerStickValue(x, y float32) string {
	return fmt.Sprintf("%d, %d",
		int(math.Round(float64(clampControllerAxis(x))*32767)),
		int(math.Round(float64(clampControllerAxis(y))*32767)),
	)
}

func controllerFaceLabel(layout controllerLayout, button gamepad.Button) string {
	if layout == controllerLayoutNintendo {
		switch button {
		case gamepad.ButtonSouth:
			return "B"
		case gamepad.ButtonEast:
			return "A"
		case gamepad.ButtonWest:
			return "Y"
		case gamepad.ButtonNorth:
			return "X"
		}
		return ""
	}
	switch button {
	case gamepad.ButtonSouth:
		return "A"
	case gamepad.ButtonEast:
		return "B"
	case gamepad.ButtonWest:
		return "X"
	case gamepad.ButtonNorth:
		return "Y"
	}
	return ""
}

func controllerShoulderLabel(layout controllerLayout, left bool) string {
	if layout == controllerLayoutNintendo {
		if left {
			return "L"
		}
		return "R"
	}
	if left {
		return "LB"
	}
	return "RB"
}

func controllerTriggerLabel(layout controllerLayout, left bool) string {
	if layout == controllerLayoutNintendo {
		if left {
			return "ZL"
		}
		return "ZR"
	}
	if left {
		return "LT"
	}
	return "RT"
}

func controllerBackLabel(layout controllerLayout) string {
	if layout == controllerLayoutNintendo {
		return "Minus"
	}
	return "View"
}

func controllerStartLabel(layout controllerLayout) string {
	if layout == controllerLayoutNintendo {
		return "Plus"
	}
	return "Menu"
}

func controllerHomeLabel(layout controllerLayout) string {
	if layout == controllerLayoutNintendo {
		return "Home"
	}
	return "Guide"
}

type controllerPreviewPalette struct {
	gamepadLine core.Color
	active      core.Color
}

func (m *appModel) controllerPreviewPalette() controllerPreviewPalette {
	pal := m.cx.Palette()
	highlight, ok := pal.Colors["accent-fill"]
	if !ok {
		highlight = pal.Accent
	}
	line := pal.TextMuted.Faded(0.88)
	return controllerPreviewPalette{
		gamepadLine: line,
		active:      highlight,
	}
}

func drawControllerPreview(d *core.Drawing, size core.Size, state controllerPreviewState, layout controllerLayout, palette controllerPreviewPalette) {
	drawGamepadSVGController(d, size, state, layout, palette)
}

func clampControllerValue(value float32) float32 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	if math.IsNaN(float64(value)) {
		return 0
	}
	return value
}

func clampControllerMotion(value float32) float32 {
	if math.IsNaN(float64(value)) {
		return 0
	}
	if value < -1 {
		return -1
	}
	if value > 1 {
		return 1
	}
	return value
}

func clampControllerAxis(value float32) float32 {
	if math.IsNaN(float64(value)) {
		return 0
	}
	if value < -1 {
		return -1
	}
	if value > 1 {
		return 1
	}
	return value
}
