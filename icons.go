package main

import "github.com/nsgo-dev/nsgo/core"

// gamepadOff is Lucide's gamepad-2 with the "off" slash. The Lucide set
// pinned by NSGo does not include gamepad-2-off yet, so the app keeps the
// same paths and adds the slash itself.
var gamepadOff = core.MustParseSVG([]byte(`<svg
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
  <line x1="6" x2="10" y1="11" y2="11" />
  <line x1="8" x2="8" y1="9" y2="13" />
  <line x1="15" x2="15.01" y1="12" y2="12" />
  <line x1="18" x2="18.01" y1="10" y2="10" />
  <path d="M17.32 5H6.68a4 4 0 0 0-3.978 3.59c-.006.052-.01.101-.017.152C2.604 9.416 2 14.456 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.414-1.414A2 2 0 0 1 9.828 16h4.344a2 2 0 0 1 1.414.586L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.545-.604-6.584-.685-7.258-.007-.05-.011-.1-.017-.151A4 4 0 0 0 17.32 5z" />
  <path d="m2 2 20 20" />
</svg>
`))

// gamepadOffIcon returns the crossed-out gamepad used when no controller is
// connected.
func gamepadOffIcon() *core.SVG { return gamepadOff }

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
