// Embedded UI and readout typefaces registered at startup.
package ui

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo/core"
)

//go:embed fonts/Manrope.ttf
var manropeFont []byte

//go:embed fonts/JetBrainsMono.ttf
var jetBrainsMonoFont []byte

// registerFonts registers the bundled fonts for the scope. The theme names
// them and falls back to the system sans and mono when unavailable.
func registerFonts(cx *core.Scope) {
	if len(manropeFont) > 0 {
		_, _ = cx.RegisterFont(manropeFont)
	}
	if len(jetBrainsMonoFont) > 0 {
		_, _ = cx.RegisterFont(jetBrainsMonoFont)
	}
}
