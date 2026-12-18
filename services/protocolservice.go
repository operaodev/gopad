package services

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrNotConnected is returned when a protocol operation needs a connected
// controller.
var ErrNotConnected = errors.New("no controller connected")

// Button identifies a controller button independently of the wire protocol.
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

	ButtonHome   Button = "Home"
	ButtonL3D    Button = "L3D"
	ButtonR3D    Button = "R3D"
	ButtonL4     Button = "L4"
	ButtonR4     Button = "R4"
	ButtonL5     Button = "L5"
	ButtonR5     Button = "R5"
	ButtonML     Button = "ML"
	ButtonMR     Button = "MR"
	ButtonSensor Button = "Sensor"
	ButtonNone   Button = "None"
)

// ButtonMappingEntry maps one physical input button to its output button.
type ButtonMappingEntry struct {
	Input  Button
	Output Button
}

// ButtonMapping is the ordered Change Key table.
type ButtonMapping struct {
	Entries []ButtonMappingEntry
}

// AnalogCurve is one response curve as [x1, y1, x2, y2] in a 0..255 grid.
// The response runs from (0, 0) through both points to (255, 255).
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

// JoystickSide is one side of the stick profile.
type JoystickSide struct {
	Center   byte
	Range    byte
	Curve    AnalogCurve
	ReverseX bool
	ReverseY bool
}

// Joysticks is the persistent stick configuration.
type Joysticks struct {
	Left     JoystickSide
	Right    JoystickSide
	Exchange bool
}

// TriggerSide is one side of the trigger profile.
type TriggerSide struct {
	Center byte
	Range  byte
	Curve  AnalogCurve
}

// Triggers is the persistent trigger configuration.
type Triggers struct {
	Left     TriggerSide
	Right    TriggerSide
	Exchange bool
}

// TurboMode is the rapid-fire mode assigned to one button.
type TurboMode string

const (
	TurboModeOff    TurboMode = "off"
	TurboModeManual TurboMode = "manual"
	TurboModeAuto   TurboMode = "auto"
)

// TurboSpeed is the rapid-fire rate.
type TurboSpeed byte

const (
	TurboSpeedMin TurboSpeed = 1
	TurboSpeedMax TurboSpeed = 30

	TurboSpeedSlow   TurboSpeed = 10
	TurboSpeedMedium TurboSpeed = 20
	TurboSpeedQuick  TurboSpeed = 30
)

// TurboMappingEntry is the turbo mode assigned to one supported button.
type TurboMappingEntry struct {
	Button Button
	Mode   TurboMode
}

// TurboMapping is the turbo configuration.
type TurboMapping struct {
	Entries []TurboMappingEntry
	Speed   TurboSpeed
}

// RGB is a lighting color.
type RGB struct {
	R uint8
	G uint8
	B uint8
}

// Lighting is one lighting zone configuration.
type Lighting struct {
	Color      RGB
	Breathing  bool
	Brightness uint8
	Speed      uint16
}

// LightingZones is the lighting configuration for every zone.
type LightingZones struct {
	Entries []Lighting
}

// Motor is one vibration motor intensity.
type Motor struct {
	Percent float64
}

// Vibration is the motor intensity and inactivity shutdown configuration.
type Vibration struct {
	Motors           []Motor
	ShutdownAfter    time.Duration
	ShutdownInfinite bool
}

// StickDirection is one of the eight analog directions, or Neutral.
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

// MacroStep is one logical macro event: buttons and stick directions are held
// for Duration, then released and the sequence waits Pause.
type MacroStep struct {
	Duration   time.Duration
	Pause      time.Duration
	Buttons    []Button
	LeftStick  StickDirection
	RightStick StickDirection
}

// Macro is one on-device macro.
type Macro struct {
	Loop   bool
	Repeat time.Duration
	Steps  []MacroStep
}

// MacroSlot binds a macro to its button-backed slot.
type MacroSlot struct {
	Button Button
	Macro  Macro
}

// Macros is every macro reported by the controller.
type Macros struct {
	Entries []MacroSlot
}

