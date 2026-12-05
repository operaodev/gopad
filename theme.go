package main

import "github.com/nsgo-dev/nsgo/core"

// steamTheme is a restrained, Steam-like theme with light and dark palettes.
func steamTheme() *core.Theme {
	return &core.Theme{
		Light:  steamLightPalette(),
		Dark:   steamDarkPalette(),
		Radius: 4,
	}
}

func steamLightPalette() core.Palette {
	background := core.RGB(0xf2f3f5)
	surface := core.RGB(0xffffff)
	panel := core.RGB(0xdce6ef)
	text := core.RGB(0x1b2838)
	muted := core.RGB(0x5c6a76)
	accent := core.RGB(0x0b74b8)
	accentFill := core.RGB(0x1a9fff)
	danger := core.RGB(0xb23b3b)

	return core.Palette{
		Background:     background,
		Surface:        surface,
		SurfaceHover:   core.RGB(0xe4ebf2),
		SurfacePressed: panel,
		Border:         core.RGB(0xcfd8e3),
		Text:           text,
		TextMuted:      muted,
		Accent:         accent,
		AccentHover:    core.RGB(0x09639d),
		AccentPressed:  core.RGB(0x074f7d),
		AccentText:     core.RGB(0xffffff),
		Danger:         danger,
		Warning:        core.RGB(0x8a5a00),
		Success:        core.RGB(0x2e7d4f),
		Selection:      core.RGBA(0x1a9fff, 0.22),
		Focus:          core.RGBA(0x0b74b8, 0.75),
		Scrollbar:      core.RGB(0xcfd8e3),
		Colors: map[string]core.Color{
			"inset":       background,
			"raised":      surface,
			"field":       surface,
			"fieldBorder": core.RGB(0xcfd8e3),
			"line":        core.RGB(0xdce6ef),
			"faint":       muted,
			"accentFill":  accentFill,
			"light":       text,
			"onLight":     core.RGB(0xffffff),
			"track":       core.RGB(0xcfd8e3),
			"knob":        text,
			"code":        text,
			"info":        accent,
			"down":        danger,
		},
	}
}

func steamDarkPalette() core.Palette {
	background := core.RGB(0x171a21)
	surface := core.RGB(0x1b2838)
	panel := core.RGB(0x2a475e)
	text := core.RGB(0xc6d4df)
	muted := core.RGB(0x8f98a0)
	accent := core.RGB(0x66c0f4)
	danger := core.RGB(0xe17e76)

	return core.Palette{
		Background:     background,
		Surface:        surface,
		SurfaceHover:   panel,
		SurfacePressed: core.RGB(0x3a5a75),
		Border:         panel,
		Text:           text,
		TextMuted:      muted,
		Accent:         accent,
		AccentHover:    core.RGB(0x7fd0ff),
		AccentPressed:  core.RGB(0x4aa8d8),
		AccentText:     core.RGB(0x171a21),
		Danger:         danger,
		Warning:        core.RGB(0xe6b567),
		Success:        core.RGB(0xa4d7a0),
		Selection:      core.RGBA(0x66c0f4, 0.25),
		Focus:          core.RGBA(0x66c0f4, 0.85),
		Scrollbar:      panel,
		Colors: map[string]core.Color{
			"inset":       background,
			"raised":      panel,
			"field":       background,
			"fieldBorder": panel,
			"line":        panel,
			"faint":       muted,
			"accentFill":  accent,
			"light":       text,
			"onLight":     background,
			"track":       panel,
			"knob":        text,
			"code":        core.RGB(0xa4c2d6),
			"info":        accent,
			"down":        danger,
		},
	}
}
