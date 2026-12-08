package main

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo/core"
)

//go:embed assets/gamepad/app-gamepad.svg
var appGamepadSVG []byte

var appGamepad = core.MustParseSVG(appGamepadSVG)

// appGamepadIcon is the GoPad mark used wherever a controller is shown.
func appGamepadIcon() *core.SVG { return appGamepad }

// trigger is the filled trigger silhouette used by the controller
// configuration sidebar.
var trigger = core.MustParseSVG([]byte(`<svg
  xmlns="http://www.w3.org/2000/svg"
  width="24"
  height="24"
  viewBox="0 0 20 20"
  fill="currentColor"
>
  <path d="M0 0h20v20H0z" fill="none" />
  <path d="M14.776 2c1.17 0 1.843 1.244 1.392 2.24C15.25 6.262 15 7.942 15 9.5c0 2.005.877 3.879 1.648 5.308c.288.531.447 1.161.344 1.73a1.56 1.56 0 0 1-.395.804c-.22.233-.514.388-.86.46c-1.36.286-3.309.198-4.237.198c-2.857 0-5.239-.911-6.91-2.515C2.92 13.881 2 11.62 2 9c0-1.969.16-3.47.366-4.562C2.673 2.817 4.143 2 5.641 2z" />
</svg>
`))

// triggerIcon returns the trigger icon for controller configuration.
func triggerIcon() *core.SVG { return trigger }
