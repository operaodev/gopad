package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/operaodev/gopad/services"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) {
	services.DisableHIDInput = true
	nsgotest.Main(m)
}
