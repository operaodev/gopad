//go:build !windows

package services

// platformCompatibleAddress is only needed where the OS does not expose BLE
// advertisement services before connecting.
func platformCompatibleAddress(string) bool { return false }

func platformClearCompatibilityCache() {}
