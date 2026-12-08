package main

import "github.com/nsgo-dev/nsgo/core"

// Shared style tokens. Reusable colors, surfaces and controls live here so
// screens compose classes instead of repeating palette values.
const (
	// Text colors.
	textPrimaryClass  = "text-text"
	textMutedClass    = "text-text-muted"
	textAccentClass   = "text-accent"
	textDangerClass   = "text-danger-text"
	textSuccessClass  = "text-success"
	textOnAccentClass = "text-accent-ink"

	// Borders and dividers.
	borderClass        = "border-border"
	dividerColorClass  = "bg-line"
	dividerBorderClass = "border-line"

	// Surfaces.
	surfaceClass       = "bg-surface"
	insetSurfaceClass  = "bg-inset-soft"
	footerSurfaceClass = "bg-footer"
	selectedFillClass  = "bg-selected-fill"
	accentSoftClass    = "bg-accent-soft"
	accentFillClass    = "bg-accent-fill"
	trackOffClass      = "bg-track"
	switchKnobClass    = "size-5 rounded-full bg-white shadow"
	accentHoverClass   = "hover:bg-accent-fill-hover"
	rowHoverClass      = "hover:bg-surface-hover"
	hoverTextPrimary   = "hover:text-text"
	disabledClass      = "opacity-45"

	// Selection.
	selectedBorderClass = "border-selection-border"
	selectedTextClass   = textAccentClass
	selectedRing2Class  = "shadow-[0_0_0_2px_rgba(4,248,246,0.18)]"
	selectedRing3Class  = "shadow-[0_0_0_3px_rgba(4,248,246,0.18)]"
	selectedRing4Class  = "shadow-[0_0_0_4px_rgba(4,248,246,0.18)]"

	// Typography.
	pageTitleClass      = "text-xl font-semibold tracking-tight " + textPrimaryClass
	pageSubtitleClass   = "text-sm " + textMutedClass
	sectionTitleClass   = "text-base font-semibold " + textPrimaryClass
	cardTitleClass      = "text-sm font-semibold " + textPrimaryClass
	rowTitleClass       = "text-sm font-medium " + textPrimaryClass
	bodyTextClass       = "text-sm " + textPrimaryClass
	mutedTextClass      = "text-sm " + textMutedClass
	smallMutedClass     = "text-xs " + textMutedClass
	sectionLabelClass   = "text-xs font-semibold uppercase tracking-wider " + textMutedClass
	sectionHeadingClass = "text-lg font-semibold " + textPrimaryClass
	dangerTitleClass    = "text-sm font-semibold " + textDangerClass

	// Page containers.
	pageContentClass     = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
	pageContentWideClass = "mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-6 md:px-6"
	pageContentFullClass = "mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-6 md:px-6"

	// Surfaces and rows.
	cardClass                 = "rounded border " + borderClass + " " + surfaceClass
	cardHeaderClass           = "border-b " + borderClass + " px-4 py-3"
	panelClass                = "rounded-xl border " + borderClass + " " + surfaceClass
	fieldRowClass             = "rounded-lg border " + dividerBorderClass
	textInputClass            = "w-full rounded border border-line bg-inset-soft px-3 py-2 text-sm " + textPrimaryClass + " placeholder:text-faint focus:border-selection-border focus:outline-none"
	readonlyInputClass        = "w-full rounded border border-line bg-inset px-3 py-2 text-sm " + textMutedClass
	inputLabelClass           = "text-xs font-medium " + textMutedClass
	fullDividerClass          = "h-px w-full " + dividerColorClass
	footerClass               = "shrink-0 border-t " + borderClass + " " + footerSurfaceClass + " px-4 py-3"
	badgeClass                = "rounded bg-badge px-2 py-0.5 text-xs font-semibold " + textPrimaryClass
	appShellClass             = "flex h-full w-full bg-background " + textPrimaryClass
	sidebarSurface            = "border-r " + borderClass + " " + surfaceClass
	sidebarItemClass          = "flex h-10 w-full items-center rounded px-1.5 " + textMutedClass + " " + rowHoverClass + " " + hoverTextPrimary
	sidebarExpandedClass      = "flex h-full w-56 shrink-0 flex-col " + sidebarSurface
	sidebarNarrowClass        = "flex h-full w-14 shrink-0 flex-col " + sidebarSurface
	configurationSidebarClass = "flex h-full w-56 shrink-0 flex-col gap-1 border-r " + borderClass + " " + insetSurfaceClass + " px-2 pt-3"
	pageBackButtonClass       = "flex size-9 shrink-0 items-center justify-center rounded border " + borderClass + " " + textMutedClass + " " + rowHoverClass + " " + hoverTextPrimary
	scrollFillClass           = "min-h-0 flex-1"
	listRowClass              = "flex w-full items-center gap-3 border-b " + borderClass + " px-4 py-3 text-left " + rowHoverClass
	optionRowClass            = "flex w-full items-center justify-between border-b " + borderClass + " px-4 py-3 text-left " + rowHoverClass

	// Buttons and controls.
	primaryButtonClass       = "rounded " + accentFillClass + " px-3 py-2 text-sm font-semibold " + textOnAccentClass + " " + accentHoverClass + " active:bg-accent-active"
	secondaryButtonClass     = "rounded border " + borderClass + " bg-transparent px-3 py-2 text-sm font-medium " + textPrimaryClass + " " + rowHoverClass
	dangerButtonClass        = "rounded border border-danger-border bg-transparent px-3 py-2 text-sm font-medium " + textDangerClass + " hover:bg-danger-hover"
	configActionClass        = "rounded-lg border " + borderClass + " px-4 py-2 text-sm font-semibold " + textPrimaryClass + " " + rowHoverClass
	configActionPrimaryClass = "rounded-lg " + accentFillClass + " px-4 py-2 text-sm font-semibold " + textOnAccentClass + " " + accentHoverClass
	iconButtonClass          = "flex size-8 items-center justify-center rounded-md border " + borderClass + " " + textMutedClass + " " + rowHoverClass
	chipClass                = "rounded-md border " + borderClass + " px-2 py-1 text-xs font-medium " + textPrimaryClass + " " + rowHoverClass

	selectedChipClass   = "border " + selectedBorderClass + " " + selectedFillClass + " " + selectedTextClass + " " + selectedRing2Class
	unselectedChipClass = "border " + borderClass + " " + insetSurfaceClass + " " + textMutedClass + " hover:border-selection-border"
	optionSurfaceClass  = "border " + borderClass + " " + insetSurfaceClass + " " + textPrimaryClass + " hover:border-selection-border"
	optionSelectedClass = "border " + selectedBorderClass + " " + selectedFillClass + " " + selectedTextClass
	selectedDotClass    = "size-3.5 rounded-sm border-2 " + selectedBorderClass + " " + accentFillClass
	unselectedDotClass  = "size-3.5 rounded-sm border border-text-muted"

	// Fixed decoration colors and overlays.
	syncDotClass      = "mt-0.5 size-1.5 rounded-full bg-[#e1a14b]"
	onColorBadgeClass = "rounded-full bg-black/45 px-2 py-0.5 text-white"
	onColorTextClass  = "text-white"
)

var (
	stickDotRimColor = core.RGB(0xffffff)
)

// activeSurfaceStyle is the row and control fill for the current appearance.
func (m *appModel) activeSurfaceStyle() core.Style {
	if m.cx.Dark() {
		return core.Style{Background: core.RGB(0x123437), Color: core.RGB(0xd3f1f0)}
	}
	return core.Style{Background: core.RGB(0xd5e8e7), Color: core.RGB(0x0d2224)}
}
