// Package controller defines the backend-independent contract for reading and
// writing gamepad configuration. Protocol adapters implement Session; GoPad's
// UI only depends on this package.
package controller

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// SectionID identifies one independent, saveable configuration section.
type SectionID string

const (
	SectionSticks    SectionID = "sticks"
	SectionTriggers  SectionID = "triggers"
	SectionButtons   SectionID = "buttons"
	SectionVibration SectionID = "vibration"
	SectionTurbo     SectionID = "turbo"
	SectionLighting  SectionID = "lighting"
	SectionMacros    SectionID = "macros"
)

// Sections returns every section in presentation order.
func Sections() []SectionID {
	return []SectionID{
		SectionSticks,
		SectionTriggers,
		SectionButtons,
		SectionLighting,
		SectionVibration,
		SectionTurbo,
		SectionMacros,
	}
}

// Value carries the editable value of one section. Adapters and the UI only
// exchange Values, so only the section that changed is written.
type Value interface {
	SectionID() SectionID
	Clone() Value
}

// Session is the contract every controller configuration backend implements.
// A backend that adds a new implementation of the existing sections requires
// no changes in GoPad's UI or configuration model.
type Session interface {
	Info(ctx context.Context) (Info, error)
	Capabilities(ctx context.Context) (*Capabilities, error)
	ReadSections(ctx context.Context, sections []SectionID) ([]Value, error)
	Write(ctx context.Context, value Value) error
	FirmwareStatus(ctx context.Context) (*FirmwareStatus, error)
	Close() error
}

// Info is the connected controller identity.
type Info struct {
	VID     string
	PID     string
	Model   int
	Version string
	Sensor  bool
}

// FirmwareStatus compares the controller firmware with the latest release.
type FirmwareStatus struct {
	LatestVersion string
	Updated       bool
}

// MacroSlotInfo describes an available macro slot reported by the backend.
type MacroSlotInfo struct {
	ID       int
	Name     string
	Button   Button
	Writable bool
}

// Capabilities describe the identity and features of the connected
// controller. Identity fields are repeated here so the UI can share one
// snapshot for labels, layout detection and feature availability.
type Capabilities struct {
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
	MacroInfos   []MacroSlotInfo

	LightZones int

	Turbo     bool
	TurboKeys []Button

	Gyroscope bool
	EQ        bool
	NFC       bool
	NFCZones  int
}

// Supports reports whether the controller exposes the feature behind a
// section. Core sections are always offered.
func (c *Capabilities) Supports(section SectionID) bool {
	if c == nil {
		return section == SectionSticks || section == SectionTriggers || section == SectionButtons
	}
	switch section {
	case SectionSticks, SectionTriggers, SectionButtons:
		return true
	case SectionLighting:
		return c.LightZones > 0
	case SectionVibration:
		return c.MotorCount > 0
	case SectionTurbo:
		return c.Turbo
	case SectionMacros:
		return len(c.WritableMacroSlots()) > 0
	default:
		return false
	}
}

// WritableMacroSlots returns the IDs of macro slots the backend can write.
func (c *Capabilities) WritableMacroSlots() []int {
	if c == nil {
		return nil
	}
	if len(c.MacroInfos) > 0 {
		out := make([]int, 0, len(c.MacroInfos))
		for _, info := range c.MacroInfos {
			if info.Writable && info.Button != "" {
				out = append(out, info.ID)
			}
		}
		return out
	}
	// Legacy capability snapshots may only populate names or slot IDs.
	if len(c.MacroNames) > 0 {
		out := make([]int, 0, len(c.MacroNames))
		for _, name := range c.MacroNames {
			if slot, ok := macroSlotFromName(name); ok {
				out = append(out, slot)
			}
		}
		return out
	}
	if len(c.MacroSlotIDs) > 0 {
		return append([]int(nil), c.MacroSlotIDs...)
	}
	if c.MacroSlots > 0 {
		out := make([]int, 0, c.MacroSlots)
		for slot := 0; slot < c.MacroSlots && slot < 8; slot++ {
			out = append(out, slot)
		}
		return out
	}
	return nil
}

func macroSlotFromName(name string) (int, bool) {
	switch name {
	case "M1":
		return 0, true
	case "M2":
		return 1, true
	case "M3":
		return 2, true
	case "M4":
		return 3, true
	case "M5":
		return 4, true
	case "M6":
		return 5, true
	case "ML":
		return 6, true
	case "MR":
		return 7, true
	default:
		return 0, false
	}
}

// ErrorKind categorizes backend failures so the UI does not inspect protocol
// error strings.
type ErrorKind string

const (
	KindNotConnected ErrorKind = "not_connected"
	KindUnsupported  ErrorKind = "unsupported"
	KindBusy         ErrorKind = "busy"
	KindInvalid      ErrorKind = "invalid"
	KindTimeout      ErrorKind = "timeout"
	KindInternal     ErrorKind = "internal"
)

// Error is a contract error with a stable kind and an underlying cause.
type Error struct {
	Kind ErrorKind
	Op   string
	Err  error
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Op != "" && e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Op, e.Err)
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Kind)
}

func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Is(target error) bool {
	var other *Error
	return errors.As(target, &other) && other.Kind == e.Kind
}

// Wrap classifies an error under a kind and operation.
func Wrap(kind ErrorKind, op string, err error) error {
	if err == nil {
		return nil
	}
	return &Error{Kind: kind, Op: op, Err: err}
}

// KindOf returns the classified kind of err, defaulting to internal.
func KindOf(err error) ErrorKind {
	if err == nil {
		return ""
	}
	var contractErr *Error
	if errors.As(err, &contractErr) {
		return contractErr.Kind
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return KindTimeout
	}
	if errors.Is(err, context.Canceled) {
		return KindTimeout
	}
	return KindInternal
}

// ErrNotConnected is returned when no session is available.
var ErrNotConnected = Wrap(KindNotConnected, "session", errors.New("no controller connected"))

// MaxMacroSteps and timing limits are part of the contract so editors can
// adapt without knowing the active protocol.
const (
	MaxMacroSteps      = 16
	MinMacroDuration   = 20 * time.Millisecond
	MacroTimeIncrement = 5 * time.Millisecond
	MaxMacroDuration   = 65535 * 5 * time.Millisecond
	MinMacroRepeat     = 5 * time.Millisecond
	MaxMacroRepeat     = 4095 * 5 * time.Millisecond
)
