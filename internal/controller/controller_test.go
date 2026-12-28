package controller

import (
	"context"
	"errors"
	"testing"
)

func TestCapabilitiesReportSupportedSections(t *testing.T) {
	empty := &Capabilities{}
	if !empty.Supports(SectionSticks) || !empty.Supports(SectionTriggers) || !empty.Supports(SectionButtons) {
		t.Fatal("core mapping sections should always be supported")
	}
	if empty.Supports(SectionLighting) || empty.Supports(SectionVibration) || empty.Supports(SectionTurbo) || empty.Supports(SectionMacros) {
		t.Fatal("special sections should be hidden without capabilities")
	}

	full := &Capabilities{
		LightZones: 2,
		MotorCount: 4,
		Turbo:      true,
		MacroInfos: []MacroSlotInfo{
			{ID: 0, Name: "M1", Button: ButtonA, Writable: true},
			{ID: 4, Name: "M5"},
		},
	}
	for _, section := range Sections() {
		if !full.Supports(section) {
			t.Fatalf("full capabilities should support %s", section)
		}
	}
	if got := full.WritableMacroSlots(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("writable macro slots = %v, want [0]", got)
	}
}

func TestCapabilitiesLegacyMacroSlots(t *testing.T) {
	caps := &Capabilities{MacroNames: []string{"M1", "M2", "M6"}}
	if got := caps.WritableMacroSlots(); len(got) != 3 || got[0] != 0 || got[2] != 5 {
		t.Fatalf("legacy slot IDs = %v, want [0 1 5]", got)
	}
}

func TestErrorKindsClassifyContextFailures(t *testing.T) {
	if KindOf(nil) != "" {
		t.Fatal("nil error should have no kind")
	}
	if got := KindOf(Wrap(KindUnsupported, "write", errors.New("no feature"))); got != KindUnsupported {
		t.Fatalf("kind = %q, want %q", got, KindUnsupported)
	}
	var target error = Wrap(KindTimeout, "read", context.DeadlineExceeded)
	if !errors.Is(target, &Error{Kind: KindTimeout}) {
		t.Fatal("contract errors should match by kind")
	}
	if got := KindOf(context.Canceled); got != KindTimeout {
		t.Fatalf("context kind = %q, want timeout", got)
	}
}

func TestValueClonesDoNotAliasSlices(t *testing.T) {
	mapping := &ButtonMapping{Entries: []ButtonMappingEntry{{Input: ButtonA, Output: ButtonB}}}
	clone := mapping.Clone().(*ButtonMapping)
	clone.Entries[0].Output = ButtonX
	if mapping.Entries[0].Output != ButtonB {
		t.Fatal("clone aliased button mapping entries")
	}

	macros := &Macros{Entries: []MacroSlot{{
		Slot: 0,
		Macro: Macro{Steps: []MacroStep{{
			Duration: MinMacroDuration,
			Buttons:  []Button{ButtonA},
		}}},
	}}}
	macroClone := macros.Clone().(*Macros)
	macroClone.Entries[0].Macro.Steps[0].Buttons[0] = ButtonB
	if macros.Entries[0].Macro.Steps[0].Buttons[0] != ButtonA {
		t.Fatal("clone aliased macro step buttons")
	}
}
