package configuration

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/services"
)

// ModelProps wires the configuration editors to the app without importing the
// app model. Every callback reads live app state.
type ModelProps struct {
	CX           *core.Scope
	State        *core.Signal[*State]
	Protocol     func() services.ProtocolSession
	DeviceName   func() string
	Input        *services.InputService
	Capabilities func() *services.ControllerCapabilities
	Layout       func() Layout
	Section      func() Section
}

// Model owns the configuration editor state and the transient input used by
// the analog, button-capture and rumble previews.
type Model struct {
	cx *core.Scope

	state *core.Signal[*State]

	protocol     func() services.ProtocolSession
	deviceNameFn func() string
	input        *services.InputService

	capabilitiesFn func() *services.ControllerCapabilities
	layoutFn       func() Layout
	sectionFn      func() Section

	configurationToken uint64

	sliderEpoch    uint64
	sliderVersions map[string]uint64
	sliderTimers   map[string]*time.Timer

	stickInput  *core.Signal[stickInputState]
	stickStop   func()
	stickGameID int
	stickEpoch  uint64

	buttonStop   func()
	buttonGameID int
	buttonEpoch  uint64
}

// NewModel creates the configuration model and its live-input signal.
func NewModel(props ModelProps) *Model {
	return &Model{
		cx:             props.CX,
		state:          props.State,
		protocol:       props.Protocol,
		deviceNameFn:   props.DeviceName,
		input:          props.Input,
		capabilitiesFn: props.Capabilities,
		layoutFn:       props.Layout,
		sectionFn:      props.Section,
		stickInput:     core.NewSignal(props.CX, stickInputState{}),
		stickGameID:    -1,
		buttonGameID:   -1,
	}
}

func (m *Model) deviceName() string {
	if m.deviceNameFn == nil {
		return "?"
	}
	return m.deviceNameFn()
}

func (m *Model) capabilities() *services.ControllerCapabilities {
	if m.capabilitiesFn == nil {
		return &services.ControllerCapabilities{}
	}
	caps := m.capabilitiesFn()
	if caps == nil {
		return &services.ControllerCapabilities{}
	}
	return caps
}

func (m *Model) layout() Layout {
	if m.layoutFn == nil {
		return LayoutXbox
	}
	return m.layoutFn()
}

func (m *Model) section() Section {
	if m.sectionFn == nil {
		return SectionSticks
	}
	return m.sectionFn()
}

// StopTracking ends every animation frame and pending slider commit owned by
// the configuration UI.
func (m *Model) StopTracking() {
	m.StopStickTracking()
	m.StopButtonCapture()
	m.stopSliderCommits()
}

// StopButtonCapture is the public entry point used when the app leaves the
// configuration section.
func (m *Model) StopButtonCapture() {
	m.stopButtonCapture()
}
