// Command gopad is an NSGo app.
//
//go:generate go tool nsgo i18n
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/services"
	"github.com/operaodev/gopad/ui/theme"
)

// Root starts the app on the Connection screen with device discovery open.
func Root(cx *core.Scope) core.Node {
	cx.SetTheme(theme.Theme())
	return newAppModel(cx, services.NewDeviceService()).view()
}

func main() { nsgo.Run(Root, nsgo.WindowSize(980, 760)) }
