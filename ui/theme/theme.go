package theme

import "github.com/nsgo-dev/nsgo/core"

// Theme is the GoPad theme, built around the cyan of the app icon with light
// and dark palettes.
func Theme() *core.Theme {
	return &core.Theme{
		Light:  LightPalette(),
		Dark:   DarkPalette(),
		Radius: 4,
	}
}

// LightPalette is the light appearance.
func LightPalette() core.Palette {
	background := core.RGB(0xf1f6f6)
	surface := core.RGB(0xffffff)
	panel := core.RGB(0xd5e8e7)
	text := core.RGB(0x0d2224)
	muted := core.RGB(0x557476)
	accent := core.RGB(0x007a80)
	accentFill := core.RGB(0x04f8f6)
	danger := core.RGB(0xb23b3b)

	return core.Palette{
		Background:     background,
		Surface:        surface,
		SurfaceHover:   core.RGB(0xe2f0ef),
		SurfacePressed: panel,
		Border:         core.RGB(0xc4dad9),
		Text:           text,
		TextMuted:      muted,
		Accent:         accent,
		AccentHover:    core.RGB(0x00666b),
		AccentPressed:  core.RGB(0x005257),
		AccentText:     core.RGB(0xffffff),
		Danger:         danger,
		Warning:        core.RGB(0x8a5a00),
		Success:        core.RGB(0x1f7a5c),
		Selection:      core.RGBA(0x007a80, 0.18),
		Focus:          core.RGBA(0x007a80, 0.75),
		Scrollbar:      core.RGB(0xc4dad9),
		Colors: map[string]core.Color{
			"inset":                background,
			"inset-soft":           core.RGB(0xf6fbfb),
			"inset-raised":         core.RGB(0xf6fbfb),
			"raised":               surface,
			"raised-soft":          core.RGB(0xffffff),
			"field":                surface,
			"fieldBorder":          core.RGB(0xc4dad9),
			"line":                 core.RGB(0xd5e8e7),
			"footer":               core.RGB(0xf4fafa),
			"badge":                core.RGB(0xe7f4f3),
			"cell":                 core.RGB(0xdcebea),
			"live-surface":         core.RGB(0xf2fafa),
			"preset-border":        core.RGB(0xffffff),
			"faint":                muted,
			"accentFill":           accentFill,
			"accent-fill":          accentFill,
			"accent-soft":          core.RGB(0xd6fbfa),
			"accent-fill-hover":    core.RGB(0x00d9d6),
			"accent-active":        core.RGB(0x00b8b5),
			"accent-ink":           core.RGB(0x042324),
			"selected-fill":        core.RGB(0xccfbfa),
			"selection-border":     core.RGB(0x04f8f6),
			"danger-text":          core.RGB(0xb23b3b),
			"danger-border":        core.RGB(0xd9a3a0),
			"danger-hover":         core.RGB(0xfdecec),
			"danger-surface":       core.RGB(0xfff1f1),
			"danger-notice-border": core.RGB(0xe0b4b4),
			"warning-surface":      core.RGB(0xfff3db),
			"warning-border":       core.RGB(0xe1a14b),
			"warning-text":         core.RGB(0x9b6418),
			"light":                text,
			"onLight":              core.RGB(0xffffff),
			"track":                core.RGB(0xc4dad9),
			"knob":                 text,
			"code":                 text,
			"info":                 accent,
			"down":                 danger,
		},
	}
}

// DarkPalette is the dark appearance.
func DarkPalette() core.Palette {
	background := core.RGB(0x061415)
	surface := core.RGB(0x0b1e20)
	panel := core.RGB(0x123437)
	text := core.RGB(0xd3f1f0)
	muted := core.RGB(0x86a7a9)
	accent := core.RGB(0x2cebe8)
	accentFill := core.RGB(0x04f8f6)
	danger := core.RGB(0xf08a8a)

	return core.Palette{
		Background:     background,
		Surface:        surface,
		SurfaceHover:   panel,
		SurfacePressed: core.RGB(0x1a4a4e),
		Border:         panel,
		Text:           text,
		TextMuted:      muted,
		Accent:         accent,
		AccentHover:    core.RGB(0x6ffbf8),
		AccentPressed:  core.RGB(0x00cdca),
		AccentText:     core.RGB(0x042324),
		Danger:         danger,
		Warning:        core.RGB(0xe6b567),
		Success:        core.RGB(0x7bd3b1),
		Selection:      core.RGBA(0x04f8f6, 0.20),
		Focus:          core.RGBA(0x04f8f6, 0.85),
		Scrollbar:      panel,
		Colors: map[string]core.Color{
			"inset":                background,
			"inset-soft":           core.RGB(0x05181a),
			"inset-raised":         core.RGB(0x0f2a2d),
			"raised":               panel,
			"raised-soft":          core.RGB(0x0f2a2d),
			"field":                background,
			"fieldBorder":          panel,
			"line":                 panel,
			"footer":               core.RGB(0x05181a),
			"badge":                core.RGB(0x0f2a2d),
			"cell":                 core.RGB(0x0f2a2d),
			"live-surface":         core.RGB(0x081c1e),
			"preset-border":        core.RGB(0x061415),
			"faint":                muted,
			"accentFill":           accentFill,
			"accent-fill":          accentFill,
			"accent-soft":          core.RGB(0x0a3336),
			"accent-fill-hover":    core.RGB(0x5dfbf9),
			"accent-active":        core.RGB(0x00cdca),
			"accent-ink":           core.RGB(0x042324),
			"selected-fill":        core.RGB(0x0d3d40),
			"selection-border":     core.RGB(0x2cebe8),
			"danger-text":          core.RGB(0xe17e76),
			"danger-border":        core.RGB(0x8f4a45),
			"danger-hover":         core.RGB(0x2a1a1c),
			"danger-surface":       core.RGB(0x241819),
			"danger-notice-border": core.RGB(0x6b3a3a),
			"warning-surface":      core.RGB(0x3a2d18),
			"warning-border":       core.RGB(0x8d6229),
			"warning-text":         core.RGB(0xf0b85b),
			"light":                text,
			"onLight":              background,
			"track":                panel,
			"knob":                 text,
			"code":                 core.RGB(0xa9d6d5),
			"info":                 accent,
			"down":                 danger,
		},
	}
}
