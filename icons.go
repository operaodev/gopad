package main

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/services"
)

//go:embed assets/gamepad/app-gamepad.svg
var appGamepadSVG []byte

var appGamepad = core.MustParseSVG(appGamepadSVG)

// appGamepadIcon is the GoPad mark used wherever a controller is shown.
func appGamepadIcon() *core.SVG { return appGamepad }

// trigger is the downloaded trigger icon used by the controller configuration
// sidebar.
var trigger = core.MustParseSVG([]byte(`<svg
  xmlns="http://www.w3.org/2000/svg"
  width="24"
  height="24"
  viewBox="0 0 20 20"
  fill="currentColor"
>
  <path d="M0 0h20v20H0z" fill="none" />
  <path d="M14.776 2c1.17 0 1.843 1.244 1.392 2.24C15.25 6.262 15 7.942 15 9.5c0 2.005.877 3.879 1.648 5.308c.288.531.447 1.161.344 1.73a1.56 1.56 0 0 1-.395.804c-.22.233-.514.388-.86.46c-1.36.286-3.309.198-4.237.198c-2.857 0-5.239-.911-6.91-2.515C2.92 13.881 2 11.62 2 9c0-1.969.16-3.47.366-4.562C2.673 2.817 4.143 2 5.641 2zm-7.3 5.089C6.786 6.945 5.945 7 5.5 7a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 1 0v-1.002a10 10 0 0 0 1.184-.07l.9 1.35a.501.501 0 0 0 .832-.555l-.728-1.091c.153-.082.296-.186.42-.318c.26-.28.392-.642.392-1.064c0-.493-.177-.891-.491-1.179c-.297-.27-.677-.408-1.032-.482M9.5 7a.5.5 0 0 0 0 1h1v3.501a.5.5 0 0 0 1 0V8h1a.5.5 0 0 0 0-1zM6 7.994c.426-.007.876-.009 1.273.074c.27.057.452.142.562.242c.091.083.165.206.165.44c0 .203-.057.31-.123.382c-.078.083-.216.166-.448.23c-.375.104-.865.13-1.429.136z" />
</svg>
`))

// triggerIcon returns the trigger icon for controller configuration.
func triggerIcon() *core.SVG { return trigger }

// gamepadVibration is a Gamepad2 surrounded by vibration marks, used by the
// vibration configuration entry and its vibrate-all action.
var gamepadVibration = core.MustParseSVG([]byte(`<svg
  xmlns="http://www.w3.org/2000/svg"
  width="24"
  height="24"
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
>
  <g transform="translate(1.68 1.68) scale(0.86)">
    <line x1="6" x2="10" y1="11" y2="11" />
    <line x1="8" x2="8" y1="9" y2="13" />
    <line x1="15" x2="15.01" y1="12" y2="12" />
    <line x1="18" x2="18.01" y1="10" y2="10" />
    <path d="M17.32 5H6.68a4 4 0 0 0-3.978 3.59c-.006.052-.01.101-.017.152C2.604 9.416 2 14.456 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.414-1.414A2 2 0 0 1 9.828 16h4.344a2 2 0 0 1 1.414.586L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.545-.604-6.584-.685-7.258-.007-.05-.011-.1-.017-.151A4 4 0 0 0 17.32 5z" />
  </g>
  <path d="M1.6 9l1.3 1.5L1.6 12l1.3 1.5L1.6 15" stroke-width="1.6" />
  <path d="M22.4 9l-1.3 1.5L22.4 12l-1.3 1.5L22.4 15" stroke-width="1.6" />
</svg>
`))

// gamepadVibrationIcon returns the vibrating gamepad icon.
func gamepadVibrationIcon() *core.SVG { return gamepadVibration }

