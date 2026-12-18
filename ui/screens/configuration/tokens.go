package configuration

import "github.com/operaodev/gopad/ui/theme"

// Style tokens shared with the app's other screens.
const (
	textPrimaryClass  = theme.TextPrimary
	textMutedClass    = theme.TextMuted
	textAccentClass   = theme.TextAccent
	textDangerClass   = theme.TextDanger
	textSuccessClass  = theme.TextSuccess
	textOnAccentClass = theme.TextOnAccent

	borderClass   = theme.Border
	rowHoverClass = theme.RowHover

	accentSoftClass = theme.AccentSoft
	accentFillClass = theme.AccentFill
	trackOffClass   = theme.TrackOff
	switchKnobClass = theme.SwitchKnob
	disabledClass   = theme.Disabled

	selectedRing2Class = theme.SelectedRing2
	selectedRing3Class = theme.SelectedRing3

	sectionTitleClass   = theme.SectionTitle
	rowTitleClass       = theme.RowTitle
	bodyTextClass       = theme.BodyText
	mutedTextClass      = theme.MutedText
	sectionLabelClass   = theme.SectionLabel
	sectionHeadingClass = theme.SectionHeading

	panelClass    = theme.Panel
	fieldRowClass = theme.FieldRow
	footerClass   = theme.Footer
	badgeClass    = theme.Badge

	configActionClass        = theme.ConfigAction
	configActionPrimaryClass = theme.ConfigActionPrimary
	configActionDangerClass  = "rounded-lg border border-danger-border px-4 py-2 text-sm font-semibold " + textDangerClass + " hover:bg-danger-hover"
	iconButtonClass          = theme.IconButton
	chipClass                = theme.Chip

	optionSurfaceClass  = theme.OptionSurface
	optionSelectedClass = theme.OptionSelected

	onColorTextClass = theme.OnColorText
)

var stickDotRimColor = theme.StickDotRim
