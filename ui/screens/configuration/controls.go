package configuration

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	"github.com/operaodev/gopad/ui/icons"
)

func (m *Model) Footer(state *State, section Section) core.Node {
	const (
		footerID    = "config-footer"
		resetID     = "config-reset"
		saveID      = "config-save"
		innerClass  = "mx-auto flex w-full max-w-6xl items-center justify-end gap-3"
		statusClass = "mr-auto text-sm "
	)
	dirty := m.Dirty(section)
	valid := m.Valid(section)
	status := ""
	statusColor := textMutedClass
	switch {
	case state.Saving:
		status = locales.ConfigSaving(m.cx)
	case state.Error != "":
		status = state.Error
		statusColor = textDangerClass
	case !valid:
		status = locales.ConfigInvalid(m.cx)
		statusColor = textDangerClass
	case state.Message == "saved":
		status = locales.ConfigSaved(m.cx)
		statusColor = textSuccessClass
	case dirty:
		status = locales.ConfigUnsaved(m.cx)
	}
	return core.View{
		TestID: footerID,
		Class:  footerClass,
		Children: []core.Node{
			core.View{
				Class: innerClass,
				Children: []core.Node{
					core.Text{
						Class:       statusClass + statusColor,
						ContentFunc: func() string { return status },
					},
					m.configActionButton(resetID, locales.ConfigReset(m.cx), false, !dirty || state.Saving, func() { m.ResetSection(section) }),
					m.configActionButton(saveID, locales.ConfigSave(m.cx), true, !dirty || !valid || state.Saving, func() { m.Save(section) }),
				},
			},
		},
	}
}

func (m *Model) configDangerActionButton(testID, label string, press func()) core.Node {
	return base.Button{
		TestID: testID,
		Class:  configActionDangerClass,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

func (m *Model) configActionButton(testID, label string, primary, disabled bool, press func()) core.Node {
	class := configActionClass
	if primary {
		class = configActionPrimaryClass
	}
	if disabled {
		class += " " + disabledClass
	}
	return base.Button{
		TestID: testID,
		Class:  class,
		Disabled: func() bool {
			return disabled
		},
		Label: label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

// configAnalogCard is configCard with its heading centered, as the analog
// editors place their stick or trigger under it.
func (m *Model) configAnalogCard(title, subtitle string, children ...core.Node) core.Node {
	const (
		cardClass   = panelClass + " flex flex-col gap-4 p-4 md:p-5"
		headerClass = "flex flex-col items-center gap-1 text-center"
	)
	return core.View{
		Class: cardClass,
		Children: append([]core.Node{
			core.View{
				Class: headerClass,
				Children: []core.Node{
					core.Text{
						Class:       sectionTitleClass,
						ContentFunc: func() string { return title },
					},
					core.Show{
						When: func() bool { return subtitle != "" },
						Then: func(*core.Scope) core.Node {
							return core.Text{
								Class:       mutedTextClass,
								ContentFunc: func() string { return subtitle },
							}
						},
					},
				},
			},
		}, children...),
	}
}

func (m *Model) configCard(title, subtitle string, children ...core.Node) core.Node {
	return m.configCardTrailing(title, subtitle, nil, children...)
}

// configCardTrailing is configCard with a node at the right of its heading.
func (m *Model) configCardTrailing(title, subtitle string, trailing core.Node, children ...core.Node) core.Node {
	const (
		cardClass   = panelClass + " flex flex-col gap-4 p-4 md:p-5"
		headerClass = "flex flex-col gap-1"
	)
	header := core.View{
		Class: headerClass,
		Children: []core.Node{
			core.Text{
				Class:       sectionTitleClass,
				ContentFunc: func() string { return title },
			},
			core.Show{
				When: func() bool { return subtitle != "" },
				Then: func(*core.Scope) core.Node {
					return core.Text{
						Class:       mutedTextClass,
						ContentFunc: func() string { return subtitle },
					}
				},
			},
		},
	}
	var heading core.Node = header
	if trailing != nil {
		heading = core.View{
			Class: "flex items-start justify-between gap-3",
			Children: []core.Node{
				core.View{
					Class:    "min-w-0 flex-1 " + headerClass,
					Children: header.Children,
				},
				trailing,
			},
		}
	}
	return core.View{
		Class:    cardClass,
		Children: append([]core.Node{heading}, children...),
	}
}

func (m *Model) configSlider(testID, label string, value float64, min, max, step float64, format func(float64) string, onChange func(float64)) core.Node {
	const (
		rootClass   = "flex flex-col gap-2"
		headerClass = "flex items-center justify-between gap-3"
	)
	local := core.NewSignal(m.cx, value)
	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				Class: headerClass,
				Children: []core.Node{
					core.Text{
						Class:       rowTitleClass,
						ContentFunc: func() string { return label },
					},
					core.Text{
						Class:       badgeClass,
						ContentFunc: func() string { return format(local.Get()) },
					},
				},
			},
			ui.Slider{
				TestID:    testID,
				Label:     label,
				Value:     local.Get,
				Min:       min,
				Max:       max,
				Step:      step,
				ValueText: format,
				Style: core.Style{
					Width: core.Pct(100),
				},
				OnChange: func(value float64) {
					local.Set(value)
					m.scheduleSliderCommit(testID, func() { onChange(value) })
				},
			},
		},
	}
}

// configRangeSlider edits a low/high pair on one track, as KeyLinker does for
// a stick's or trigger's effective range. Low maps to Center and high maps to
// 100 - Range.
func (m *Model) configRangeSlider(testID string, low, high float64, format func(float64) string, onChange func(low, high float64)) core.Node {
	const (
		rootClass   = "flex flex-col gap-2"
		headerClass = "flex items-center justify-between gap-3"
		valuesClass = "flex items-center gap-2"
	)
	local := core.NewSignal(m.cx, configRangeValue{Low: low, High: high})
	commit := func(next configRangeValue) {
		local.Set(next)
		m.scheduleSliderCommit(testID, func() {
			current := local.Get()
			onChange(current.Low, current.High)
		})
	}
	centerLabel := locales.ConfigCenter(m.cx)
	rangeLabel := locales.ConfigRange(m.cx)
	label := centerLabel + " / " + rangeLabel
	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				Class: headerClass,
				Children: []core.Node{
					core.Text{
						Class:       rowTitleClass,
						ContentFunc: func() string { return label },
					},
					core.View{
						Class: valuesClass,
						Children: []core.Node{
							core.Text{
								Class:       badgeClass,
								ContentFunc: func() string { return format(local.Get().Low) },
							},
							core.Text{
								Class:       badgeClass,
								ContentFunc: func() string { return format(local.Get().High) },
							},
						},
					},
				},
			},
			ui.Slider{
				TestID:    testID,
				Label:     label,
				LowLabel:  centerLabel,
				HighLabel: rangeLabel,
				Value:     func() float64 { return local.Get().Low },
				High:      func() float64 { return local.Get().High },
				OnChange: func(value float64) {
					next := local.Get()
					next.Low = value
					commit(next)
				},
				OnHighChange: func(value float64) {
					next := local.Get()
					next.High = value
					commit(next)
				},
				Min:       0,
				Max:       100,
				Step:      1,
				ValueText: format,
				Style: core.Style{
					Width: core.Pct(100),
				},
			},
		},
	}
}

