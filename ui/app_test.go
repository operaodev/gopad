// TestMain required by NSGo target tests.
package ui

import (
	"github.com/nsgo-dev/nsgo/nsgotest"
	"testing"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) {
	nsgotest.Main(m)
}
