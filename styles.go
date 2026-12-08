package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/ui/theme"
)

// Shared style tokens live in ui/theme; these aliases keep the app's screens
// reading with the short names they already use.
const (
	// Text colors.
	textPrimaryClass  = theme.TextPrimary
	textMutedClass    = theme.TextMuted
	textAccentClass   = theme.TextAccent
	textDangerClass   = theme.TextDanger
	textSuccessClass  = theme.TextSuccess
	textOnAccentClass = theme.TextOnAccent

	// Borders and dividers.
	borderClass        = theme.Border
	dividerColorClass  = theme.DividerColor
	dividerBorderClass = theme.DividerBorder

	// Surfaces.
	surfaceClass       = theme.Surface
	insetSurfaceClass  = theme.InsetSurface
	footerSurfaceClass = theme.FooterSurface
	selectedFillClass  = theme.SelectedFill
	accentSoftClass    = theme.AccentSoft
	accentFillClass    = theme.AccentFill
	trackOffClass      = theme.TrackOff
	switchKnobClass    = theme.SwitchKnob
	accentHoverClass   = theme.AccentHover
	rowHoverClass      = theme.RowHover
	hoverTextPrimary   = theme.HoverText
	disabledClass      = theme.Disabled

	// Selection.
	selectedBorderClass = theme.SelectedBorder
	selectedTextClass   = theme.SelectedText
	selectedRing2Class  = theme.SelectedRing2
	selectedRing3Class  = theme.SelectedRing3
	selectedRing4Class  = theme.SelectedRing4

	// Typography.
	pageTitleClass      = theme.PageTitle
	sectionTitleClass   = theme.SectionTitle
	cardTitleClass      = theme.CardTitle
	rowTitleClass       = theme.RowTitle
	bodyTextClass       = theme.BodyText
	mutedTextClass      = theme.MutedText
	smallMutedClass     = theme.SmallMuted
	sectionLabelClass   = theme.SectionLabel
	sectionHeadingClass = theme.SectionHeading
	dangerTitleClass    = theme.DangerTitle

	// Page containers.
	pageContentClass     = theme.PageContent
	pageContentWideClass = theme.PageContentWide
	pageContentFullClass = theme.PageContentFull

	// Surfaces and rows.
	cardClass          = theme.Card
	cardHeaderClass    = theme.CardHeader
	panelClass         = theme.Panel
	fieldRowClass      = theme.FieldRow
	textInputClass     = theme.TextInput
	readonlyInputClass = theme.ReadonlyInput
	inputLabelClass    = theme.InputLabel
	fullDividerClass   = theme.FullDivider
	footerClass        = theme.Footer
	badgeClass         = theme.Badge
	appShellClass      = theme.AppShell
	sidebarSurface     = theme.SidebarSurface
	sidebarBaseClass   = theme.SidebarBase
	sidebarItemClass   = theme.SidebarItem

	configurationSidebarClass = theme.ConfigurationSidebar

	scrollFillClass = theme.ScrollFill

	// Buttons and controls.
	primaryButtonClass       = theme.PrimaryButton
	secondaryButtonClass     = theme.SecondaryButton
	dangerButtonClass        = theme.DangerButton
	configActionClass        = theme.ConfigAction
	configActionPrimaryClass = theme.ConfigActionPrimary
	iconButtonClass          = theme.IconButton
	chipClass                = theme.Chip

	selectedChipClass   = theme.SelectedChip
	unselectedChipClass = theme.UnselectedChip
	optionSurfaceClass  = theme.OptionSurface
	optionSelectedClass = theme.OptionSelected

	// Fixed decoration colors and overlays.
	syncDotClass      = theme.SyncDot
	onColorBadgeClass = theme.OnColorBadge
	onColorTextClass  = theme.OnColorText
)

var stickDotRimColor = theme.StickDotRim

// activeSurfaceStyle is the row and control fill for the current appearance.
func (m *appModel) activeSurfaceStyle() core.Style {
	if m.cx.Dark() {
		return core.Style{Background: core.RGB(0x123437), Color: core.RGB(0xd3f1f0)}
	}
	return core.Style{Background: core.RGB(0xd5e8e7), Color: core.RGB(0x0d2224)}
}
