// Command gopad is an NSGo app.
//
//go:generate go tool nsgo i18n
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/services"
)

// Root starts the controller dashboard with its devices panel open.
func Root(cx *core.Scope) core.Node {
	cx.SetTheme(steamTheme())
	return newAppModel(cx, services.NewDeviceService()).view()
}

func main() { nsgo.Run(Root, nsgo.WindowSize(980, 760)) }
