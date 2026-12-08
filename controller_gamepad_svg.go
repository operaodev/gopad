package main

import (
	"embed"
	"fmt"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
)

// Controller front-outline components exported to SVG: one base drawing and one
// overlay per highlightable input. Overlays use currentColor so the preview can
// tint them with the theme accent.
//
//go:embed assets/gamepad/*.svg
var gamepadArtFiles embed.FS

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
	entries, err := gamepadArtFiles.ReadDir("assets/gamepad")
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
		data, err := gamepadArtFiles.ReadFile("assets/gamepad/" + entry.Name())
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
