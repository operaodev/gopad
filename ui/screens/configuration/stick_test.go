package configuration

import "testing"

func TestAnalogTriggerValuePicksTheRightSide(t *testing.T) {
	input := stickInputState{LeftTrigger: 0.25, RightTrigger: 0.75}
	if got := analogTriggerValue(input, true); got != 0.25 {
		t.Fatalf("left trigger = %v, want 0.25", got)
	}
	if got := analogTriggerValue(input, false); got != 0.75 {
		t.Fatalf("right trigger = %v, want 0.75", got)
	}
}
