// Command gopad is an NSGo app.
//
//go:generate go tool nsgo i18n
package main

import (
	"os"
	"os/signal"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/ui"
)

// Root starts GoPad with the adaptive main shell and NSGo's BLE backend.
func Root(cx *core.Scope) core.Node {
	return ui.Root(cx)
}

func main() {
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	go func() {
		<-interrupts
		ui.Shutdown()
		os.Exit(0)
	}()
	nsgo.Run(Root, nsgo.WindowSize(980, 760))
}
