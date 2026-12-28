// Live controller preview, embedded SVG artwork, button rendering and NSGo
// gamepad input selection.
package ui

import (
	"embed"
	"fmt"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/assets"
	"github.com/operaodev/gopad/locales"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// controllerLayout is the physical button-label family drawn by the preview.
type controllerLayout = Layout

const (
	controllerLayoutXbox     = LayoutXbox
	controllerLayoutNintendo = LayoutNintendo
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

// gamepadRootVisible reports whether the gamepad root, not a subpage or another
// main section, is the visible content.
func (m *appModel) gamepadRootVisible() bool {
	return m.mainTab.Get() == tabGamepad && !m.configuringController()
}

func (m *appModel) startControllerPreview() {
	if m.controllerStop != nil || !m.gamepadRootVisible() {
		return
	}
	epoch := m.controllerEpoch
	var frame func(time.Time)
	frame = func(time.Time) {
		if epoch != m.controllerEpoch || !m.gamepadRootVisible() {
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
	connectedName := ""
	if hasDevice(m.connected.Get()) {
		connectedName = deviceName(m.connected.Get())
	}
	pad, ok := currentGamepad(m.cx, connectedName, m.controllerCapabilities(), m.controllerGameID)
	if !ok {
		m.controllerGameID = -1
		m.controllerInput.Set(controllerPreviewState{})
		return
	}
	m.controllerGameID = pad.ID
	var gyro [3]float32
	if pad.Motion.Present {
		const radToDeg = 180 / math.Pi
		gyro = [3]float32{
			pad.Motion.GyroX * radToDeg,
			pad.Motion.GyroY * radToDeg,
			pad.Motion.GyroZ * radToDeg,
		}
	}
	m.controllerInput.Set(controllerPreviewState{
		Connected: true,
		Family:    pad.Family,
		Name:      pad.Name,
		VendorID:  pad.VendorID,
		ProductID: pad.ProductID,
		Buttons:   pad.Buttons,
		Axes:      pad.Axes,
		Gyro:      gyro,
	})
}

// controllerCapabilities returns the last read capabilities, or an empty set.
func (m *appModel) controllerCapabilities() *ControllerCapabilities {
	caps := m.capabilities.Get()
	if caps == nil {
		return &ControllerCapabilities{}
	}
	return caps
}

func (m *appModel) displayControllerLayout() Layout {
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
		Class:  "flex min-w-0 flex-col gap-3 rounded-xl border border-border bg-surface p-3 md:p-4",
		Children: []core.Node{
			core.View{Class: "flex min-w-0 items-center justify-between gap-3 px-1", Children: []core.Node{
				core.Text{
					Class:       cardTitleClass,
					ContentFunc: func() string { return locales.ControllerPreviewTitle(m.cx) },
				},
				core.Text{
					TestID: "controller-preview-layout",
					Class:  "rounded-md bg-badge px-2 py-0.5 text-xs font-medium text-text-muted",
					ContentFunc: func() string {
						if m.detectedControllerLayout(m.controllerInput.Get()) == controllerLayoutNintendo {
							return locales.ControllerPreviewNintendo(m.cx)
						}
						return locales.ControllerPreviewXbox(m.cx)
					},
				},
			}},
			core.View{
				TestID: "controller-preview-stage",
				Class:  "overflow-hidden rounded-lg border border-line bg-live-surface p-3 md:p-4",
				Children: []core.Node{core.Canvas{
					TestID: "controller-preview",
					Class:  "w-full",
					StyleFunc: func() core.Style {
						width := m.cx.Env().Window().Width
						switch {
						case m.phoneLayout():
							return core.Style{Height: core.Pt(184), PointerEvents: core.PointerEventsNone}
						case width > 0 && width < 1100:
							return core.Style{Height: core.Pt(234), PointerEvents: core.PointerEventsNone}
						default:
							return core.Style{Height: core.Pt(324), PointerEvents: core.PointerEventsNone}
						}
					},
					LabelFunc: func() string { return m.controllerPreviewSummary() },
					Draw: func(d *core.Drawing, size core.Size) {
						state := m.controllerInput.Get()
						drawControllerPreview(d, size, state, m.detectedControllerLayout(state), m.controllerPreviewPalette())
					},
				}},
			},
			core.View{Class: "grid grid-cols-2 gap-2", Children: []core.Node{
				m.controllerPreviewValueRow("controller-preview-left-trigger", func() string { return locales.ControllerPreviewLeftTrigger(m.cx) }, func() string {
					return controllerTriggerValue(m.controllerInput.Get().Buttons[gamepad.ButtonLT])
				}),
				m.controllerPreviewValueRow("controller-preview-right-trigger", func() string { return locales.ControllerPreviewRightTrigger(m.cx) }, func() string {
					return controllerTriggerValue(m.controllerInput.Get().Buttons[gamepad.ButtonRT])
				}),
				m.controllerPreviewValueRow("controller-preview-left-stick", func() string { return locales.ControllerPreviewLeftStick(m.cx) }, func() string {
					axes := m.controllerInput.Get().Axes
					return controllerStickValue(axes[gamepad.AxisLeftX], axes[gamepad.AxisLeftY])
				}),
				m.controllerPreviewValueRow("controller-preview-right-stick", func() string { return locales.ControllerPreviewRightStick(m.cx) }, func() string {
					axes := m.controllerInput.Get().Axes
					return controllerStickValue(axes[gamepad.AxisRightX], axes[gamepad.AxisRightY])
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

func (m *appModel) controllerPreviewValueRow(testID string, label func() string, value func() string) core.Node {
	return core.View{
		TestID: testID,
		Class:  "flex items-center justify-between gap-3 rounded-lg border border-line bg-live-surface px-3 py-2",
		Children: []core.Node{
			core.Text{
				Class:       "truncate text-xs " + TextMuted,
				ContentFunc: label,
			},
			core.Text{
				TestID:      testID + "-value",
				Class:       MonoValue,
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

// Controller front-outline components exported to SVG: one base drawing and one
// overlay per highlightable input. Overlays use currentColor so the preview can
// tint them with the theme accent.
var gamepadArtFiles embed.FS = assets.Gamepad

// gamepadHighlightAlpha keeps the pressed fill noticeable without overpowering
// the controller outline and its labels.
const gamepadHighlightAlpha = 0.45

type gamepadArtSet struct {
	base     *core.SVG
	overlays map[string]*core.SVG
	width    float32
	height   float32
}

var gamepadArtSets = loadGamepadArtSets()

func loadGamepadArtSets() map[string]*gamepadArtSet {
	sets := map[string]*gamepadArtSet{
		"xbox":   {overlays: map[string]*core.SVG{}},
		"switch": {overlays: map[string]*core.SVG{}},
	}
	entries, err := gamepadArtFiles.ReadDir("gamepad")
	if err != nil {
		panic(fmt.Sprintf("gopad: read gamepad controller assets: %v", err))
	}
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".svg")
		layout := ""
		switch {
		case strings.HasPrefix(name, "xbox-"):
			layout = "xbox"
			name = strings.TrimPrefix(name, "xbox-")
		case strings.HasPrefix(name, "switch-"):
			layout = "switch"
			name = strings.TrimPrefix(name, "switch-")
		default:
			continue
		}
		data, err := gamepadArtFiles.ReadFile("gamepad/" + entry.Name())
		if err != nil {
			panic(fmt.Sprintf("gopad: read gamepad controller asset %s: %v", entry.Name(), err))
		}
		svg := core.MustParseSVG(data)
		set := sets[layout]
		if name == "base" {
			set.base = svg
			w, h := svg.Size()
			set.width, set.height = float32(w), float32(h)
			continue
		}
		set.overlays[name] = svg
	}
	return sets
}

func gamepadArtSetFor(layout controllerLayout) *gamepadArtSet {
	if layout == controllerLayoutNintendo {
		return gamepadArtSets["switch"]
	}
	return gamepadArtSets["xbox"]
}

func gamepadArtScale(set *gamepadArtSet, size core.Size) float32 {
	if set == nil || set.width <= 0 || set.height <= 0 || size.Width <= 0 || size.Height <= 0 {
		return 0
	}
	scale := float32(size.Width) / set.width
	if heightScale := float32(size.Height) / set.height; heightScale < scale {
		scale = heightScale
	}
	return scale
}

func drawGamepadSVGController(d *core.Drawing, size core.Size, state controllerPreviewState, layout controllerLayout, palette controllerPreviewPalette) {
	set := gamepadArtSetFor(layout)
	if set == nil || set.base == nil {
		return
	}
	scale := gamepadArtScale(set, size)
	if scale <= 0 {
		return
	}
	d.Save()
	d.Translate((float32(size.Width)-set.width*scale)/2, (float32(size.Height)-set.height*scale)/2)
	d.Scale(scale, scale)

	// Paint the pressed fills first so the outline, its frame and the face
	// letters stay on top, matching the expected component order.
	if state.Connected {
		keys := make([]string, 0, len(set.overlays))
		for key := range set.overlays {
			if strings.Contains(key, "stick-cap") {
				continue
			}
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if !gamepadOverlayActive(key, state) {
				continue
			}
			d.SetAlpha(gamepadHighlightAlpha)
			d.SetFillColor(palette.active)
			d.DrawSVGIn(set.overlays[key], 0, 0, set.width, set.height)
		}
	}

	d.SetAlpha(1)
	d.SetFillColor(palette.gamepadLine)
	if !state.Connected {
		d.SetAlpha(0.55)
	}
	d.DrawSVGIn(set.base, 0, 0, set.width, set.height)

	d.SetAlpha(1)
	drawGamepadStickCap(d, set, state, "left", palette)
	drawGamepadStickCap(d, set, state, "right", palette)
	d.Restore()
}

func drawGamepadStickCap(d *core.Drawing, set *gamepadArtSet, state controllerPreviewState, side string, palette controllerPreviewPalette) {
	key := side + "-stick-cap"
	axisX, axisY := float32(0), float32(0)
	pressed := false
	if state.Connected {
		if side == "left" {
			axisX = state.Axes[gamepad.AxisLeftX]
			axisY = state.Axes[gamepad.AxisLeftY]
			pressed = state.Buttons[gamepad.ButtonLeftStick] >= 0.5
		} else {
			axisX = state.Axes[gamepad.AxisRightX]
			axisY = state.Axes[gamepad.AxisRightY]
			pressed = state.Buttons[gamepad.ButtonRightStick] >= 0.5
		}
	}
	dx := set.width * 0.02 * clampControllerAxis(axisX)
	dy := set.height * 0.0285 * clampControllerAxis(axisY)
	d.Save()
	d.Translate(dx, dy)
	if pressed {
		if fill := set.overlays[key+"-pressed"]; fill != nil {
			d.SetAlpha(gamepadHighlightAlpha)
			d.SetFillColor(palette.active)
			d.DrawSVGIn(fill, 0, 0, set.width, set.height)
			d.SetAlpha(1)
		}
	}
	if outline := set.overlays[key]; outline != nil {
		d.SetFillColor(palette.gamepadLine)
		d.DrawSVGIn(outline, 0, 0, set.width, set.height)
	}
	d.Restore()
}

func gamepadOverlayActive(name string, state controllerPreviewState) bool {
	switch name {
	case "left-bumper":
		return state.Buttons[gamepad.ButtonLB] >= 0.5
	case "right-bumper":
		return state.Buttons[gamepad.ButtonRB] >= 0.5
	case "left-trigger":
		return state.Buttons[gamepad.ButtonLT] >= 0.5
	case "right-trigger":
		return state.Buttons[gamepad.ButtonRT] >= 0.5
	case "select":
		return state.Buttons[gamepad.ButtonBack] >= 0.5
	case "start":
		return state.Buttons[gamepad.ButtonStart] >= 0.5
	case "guide":
		return state.Buttons[gamepad.ButtonHome] >= 0.5
	case "south":
		return state.Buttons[gamepad.ButtonSouth] >= 0.5
	case "east":
		return state.Buttons[gamepad.ButtonEast] >= 0.5
	case "west":
		return state.Buttons[gamepad.ButtonWest] >= 0.5
	case "north":
		return state.Buttons[gamepad.ButtonNorth] >= 0.5
	case "d-pad-up":
		return state.Buttons[gamepad.ButtonDPadUp] >= 0.5
	case "d-pad-down":
		return state.Buttons[gamepad.ButtonDPadDown] >= 0.5
	case "d-pad-left":
		return state.Buttons[gamepad.ButtonDPadLeft] >= 0.5
	case "d-pad-right":
		return state.Buttons[gamepad.ButtonDPadRight] >= 0.5
	}
	return false
}

// xboxBluetoothLinuxMapping is the SDL GameControllerDB layout for the Xbox
// Wireless Controller over Bluetooth on Linux. NSGo's generic Linux fallback
// assumes ABS_RX/ABS_RY carry the right stick, but this controller reports the
// right stick on ABS_Z/ABS_RZ and the triggers on ABS_GAS/ABS_BRAKE.
const xboxBluetoothLinuxMapping = "050000005e040000fd02000003090000,Xbox Wireless Controller,a:b0,b:b1,back:b15,dpdown:h0.4,dpleft:h0.8,dpright:h0.2,dpup:h0.1,guide:b16,leftshoulder:b6,leftstick:b13,lefttrigger:a5,leftx:a0,lefty:a1,rightshoulder:b7,rightstick:b14,righttrigger:a4,rightx:a2,righty:a3,start:b11,x:b3,y:b4,platform:Linux"

func init() {
	gamepad.AddMappings(xboxBluetoothLinuxMapping)
}

// currentGamepad selects the OS gamepad that corresponds to the connected
// KeyLinker controller and reads its live state through NSGo's gamepad.State.
func currentGamepad(cx *core.Scope, connectedName string, caps *ControllerCapabilities, lastID int) (gamepad.Pad, bool) {
	pads := gamepad.Pads(cx)
	selected, ok := selectGamepadFromList(pads, connectedName, caps, lastID)
	if !ok {
		return gamepad.Pad{}, false
	}
	if state, ok := gamepad.State(cx, selected.ID); ok {
		return state, true
	}
	return gamepad.Pad{}, false
}

func selectGamepadFromList(pads []gamepad.Pad, connectedName string, caps *ControllerCapabilities, lastID int) (gamepad.Pad, bool) {
	if len(pads) == 0 {
		return gamepad.Pad{}, false
	}
	vendorID, productID := capabilityIdentity(caps)
	name := strings.ToLower(strings.TrimSpace(connectedName))
	wanted := gamepad.DetectFamily(0, 0, name)
	if name != "" {
		for _, pad := range pads {
			padName := strings.ToLower(strings.TrimSpace(pad.Name))
			if padName != "" && (strings.Contains(padName, name) || strings.Contains(name, padName)) {
				return pad, true
			}
		}
	}
	if vendorID != 0 || productID != 0 {
		for _, pad := range pads {
			if pad.VendorID == vendorID && pad.ProductID == productID {
				return pad, true
			}
		}
	}
	if name != "" {
		if wanted != gamepad.FamilyGeneric {
			for _, pad := range pads {
				if pad.Family == wanted {
					return pad, true
				}
			}
		}
	}
	if name != "" && wanted != gamepad.FamilyPlayStation {
		for _, pad := range pads {
			if isNintendoPad(pad) {
				return pad, true
			}
		}
	}
	for _, pad := range pads {
		if pad.ID == lastID {
			return pad, true
		}
	}
	if len(pads) == 1 {
		return pads[0], true
	}
	return gamepad.Pad{}, false
}

func isNintendoPad(pad gamepad.Pad) bool {
	const (
		nintendoVendorID     = uint16(0x057e)
		nintendoProProductID = uint16(0x2009)
	)
	return pad.VendorID == nintendoVendorID && pad.ProductID == nintendoProProductID
}

func capabilityIdentity(caps *ControllerCapabilities) (uint16, uint16) {
	if caps == nil {
		return 0, 0
	}
	return parseCapabilityID(caps.VID), parseCapabilityID(caps.PID)
}

func parseCapabilityID(value string) uint16 {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.TrimPrefix(value, "0x")
	parsed, err := strconv.ParseUint(value, 16, 16)
	if err != nil {
		return 0
	}
	return uint16(parsed)
}
