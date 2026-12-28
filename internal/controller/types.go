package controller

import "time"

// Button identifies a physical, remappable or macro button in a
// backend-neutral vocabulary. Backends map their wire codes to these names.
type Button string

const (
	ButtonA Button = "A"
	ButtonB Button = "B"
	ButtonX Button = "X"
	ButtonY Button = "Y"

	ButtonUp    Button = "Up"
	ButtonDown  Button = "Down"
	ButtonLeft  Button = "Left"
	ButtonRight Button = "Right"

	ButtonL1 Button = "L1"
	ButtonL2 Button = "L2"
	ButtonL3 Button = "L3"
	ButtonR1 Button = "R1"
	ButtonR2 Button = "R2"
	ButtonR3 Button = "R3"

	ButtonPlus  Button = "Plus"
	ButtonMinus Button = "Minus"

	ButtonHome   Button = "Key0x11"
	ButtonL3D    Button = "Key0x12"
	ButtonR3D    Button = "Key0x13"
	ButtonL4     Button = "Key0x14"
	ButtonR4     Button = "Key0x15"
	ButtonL5     Button = "Key0x16"
	ButtonR5     Button = "Key0x17"
	ButtonML     Button = "Key0x18"
	ButtonMR     Button = "Key0x19"
	ButtonSensor Button = "Key0xDC"
	ButtonNone   Button = "Key0x00"
)

// AnalogCurve is one response curve as [x1, y1, x2, y2] in a 0..255 grid.
type AnalogCurve [4]byte

var (
	AnalogCurveDefault = AnalogCurve{85, 85, 170, 170}
	AnalogCurveQuick   = AnalogCurve{35, 35, 136, 204}
	AnalogCurveSlow    = AnalogCurve{35, 35, 219, 145}
	AnalogCurveSmooth  = AnalogCurve{142, 142, 220, 157}
	AnalogCurveFine    = AnalogCurve{67, 67, 72, 106}
)

// Valid reports whether the control points are ordered and the response starts
// at zero.
func (c AnalogCurve) Valid() bool {
	x1, y1, x2, y2 := c[0], c[1], c[2], c[3]
	if x1 > x2 || y1 > y2 {
		return false
	}
	return x1 != 0 || y1 == 0
}

type JoystickSide struct {
	Center   byte
	Range    byte
	Curve    AnalogCurve
	ReverseX bool
	ReverseY bool
}

type Joysticks struct {
	Left     JoystickSide
	Right    JoystickSide
	Exchange bool
}

func (j *Joysticks) SectionID() SectionID { return SectionSticks }
func (j *Joysticks) Clone() Value {
	out := *j
	return &out
}

type TriggerSide struct {
	Center byte
	Range  byte
	Curve  AnalogCurve
}

type Triggers struct {
	Left     TriggerSide
	Right    TriggerSide
	Exchange bool
}

func (t *Triggers) SectionID() SectionID { return SectionTriggers }
func (t *Triggers) Clone() Value {
	out := *t
	return &out
}

type ButtonMappingEntry struct {
	Input  Button
	Output Button
}

// ButtonMapping keeps physical order because the controller protocol is
// positional.
type ButtonMapping struct {
	Entries []ButtonMappingEntry
}

func (m *ButtonMapping) SectionID() SectionID { return SectionButtons }
func (m *ButtonMapping) Clone() Value {
	out := *m
	out.Entries = append([]ButtonMappingEntry(nil), m.Entries...)
	return &out
}

type TurboMode string

const (
	TurboModeOff    TurboMode = "off"
	TurboModeManual TurboMode = "manual"
	TurboModeAuto   TurboMode = "auto"
)

type TurboSpeed byte

const (
	TurboSpeedMin    TurboSpeed = 1
	TurboSpeedMax    TurboSpeed = 30
	TurboSpeedSlow   TurboSpeed = 10
	TurboSpeedMedium TurboSpeed = 20
	TurboSpeedQuick  TurboSpeed = 30
)

type TurboMappingEntry struct {
	Button Button
	Mode   TurboMode
}

type TurboMapping struct {
	Entries []TurboMappingEntry
	Speed   TurboSpeed
}

func (m *TurboMapping) SectionID() SectionID { return SectionTurbo }
func (m *TurboMapping) Clone() Value {
	out := *m
	out.Entries = append([]TurboMappingEntry(nil), m.Entries...)
	return &out
}

type Motor struct {
	Percent float64
}

type Vibration struct {
	Motors           []Motor
	ShutdownAfter    time.Duration
	ShutdownInfinite bool
}

func (v *Vibration) SectionID() SectionID { return SectionVibration }
func (v *Vibration) Clone() Value {
	out := *v
	out.Motors = append([]Motor(nil), v.Motors...)
	return &out
}

type RGB struct {
	R uint8
	G uint8
	B uint8
}

type Lighting struct {
	Color      RGB
	Breathing  bool
	Brightness uint8
	Speed      uint16
}

type LightingZones struct {
	Entries []Lighting
}

func (z *LightingZones) SectionID() SectionID { return SectionLighting }
func (z *LightingZones) Clone() Value {
	out := *z
	out.Entries = append([]Lighting(nil), z.Entries...)
	return &out
}

type StickDirection uint8

const (
	StickNeutral StickDirection = iota
	StickUp
	StickUpRight
	StickRight
	StickDownRight
	StickDown
	StickDownLeft
	StickLeft
	StickUpLeft
)

type MacroStep struct {
	Duration   time.Duration
	Pause      time.Duration
	Buttons    []Button
	LeftStick  StickDirection
	RightStick StickDirection
}

type Macro struct {
	Loop   bool
	Repeat time.Duration
	Steps  []MacroStep
}

type MacroSlot struct {
	Slot   int
	Button Button
	Macro  Macro
}

func (s *MacroSlot) SectionID() SectionID { return SectionMacros }
func (s *MacroSlot) Clone() Value {
	out := *s
	out.Macro = cloneMacro(s.Macro)
	return &out
}

type Macros struct {
	Entries []MacroSlot
}

func (m *Macros) SectionID() SectionID { return SectionMacros }
func (m *Macros) Clone() Value {
	out := *m
	out.Entries = make([]MacroSlot, len(m.Entries))
	for i, entry := range m.Entries {
		out.Entries[i] = MacroSlot{Slot: entry.Slot, Button: entry.Button, Macro: cloneMacro(entry.Macro)}
	}
	return &out
}

func cloneMacro(in Macro) Macro {
	out := in
	out.Steps = make([]MacroStep, len(in.Steps))
	for i, step := range in.Steps {
		out.Steps[i] = MacroStep{
			Duration:   step.Duration,
			Pause:      step.Pause,
			Buttons:    append([]Button(nil), step.Buttons...),
			LeftStick:  step.LeftStick,
			RightStick: step.RightStick,
		}
	}
	return out
}
