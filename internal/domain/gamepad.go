package domain

import (
	"errors"
	"net/url"
	"strings"
)

// ManualSearchURL is the manuals.plus search endpoint for controller manuals.
const ManualSearchURL = "https://manuals.plus/deep-search"

var (
	// ErrGamepadNotFound reports an address with no saved information.
	ErrGamepadNotFound = errors.New("gamepad not found")
	// ErrGamepadExists reports a Create for an address that is already saved.
	ErrGamepadExists = errors.New("gamepad already exists")
	// ErrGamepadAddressRequired reports a Gamepad without a Bluetooth address.
	ErrGamepadAddressRequired = errors.New("gamepad address is required")
)

// Gamepad is the information the app remembers about a controller, keyed by
// its Bluetooth address so it is recognized across connections.
type Gamepad struct {
	Address string `json:"address"`
	Brand   string `json:"brand"`
	Model   string `json:"model"`
}

// NormalizeAddress canonicalizes a Bluetooth address for storage and lookup.
func NormalizeAddress(address string) string {
	return strings.ToUpper(strings.TrimSpace(address))
}

// ManualURL is the manuals.plus search for the controller's brand and model.
func (g Gamepad) ManualURL() string {
	query := strings.TrimSpace(g.Brand + " " + g.Model)
	return ManualSearchURL + "?query=" + url.QueryEscape(query) + "&manuals_search_submitted=1"
}
