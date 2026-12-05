package main

import "github.com/nsgo-dev/nsgo/core"

// activeSurfaceStyle is the row and control fill for the current appearance.
func (m *appModel) activeSurfaceStyle() core.Style {
	if m.cx.Dark() {
		return core.Style{Background: core.RGB(0x2a475e), Color: core.RGB(0xc6d4df)}
	}
	return core.Style{Background: core.RGB(0xdce6ef), Color: core.RGB(0x1b2838)}
}