type configRangeValue struct {
	Low  float64
	High float64
}

// scheduleSliderCommit applies a slider's value after the gesture settles. The
// slider's local signal keeps dragging smooth; updating the whole editor on
// every pointer move would remount the slider and cancel the drag.
func (m *Model) scheduleSliderCommit(key string, apply func()) {
	if m.sliderVersions == nil {
		m.sliderVersions = map[string]uint64{}
	}
	if m.sliderTimers == nil {
		m.sliderTimers = map[string]*time.Timer{}
	}
	m.sliderVersions[key]++
	version := m.sliderVersions[key]
	epoch := m.sliderEpoch
	if timer := m.sliderTimers[key]; timer != nil {
		timer.Stop()
	}
	m.sliderTimers[key] = time.AfterFunc(120*time.Millisecond, func() {
		m.cx.Post(func() {
			if epoch != m.sliderEpoch || m.sliderVersions[key] != version {
				return
			}
			delete(m.sliderVersions, key)
			delete(m.sliderTimers, key)
			apply()
		})
	})
}

func (m *Model) stopSliderCommits() {
	m.sliderEpoch++
	for key, timer := range m.sliderTimers {
		timer.Stop()
		delete(m.sliderTimers, key)
	}
	clear(m.sliderVersions)
}

func (m *Model) configSwitch(testID, label string, value bool, onChange func(bool)) core.Node {
	const (
		rowClass   = "flex items-center justify-between gap-3 " + fieldRowClass + " px-3 py-2"
		trackBase  = "flex h-6 w-11 shrink-0 items-center rounded-full p-0.5 transition-colors "
		knobClass  = switchKnobClass
		knobWidth  = 20
		knobHeight = 20
	)
	trackClass := func() string {
		if value {
			return trackBase + "justify-end " + accentFillClass
		}
		return trackBase + "justify-start " + trackOffClass
	}
	return core.View{
		Class: rowClass,
		Children: []core.Node{
			core.Text{
				Class:       bodyTextClass,
				ContentFunc: func() string { return label },
			},
			core.View{
				TestID:    testID,
				Role:      core.RoleSwitch,
				Label:     label,
				Checked:   func() bool { return value },
				ClassFunc: trackClass,
				Style: core.Style{
					Width:  core.Pt(44),
					Height: core.Pt(24),
				},
				OnPress: func(core.PressEvent) {
					onChange(!value)
				},
				Children: []core.Node{
					core.View{
						Class: knobClass,
						Style: core.Style{
							Width:  core.Pt(knobWidth),
							Height: core.Pt(knobHeight),
						},
					},
				},
			},
		},
	}
}

