// Package assets embeds the controller artwork used by the UI.
package assets

import "embed"

// Gamepad holds the controller SVG bases and input overlays.
//
//go:embed gamepad/*.svg
var Gamepad embed.FS