// MacroSlotName returns the conventional name for macro slot 0..7.
func MacroSlotName(slot int) string {
	switch slot {
	case 0, 1, 2, 3, 4, 5:
		return fmt.Sprintf("M%d", slot+1)
	case 6:
		return "ML"
	case 7:
		return "MR"
	default:
		return fmt.Sprintf("macro-%d", slot)
	}
}

// MacroSlotButton returns the button that identifies a macro slot. Slots 0..3
// map to A, B, X and Y; extra firmware slots have no editable button id.
func MacroSlotButton(slot int) Button {
	switch slot {
	case 0:
		return ButtonA
	case 1:
		return ButtonB
	case 2:
		return ButtonX
	case 3:
		return ButtonY
	default:
		return ""
	}
}

// ControllerCapabilities describes what a connected controller exposes.
type ControllerCapabilities struct {
	Protocol Protocol

	VID     string
	PID     string
	Model   int
	Version string

	JoystickLeft  bool
	JoystickRight bool
	Joystick3D    bool

	TriggerLeft  bool
	TriggerRight bool

	Buttons   []Button
	ChangeKey bool

	MotorCount int

	MacroSlots   int
	MacroSlotIDs []int
	MacroNames   []string

	LightZones int

	Turbo     bool
	TurboKeys []Button

	Gyroscope bool
	EQ        bool
	NFC       bool
	NFCZones  int
}

// ControllerConfig is the full controller configuration. A nil section means
// "leave this setting unchanged" when passed to ApplyConfig.
type ControllerConfig struct {
	Buttons   *ButtonMapping
	Sticks    *Joysticks
	Triggers  *Triggers
	Turbo     *TurboMapping
	Vibration *Vibration
	Lights    []Lighting
	Macros    []MacroSlot
}

// FirmwareStatus is the controller's firmware compared with the latest
// published release. Checking it queries the vendor service, so it is separate
// from the local capabilities read.
type FirmwareStatus struct {
	Latest  string
	Updated bool
}

// ProtocolSession is a live configuration session for one controller protocol.
// Implementations are selected from the device's detected Protocol.
type ProtocolSession interface {
	Capabilities(ctx context.Context) (*ControllerCapabilities, error)
	FirmwareStatus(ctx context.Context) (*FirmwareStatus, error)
	ReadConfig(ctx context.Context) (*ControllerConfig, error)
	ApplyConfig(ctx context.Context, cfg ControllerConfig) error
	Close() error
}

// RawRequester is an optional escape hatch for diagnostics and reverse
// engineering. Callers must know the protocol's opcode and payload.
type RawRequester interface {
	RawRequest(ctx context.Context, opcode byte, payload []byte) ([]byte, error)
}

// protocolOpener builds the session for a detected protocol.
type protocolOpener func(context.Context, *trackedDevice) (ProtocolSession, error)

// protocolOpeners is the protocol registry. Each protocol implementation
// registers its opener from its own file so this package stays protocol
// agnostic.
var protocolOpeners = map[Protocol]protocolOpener{}

// registerProtocol adds a protocol implementation to the registry.
func registerProtocol(protocol Protocol, opener protocolOpener) {
	protocolOpeners[protocol] = opener
}

// OpenProtocol opens a configuration session for the connected controller.
// The implementation is chosen from the detected protocol.
func (s *DeviceService) OpenProtocol(ctx context.Context) (ProtocolSession, error) {
	s.mu.RLock()
	closed := s.closed
	connected := s.connected
	s.mu.RUnlock()

	if closed {
		return nil, ErrServiceClosed
	}
	if connected == nil {
		return nil, ErrNotConnected
	}

	opener, ok := protocolOpeners[connected.info.Protocol]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedProtocol, connected.info.Protocol)
	}

	s.closeProtocol()
	session, err := opener(ctx, connected)
	if err != nil {
		return nil, err
	}

	s.protocolMu.Lock()
	s.protocol = session
	s.protocolMu.Unlock()
	return session, nil
}

// closeProtocol closes the active protocol session, if any.
func (s *DeviceService) closeProtocol() {
	s.protocolMu.Lock()
	session := s.protocol
	s.protocol = nil
	s.protocolMu.Unlock()
	if session != nil {
		_ = session.Close()
	}
}