func (m *Model) configCircle(testID, label string, selected bool, press func()) core.Node {
	const (
		baseClass     = "flex size-14 shrink-0 flex-col items-center justify-center rounded-full border text-xs font-semibold "
		selectedClass = "flex size-14 shrink-0 flex-col items-center justify-center rounded-full border text-xs font-semibold "
		labelClass    = "max-w-12 truncate"
	)
	class := baseClass + "transition-colors " + optionSurfaceClass
	if selected {
		class = selectedClass + optionSelectedClass + " " + selectedRing3Class
	}
	return base.Button{
		TestID: testID,
		Class:  class,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				Class:       labelClass,
				ContentFunc: func() string { return label },
			},
		},
	}
}

func (m *Model) configMiniButton(testID, label string, press func()) core.Node {
	return base.Button{
		TestID: testID,
		Class:  chipClass,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return label },
			},
		},
	}
}

func (m *Model) configIconButton(testID, label string, icon *core.SVG, press func()) core.Node {
	const iconClass = "size-4"
	return base.Button{
		TestID: testID,
		Class:  iconButtonClass,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   icon,
			},
		},
	}
}

func (m *Model) configKeyPalette(prefix string, keys []services.Button, current services.Button, onPick func(services.Button)) core.Node {
	const paletteClass = "flex flex-wrap gap-2"
	children := make([]core.Node, 0, len(keys))
	for _, key := range keys {
		key := key
		children = append(children, m.configKeyButton(
			fmt.Sprintf("%s-%d", prefix, keyNumber(key)),
			keyName(key),
			key,
			key == current,
			func() { onPick(key) },
		))
	}
	return core.View{
		Class:    paletteClass,
		Children: children,
	}
}

func (m *Model) configKeyButton(testID, label string, key services.Button, selected bool, press func()) core.Node {
	const (
		baseClass     = "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-semibold " + optionSurfaceClass
		selectedClass = "flex size-11 items-center justify-center rounded-full px-1 text-[11px] font-bold " + accentFillClass + " " + textOnAccentClass + " " + selectedRing3Class
		iconClass     = "size-6"
		labelClass    = "truncate"
	)
	class := baseClass
	if selected {
		class = selectedClass
	}
	var children []core.Node
	if icon := icons.ControllerSource(key); icon != nil {
		children = append(children, core.Icon{
			Class: iconClass,
			SVG:   icon,
		})
	} else {
		children = append(children, core.Text{
			Class:       labelClass,
			ContentFunc: func() string { return label },
		})
	}
	return base.Button{
		TestID: testID,
		Class:  class,
		Label:  label,
		OnPress: func(core.PressEvent) {
			press()
		},
		Children: children,
	}
}

func (m *Model) configSectionHeading(icon *core.SVG, title, detail string) core.Node {
	const (
		rootClass    = "flex items-center gap-3"
		iconBoxClass = "flex size-10 items-center justify-center rounded-full " + accentSoftClass + " " + textAccentClass
		iconClass    = "size-5"
		textClass    = "flex min-w-0 flex-col gap-0.5"
	)
	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.View{
				Class: iconBoxClass,
				Children: []core.Node{
					core.Icon{
						Class: iconClass,
						SVG:   icon,
					},
				},
			},
			core.View{
				Class: textClass,
				Children: []core.Node{
					core.Text{
						Class:       sectionHeadingClass,
						ContentFunc: func() string { return title },
					},
					core.Text{
						Class:       mutedTextClass,
						ContentFunc: func() string { return detail },
					},
				},
			},
		},
	}
}

func (m *Model) loadingCard(message string) core.Node {
	const (
		cardClass = panelClass + " flex items-center gap-3 p-5"
		iconClass = "size-5 " + textAccentClass
	)
	return core.View{
		Class: cardClass,
		Children: []core.Node{
			core.Icon{
				Class: iconClass,
				SVG:   lucide.LoaderCircle(),
			},
			core.Text{
				Class:       mutedTextClass,
				ContentFunc: func() string { return message },
			},
		},
	}
}