var (
	controllerButtonA = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M10 2a8 8 0 1 1 0 16a8 8 0 0 1 0-16m0 3.5a.5.5 0 0 0-.43.246l-.034.068l-3 7.5a.5.5 0 1 0 .928.371l.884-2.211a.5.5 0 0 0 .152.026h3.143l.018-.002l.875 2.188a.5.5 0 1 0 .928-.371l-3-7.5A.5.5 0 0 0 10 5.5m1.262 5H8.738L10 7.345z"/></svg>`))
	controllerButtonB = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M10 2a8 8 0 1 1 0 16a8 8 0 0 1 0-16M8.5 6a.5.5 0 0 0-.5.5v7a.5.5 0 0 0 .5.5h2.25a2.25 2.25 0 0 0 1.125-4.197A2.25 2.25 0 0 0 10.25 6zm2.25 4.5a1.25 1.25 0 1 1 0 2.5H9v-2.5zm-.5-3.5a1.25 1.25 0 1 1 0 2.5H9V7z"/></svg>`))
	controllerButtonX = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M10 2a8 8 0 1 1 0 16a8 8 0 0 1 0-16m3.354 4.646a.5.5 0 0 0-.707 0L10 9.293L7.354 6.646a.5.5 0 1 0-.708.708L9.293 10l-2.647 2.646a.5.5 0 1 0 .708.707L10 10.708l2.646 2.646a.5.5 0 1 0 .707-.707L10.708 10l2.646-2.646a.5.5 0 0 0 0-.708"/></svg>`))
	controllerButtonY = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M10 2a8 8 0 1 1 0 16a8 8 0 0 1 0-16m2.765 4.076a.5.5 0 0 0-.689.16L10 9.555l-2.076-3.32a.5.5 0 1 0-.848.529L9.5 10.643V13.5a.5.5 0 0 0 1 0v-2.857l2.424-3.878a.5.5 0 0 0-.16-.689"/></svg>`))

	controllerBumperLeft  = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M9.2 5.172a24.2 24.2 0 0 1 4.93-.049c.563.055 1.069.32 1.45.707l1.225 1.244a4 4 0 0 1 .909 4.174l-.767 2.107A2.5 2.5 0 0 1 14.597 15H4.044a2 2 0 0 1-1.991-2.184l.339-3.67c.08-.875.487-1.772 1.312-2.279C5.313 5.88 7.32 5.39 9.2 5.172M10.5 8a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 .5.5h1c.191 0 .669.02 1.088-.13c.223-.08.46-.218.64-.454c.182-.24.272-.54.272-.886c0-.531-.23-.92-.535-1.17l.033-.043c.152-.225.236-.498.236-.813c0-.294-.06-.558-.186-.782a1.3 1.3 0 0 0-.498-.494C12.185 8.023 11.765 8 11.5 8zm-4 0a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 .5.5h2a.5.5 0 0 0 0-1H7V8.5a.5.5 0 0 0-.5-.5m5.5 3c.063 0 .204.032.32.121c.094.073.18.19.18.41c0 .166-.041.243-.07.28a.4.4 0 0 1-.18.118c-.217.078-.49.071-.75.071H11v-1zm-.5-2c.234 0 .432.028.56.1q.078.044.116.11a.6.6 0 0 1 .058.294a.43.43 0 0 1-.063.252a.4.4 0 0 1-.165.136A1.2 1.2 0 0 1 11.5 10H11V9z"/></svg>`))
	controllerBumperRight = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M5.87 5.123a24 24 0 0 1 4.929.049c1.88.218 3.887.707 5.497 1.695c.825.507 1.231 1.404 1.312 2.28l.34 3.67A2 2 0 0 1 15.956 15H5.401a2.5 2.5 0 0 1-2.35-1.646l-.765-2.106a4 4 0 0 1 .908-4.174L4.42 5.83a2.36 2.36 0 0 1 1.45-.707m2.607 2.966C7.785 7.945 6.944 7.999 6.5 8a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 1 0v-1.002a10 10 0 0 0 1.184-.07l.9 1.35a.501.501 0 0 0 .832-.555l-.728-1.091a1.6 1.6 0 0 0 .42-.318c.26-.28.392-.642.392-1.064c0-.493-.177-.891-.491-1.179c-.297-.27-.677-.408-1.032-.482M11.5 8a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 .5.5h1.191c.235-.001.582-.018.897-.13c.222-.08.46-.218.64-.454c.182-.24.272-.541.272-.886a1.47 1.47 0 0 0-.536-1.172l.034-.042c.152-.225.236-.498.236-.813c0-.294-.06-.558-.186-.782a1.3 1.3 0 0 0-.498-.494C13.185 8.023 12.765 8 12.5 8zm1.5 3c.062 0 .204.032.32.121c.094.073.18.19.18.41c0 .165-.041.243-.07.28a.4.4 0 0 1-.18.117c-.218.078-.49.072-.75.072H12v-1zM7 8.994c.426-.007.876-.009 1.273.074c.27.057.452.142.562.242c.091.083.165.206.165.44c0 .203-.057.31-.123.382c-.078.083-.216.166-.448.23c-.375.104-.866.13-1.429.136zm5.5.007c.235 0 .432.028.56.1q.078.044.116.11a.6.6 0 0 1 .058.293a.44.44 0 0 1-.063.253a.4.4 0 0 1-.165.135c-.17.086-.388.109-.506.109H12V9z"/></svg>`))

	controllerTriggerLeft  = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M14.36 2c1.497 0 2.967.817 3.274 2.438C17.84 5.529 18 7.03 18 9c0 2.62-.92 4.88-2.592 6.485C13.738 17.09 11.358 18 8.5 18c-.929 0-2.877.088-4.237-.197a1.6 1.6 0 0 1-.86-.461a1.56 1.56 0 0 1-.395-.805c-.103-.568.056-1.197.344-1.73C4.123 13.38 5 11.506 5 9.5c0-1.557-.251-3.237-1.169-5.26C3.381 3.244 4.054 2 5.223 2zM8.5 7a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 .5.5h2a.5.5 0 0 0 0-1H9V7.5a.5.5 0 0 0-.5-.5m3 0a.5.5 0 0 0 0 1h1v3.5a.5.5 0 0 0 1 0V8h1a.5.5 0 0 0 0-1z"/></svg>`))
	controllerTriggerRight = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="M14.776 2c1.17 0 1.843 1.244 1.392 2.24C15.25 6.262 15 7.942 15 9.5c0 2.005.877 3.879 1.648 5.308c.288.531.447 1.161.344 1.73a1.56 1.56 0 0 1-.395.804c-.22.233-.514.388-.86.46c-1.36.286-3.309.198-4.237.198c-2.857 0-5.239-.911-6.91-2.515C2.92 13.881 2 11.62 2 9c0-1.969.16-3.47.366-4.562C2.673 2.817 4.143 2 5.641 2zm-7.3 5.089C6.786 6.945 5.945 7 5.5 7a.5.5 0 0 0-.5.5v4a.5.5 0 0 0 1 0v-1.002a10 10 0 0 0 1.184-.07l.9 1.35a.501.501 0 0 0 .832-.555l-.728-1.091c.153-.082.296-.186.42-.318c.26-.28.392-.642.392-1.064c0-.493-.177-.891-.491-1.179c-.297-.27-.677-.408-1.032-.482M9.5 7a.5.5 0 0 0 0 1h1v3.501a.5.5 0 0 0 1 0V8h1a.5.5 0 0 0 0-1zM6 7.994c.426-.007.876-.009 1.273.074c.27.057.452.142.562.242c.091.083.165.206.165.44c0 .203-.057.31-.123.382c-.078.083-.216.166-.448.23c-.375.104-.865.13-1.429.136z"/></svg>`))

	controllerDpad = core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M15 7.5V2H9v5.5l3 3zM7.5 9H2v6h5.5l3-3zM9 16.5V22h6v-5.5l-3-3zM16.5 9l-3 3l3 3H22V9z"/></svg>`))
)

func controllerSourceIcon(key services.KeyCode) *core.SVG {
	switch key {
	case services.KeyA:
		return controllerButtonA
	case services.KeyB:
		return controllerButtonB
	case services.KeyX:
		return controllerButtonX
	case services.KeyY:
		return controllerButtonY
	case services.KeyLB:
		return controllerBumperLeft
	case services.KeyRB:
		return controllerBumperRight
	case services.KeyLT:
		return controllerTriggerLeft
	case services.KeyRT:
		return controllerTriggerRight
	case services.KeyDpadUp, services.KeyDpadDown, services.KeyDpadLeft, services.KeyDpadRight:
		return controllerDpad
	default:
		return nil
	}
}
