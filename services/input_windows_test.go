//go:build windows

package services

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/gamepad"
)

func TestSwitchProReportParsing(t *testing.T) {
	data := make([]byte, 49)
	data[0] = 0x30

	// A, B, X and Y live in byte 3.
	for face, want := range map[byte]gamepad.Button{
		0x08: gamepad.ButtonEast,  // A
		0x04: gamepad.ButtonSouth, // B
		0x02: gamepad.ButtonNorth, // X
		0x01: gamepad.ButtonWest,  // Y
	} {
		report := append([]byte(nil), data...)
		report[3] = face
		pad, ok := switchProPad(report)
		if !ok {
			t.Fatalf("face %#x: report rejected", face)
		}
		if pad.Buttons[want] != 1 {
			t.Fatalf("face %#x: button %v = %v, want 1", face, want, pad.Buttons[want])
		}
	}

	// L/R and ZL/ZR.
	report := append([]byte(nil), data...)
	report[3] = 0x40 | 0x80
	report[5] = 0x40 | 0x80
	pad, _ := switchProPad(report)
	for _, button := range []gamepad.Button{gamepad.ButtonLB, gamepad.ButtonRB, gamepad.ButtonLT, gamepad.ButtonRT} {
		if pad.Buttons[button] != 1 {
			t.Fatalf("button %v = %v, want 1", button, pad.Buttons[button])
		}
	}

	// D-pad bits.
	report = append([]byte(nil), data...)
	report[5] = 0x01 | 0x02 | 0x04 | 0x08
	pad, _ = switchProPad(report)
	for _, button := range []gamepad.Button{gamepad.ButtonDPadDown, gamepad.ButtonDPadUp, gamepad.ButtonDPadRight, gamepad.ButtonDPadLeft} {
		if pad.Buttons[button] != 1 {
			t.Fatalf("button %v = %v, want 1", button, pad.Buttons[button])
		}
	}

	// Sticks: left fully left, right fully up.
	report = append([]byte(nil), data...)
	report[6], report[7], report[8] = 0x00, 0x00, 0x80   // left x=0, y=2048
	report[9], report[10], report[11] = 0x00, 0xf8, 0xff // right x=2048, y=4095
	pad, _ = switchProPad(report)
	if math.Abs(float64(pad.Axes[gamepad.AxisLeftX]+1)) > 0.01 {
		t.Fatalf("left X = %v, want -1", pad.Axes[gamepad.AxisLeftX])
	}
	if math.Abs(float64(pad.Axes[gamepad.AxisLeftY])) > 0.01 {
		t.Fatalf("left Y = %v, want 0", pad.Axes[gamepad.AxisLeftY])
	}
	if math.Abs(float64(pad.Axes[gamepad.AxisRightX])) > 0.01 {
		t.Fatalf("right X = %v, want 0", pad.Axes[gamepad.AxisRightX])
	}
	if math.Abs(float64(pad.Axes[gamepad.AxisRightY]+1)) > 0.01 {
		t.Fatalf("right Y = %v, want -1 (up)", pad.Axes[gamepad.AxisRightY])
	}
}

func TestSwitchProReportRejectsOtherReports(t *testing.T) {
	if _, ok := switchProPad([]byte{0x21, 0x00}); ok {
		t.Fatal("0x21 report was accepted")
	}
	if _, ok := switchProPad(nil); ok {
		t.Fatal("empty report was accepted")
	}
}

func TestSwitchProMotionParsing(t *testing.T) {
	data := make([]byte, 49)
	data[0] = 0x30
	// All three samples carry the same raw rotation: 13371, -6686 and 3343.
	for _, offset := range []int{19, 31, 43} {
		writeInt16LE(data[offset:], 13371)
		writeInt16LE(data[offset+2:], -6686)
		writeInt16LE(data[offset+4:], 3343)
	}

	motion, ok := switchProMotion(data)
	if !ok {
		t.Fatal("motion report rejected")
	}
	// Raw -> degrees per second at 0.070 °/s per digit, rotated from Nintendo's
	// frame (x forward, y left, z up) to x right, y up, z toward the player.
	for axis, want := range map[string]struct{ got, want float64 }{
		"X": {float64(motion.GyroX), 6686 * 0.070},
		"Y": {float64(motion.GyroY), 3343 * 0.070},
		"Z": {float64(motion.GyroZ), -13371 * 0.070},
	} {
		if math.Abs(want.got-want.want) > 1 {
			t.Fatalf("gyro %s = %.1f, want %.1f", axis, want.got, want.want)
		}
	}

	if _, ok := switchProMotion(data[:48]); ok {
		t.Fatal("short motion report was accepted")
	}
	if _, ok := switchProMotion([]byte{0x21, 0x00}); ok {
		t.Fatal("non-0x30 motion report was accepted")
	}
}

func writeInt16LE(data []byte, value int16) {
	data[0] = byte(value)
	data[1] = byte(uint16(value) >> 8)
}

func TestHIDMotionCalibrationRemovesBias(t *testing.T) {
	source := &hidPadSource{}
	rest := ControllerMotion{GyroX: -31.8, GyroY: -23.1, GyroZ: -23.1}

	if got := source.calibrateMotion(rest); got != (ControllerMotion{}) {
		t.Fatalf("first sample = %+v, want zero", got)
	}
	var got ControllerMotion
	for range 80 {
		got = source.calibrateMotion(rest)
	}
	if math.Abs(float64(got.GyroX)) > 0.1 || math.Abs(float64(got.GyroY)) > 0.1 || math.Abs(float64(got.GyroZ)) > 0.1 {
		t.Fatalf("resting sample = %+v, want near zero", got)
	}

	moving := ControllerMotion{GyroX: rest.GyroX + 100, GyroY: rest.GyroY, GyroZ: rest.GyroZ}
	got = source.calibrateMotion(moving)
	if math.Abs(float64(got.GyroX-100)) > 0.5 {
		t.Fatalf("moving X = %.1f, want 100", got.GyroX)
	}
}
