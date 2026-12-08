package domain

import "testing"

func TestNormalizeAddress(t *testing.T) {
	if got := NormalizeAddress("  98:b6:ed:58:29:b5 "); got != "98:B6:ED:58:29:B5" {
		t.Fatalf("NormalizeAddress = %q, want 98:B6:ED:58:29:B5", got)
	}
}

func TestGamepadManualURL(t *testing.T) {
	gamepad := Gamepad{Brand: "Machenike", Model: "G6"}
	want := "https://manuals.plus/deep-search?query=Machenike+G6&manuals_search_submitted=1"
	if got := gamepad.ManualURL(); got != want {
		t.Fatalf("ManualURL = %q, want %q", got, want)
	}
}

func TestGamepadManualURLEscapesQuery(t *testing.T) {
	gamepad := Gamepad{Brand: "8BitDo", Model: "Ultimate 2C"}
	want := "https://manuals.plus/deep-search?query=8BitDo+Ultimate+2C&manuals_search_submitted=1"
	if got := gamepad.ManualURL(); got != want {
		t.Fatalf("ManualURL = %q, want %q", got, want)
	}
}
