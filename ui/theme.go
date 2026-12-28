// Light/dark palettes, Theme() and shared style tokens.
package ui

import (
	"github.com/nsgo-dev/nsgo/core"
)

// Theme is the GoPad theme: neutral graphite surfaces with the app icon's
// cyan reserved for live signals, active state and primary actions.
func Theme() *core.Theme {
	return &core.Theme{
		Light:  LightPalette(),
		Dark:   DarkPalette(),
		Radius: 8,
		Sans:   "Manrope, sans-serif",
		Mono:   "JetBrains Mono, monospace",
	}
}

// LightPalette is the light appearance.
func LightPalette() core.Palette {
	background := core.RGB(0xf2f5f5)
	surface := core.RGB(0xffffff)
	inset := core.RGB(0xe9efef)
	panel := core.RGB(0xdde7e7)
	line := core.RGB(0xd5dedf)
	text := core.RGB(0x122023)
	muted := core.RGB(0x56696d)
	accent := core.RGB(0x067c79)
	accentFill := core.RGB(0x067c79)
	danger := core.RGB(0xb23b3b)
	warning := core.RGB(0x8a5a00)

	return core.Palette{
		Background:     background,
		Surface:        surface,
		SurfaceHover:   core.RGB(0xeaf0f0),
		SurfacePressed: panel,
		Border:         line,
		Text:           text,
		TextMuted:      muted,
		Accent:         accent,
		AccentHover:    core.RGB(0x056b68),
		AccentPressed:  core.RGB(0x045653),
		AccentText:     core.RGB(0xffffff),
		Danger:         danger,
		Warning:        warning,
		Success:        core.RGB(0x1f7a5c),
		Selection:      core.RGBA(0x067c79, 0.14),
		Focus:          core.RGBA(0x067c79, 0.75),
		Scrollbar:      core.RGB(0xc3d1d2),
		Colors: map[string]core.Color{
			"inset":                inset,
			"inset-soft":           core.RGB(0xf5f8f8),
			"inset-raised":         surface,
			"raised":               surface,
			"raised-soft":          surface,
			"field":                surface,
			"fieldBorder":          line,
			"line":                 line,
			"footer":               core.RGB(0xf7fafa),
			"badge":                core.RGB(0xe6eef0),
			"cell":                 core.RGB(0xe9efef),
			"live-surface":         core.RGB(0xeef4f4),
			"preset-border":        surface,
			"faint":                muted,
			"accentFill":           accentFill,
			"accent-fill":          accentFill,
			"accent-soft":          core.RGB(0xe1f4f3),
			"accent-fill-hover":    core.RGB(0x056b68),
			"accent-active":        core.RGB(0x045653),
			"accent-ink":           core.RGB(0xffffff),
			"selected-fill":        core.RGB(0xdcf2f1),
			"selection-border":     accent,
			"danger-text":          danger,
			"danger-border":        core.RGB(0xd9a3a0),
			"danger-hover":         core.RGB(0xfdecec),
			"danger-surface":       core.RGB(0xfff1f1),
			"danger-notice-border": core.RGB(0xe0b4b4),
			"warning-surface":      core.RGB(0xfff3db),
			"warning-border":       core.RGB(0xe1a14b),
			"warning-text":         warning,
			"pending":              core.RGB(0x8a5a00),
			"light":                text,
			"onLight":              core.RGB(0xffffff),
			"track":                core.RGB(0xc9d6d7),
			"knob":                 text,
			"code":                 text,
			"info":                 accent,
			"down":                 danger,
		},
	}
}

// DarkPalette is the dark appearance.
func DarkPalette() core.Palette {
	background := core.RGB(0x0f1416)
	surface := core.RGB(0x161d20)
	inset := core.RGB(0x0b1012)
	panel := core.RGB(0x232e33)
	line := core.RGB(0x283338)
	text := core.RGB(0xe8eef0)
	muted := core.RGB(0x8fa1a5)
	accent := core.RGB(0x2be4de)
	accentInk := core.RGB(0x042326)
	danger := core.RGB(0xef7c76)
	warning := core.RGB(0xe7a84e)

	return core.Palette{
		Background:     background,
		Surface:        surface,
		SurfaceHover:   core.RGB(0x1d262a),
		SurfacePressed: panel,
		Border:         line,
		Text:           text,
		TextMuted:      muted,
		Accent:         accent,
		AccentHover:    core.RGB(0x6bf7f3),
		AccentPressed:  core.RGB(0x16c4bf),
		AccentText:     accentInk,
		Danger:         danger,
		Warning:        warning,
		Success:        core.RGB(0x5fcfa4),
		Selection:      core.RGBA(0x2be4de, 0.16),
		Focus:          core.RGBA(0x2be4de, 0.75),
		Scrollbar:      panel,
		Colors: map[string]core.Color{
			"inset":                inset,
			"inset-soft":           core.RGB(0x10171a),
			"inset-raised":         core.RGB(0x1b2428),
			"raised":               surface,
			"raised-soft":          core.RGB(0x1b2428),
			"field":                core.RGB(0x0e1416),
			"fieldBorder":          line,
			"line":                 line,
			"footer":               core.RGB(0x0c1214),
			"badge":                core.RGB(0x1b2428),
			"cell":                 core.RGB(0x131b1e),
			"live-surface":         core.RGB(0x0b1114),
			"preset-border":        background,
			"faint":                muted,
			"accentFill":           accent,
			"accent-fill":          accent,
			"accent-soft":          core.RGB(0x0e2d2f),
			"accent-fill-hover":    core.RGB(0x6bf7f3),
			"accent-active":        core.RGB(0x16c4bf),
			"accent-ink":           accentInk,
			"selected-fill":        core.RGB(0x123638),
			"selection-border":     accent,
			"danger-text":          core.RGB(0xef7c76),
			"danger-border":        core.RGB(0x7c4643),
			"danger-hover":         core.RGB(0x2a1a1c),
			"danger-surface":       core.RGB(0x241819),
			"danger-notice-border": core.RGB(0x6b3a3a),
			"warning-surface":      core.RGB(0x2a2114),
			"warning-border":       core.RGB(0x6e5226),
			"warning-text":         warning,
			"pending":              warning,
			"light":                text,
			"onLight":              background,
			"track":                core.RGB(0x263136),
			"knob":                 text,
			"code":                 core.RGB(0xa9d6d5),
			"info":                 accent,
			"down":                 danger,
		},
	}
}

// Shared style tokens. Reusable colors, surfaces and controls live here so
// screens compose classes instead of repeating palette values.
const (
	// Text colors.
	TextPrimary  = "text-text"
	TextMuted    = "text-text-muted"
	TextAccent   = "text-accent"
	TextDanger   = "text-danger-text"
	TextSuccess  = "text-success"
	TextOnAccent = "text-accent-ink"
	TextPending  = "text-warning-text"

	// Borders and dividers.
	Border        = "border-border"
	DividerColor  = "bg-line"
	DividerBorder = "border-line"

	// Surfaces.
	Surface       = "bg-surface"
	InsetSurface  = "bg-inset-soft"
	FooterSurface = "bg-footer"
	SelectedFill  = "bg-selected-fill"
	AccentSoft    = "bg-accent-soft"
	AccentFill    = "bg-accent-fill"
	TrackOff      = "bg-track"
	SwitchKnob    = "size-5 rounded-full bg-white shadow-sm"
	AccentHover   = "hover:bg-accent-fill-hover"
	RowHover      = "hover:bg-surface-hover"
	HoverText     = "hover:text-text"
	Disabled      = "opacity-45"

	// Selection.
	SelectedBorder = "border-selection-border"
	SelectedText   = TextAccent
	SelectedRing2  = "shadow-[0_0_0_2px_rgba(43,228,222,0.16)]"
	SelectedRing3  = "shadow-[0_0_0_3px_rgba(43,228,222,0.16)]"
	SelectedRing4  = "shadow-[0_0_0_4px_rgba(43,228,222,0.16)]"

	// Typography.
	PageTitle      = "text-2xl font-semibold tracking-tight " + TextPrimary
	SectionTitle   = "text-base font-semibold tracking-tight " + TextPrimary
	CardTitle      = "text-sm font-semibold " + TextPrimary
	RowTitle       = "text-sm font-medium " + TextPrimary
	BodyText       = "text-sm " + TextPrimary
	MutedText      = "text-sm " + TextMuted
	SmallMuted     = "text-xs " + TextMuted
	SectionLabel   = "text-xs font-semibold " + TextMuted
	SectionHeading = "text-lg font-semibold tracking-tight " + TextPrimary
	DangerTitle    = "text-sm font-semibold " + TextDanger
	MonoValue      = "font-mono text-sm font-medium tabular-nums " + TextPrimary

	// Page containers.
	PageContent     = "mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7"
	PageContentWide = "mx-auto flex w-full max-w-5xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7"
	PageContentFull = "mx-auto flex w-full max-w-6xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7"

	// Surfaces and rows.
	Card           = "rounded-xl border " + Border + " " + Surface
	CardHeader     = "border-b " + Border + " px-4 py-3"
	Panel          = "rounded-xl border " + Border + " " + Surface
	FieldRow       = "rounded-lg border " + DividerBorder
	TextInput      = "min-h-10 w-full rounded-lg border border-line bg-inset-soft px-3 py-2 text-sm " + TextPrimary + " placeholder:text-faint focus:border-selection-border focus:outline-none"
	ReadonlyInput  = "w-full rounded-lg border border-line bg-inset px-3 py-2 text-sm " + TextMuted
	InputLabel     = "text-xs font-medium " + TextMuted
	FullDivider    = "h-px w-full " + DividerColor
	Footer         = "shrink-0 border-t " + Border + " " + FooterSurface + " px-4 py-3"
	Badge          = "rounded-md bg-badge px-2 py-0.5 font-mono text-xs font-medium tabular-nums " + TextPrimary
	AppShell       = "flex h-full w-full bg-background " + TextPrimary
	SidebarSurface = "border-r " + Border + " " + Surface
	SidebarBase    = "flex h-full shrink-0 flex-col " + SidebarSurface
	SidebarItem    = "flex h-10 w-full items-center overflow-hidden rounded-lg px-1.5 transition-colors " + TextMuted + " " + RowHover + " " + HoverText

	ConfigurationSidebar = "flex h-full shrink-0 flex-col gap-1 border-r " + Border + " " + InsetSurface + " px-2 pt-3"

	ScrollFill = "min-h-0 flex-1"

	// Buttons and controls.
	PrimaryButton       = "inline-flex min-h-10 items-center justify-center gap-2 rounded-lg " + AccentFill + " px-4 py-2.5 text-sm font-semibold " + TextOnAccent + " " + AccentHover + " transition-colors active:bg-accent-active"
	SecondaryButton     = "inline-flex min-h-10 items-center justify-center gap-2 rounded-lg border " + Border + " bg-transparent px-4 py-2.5 text-sm font-medium " + TextPrimary + " " + RowHover + " transition-colors"
	DangerButton        = "inline-flex min-h-10 items-center justify-center gap-2 rounded-lg border border-danger-border bg-transparent px-4 py-2.5 text-sm font-medium " + TextDanger + " hover:bg-danger-hover transition-colors"
	ConfigAction        = "inline-flex min-h-10 items-center justify-center gap-2 rounded-lg border " + Border + " px-4 py-2 text-sm font-medium " + TextPrimary + " " + RowHover + " transition-colors"
	ConfigActionPrimary = "inline-flex min-h-10 items-center justify-center gap-2 rounded-lg " + AccentFill + " px-4 py-2 text-sm font-semibold " + TextOnAccent + " " + AccentHover + " transition-colors"
	IconButton          = "flex size-9 items-center justify-center rounded-lg border " + Border + " " + TextMuted + " " + RowHover
	Chip                = "rounded-lg border transition-colors " + Border + " px-2.5 py-1.5 text-xs font-medium " + TextPrimary + " " + RowHover

	SelectedChip   = "border " + SelectedBorder + " " + SelectedFill + " " + SelectedText + " " + SelectedRing2
	UnselectedChip = "border " + Border + " " + InsetSurface + " " + TextMuted + " hover:border-selection-border"
	OptionSurface  = "border " + Border + " " + InsetSurface + " " + TextPrimary + " hover:border-selection-border"
	OptionSelected = "border " + SelectedBorder + " " + SelectedFill + " " + SelectedText

	// Fixed decoration colors and overlays.
	SyncDot      = "mt-0.5 size-1.5 rounded-full bg-[#e7a84e]"
	OnColorBadge = "rounded-full bg-black/45 px-2 py-0.5 text-white"
	OnColorText  = "text-white"
)

// StickDotRim is the white rim drawn around the live stick dot.
var StickDotRim = core.RGB(0xffffff)

// Shared style tokens live in internal/ui/theme; these aliases keep screens
// reading with the short names they already use.
const (
	// Text colors.
	textPrimaryClass  = TextPrimary
	textMutedClass    = TextMuted
	textAccentClass   = TextAccent
	textDangerClass   = TextDanger
	textSuccessClass  = TextSuccess
	textOnAccentClass = TextOnAccent

	// Borders and dividers.
	borderClass        = Border
	dividerColorClass  = DividerColor
	dividerBorderClass = DividerBorder

	// Surfaces.
	surfaceClass       = Surface
	insetSurfaceClass  = InsetSurface
	footerSurfaceClass = FooterSurface
	selectedFillClass  = SelectedFill
	accentSoftClass    = AccentSoft
	accentFillClass    = AccentFill
	trackOffClass      = TrackOff
	switchKnobClass    = SwitchKnob
	accentHoverClass   = AccentHover
	rowHoverClass      = RowHover
	hoverTextPrimary   = HoverText
	disabledClass      = Disabled

	// Selection.
	selectedBorderClass = SelectedBorder
	selectedTextClass   = SelectedText
	selectedRing2Class  = SelectedRing2
	selectedRing3Class  = SelectedRing3
	selectedRing4Class  = SelectedRing4

	// Typography.
	pageTitleClass      = PageTitle
	sectionTitleClass   = SectionTitle
	cardTitleClass      = CardTitle
	rowTitleClass       = RowTitle
	bodyTextClass       = BodyText
	mutedTextClass      = MutedText
	smallMutedClass     = SmallMuted
	sectionLabelClass   = SectionLabel
	sectionHeadingClass = SectionHeading
	dangerTitleClass    = DangerTitle

	// Page containers.
	pageContentClass     = PageContent
	pageContentWideClass = PageContentWide
	pageContentFullClass = PageContentFull

	// Surfaces and rows.
	cardClass          = Card
	cardHeaderClass    = CardHeader
	panelClass         = Panel
	fieldRowClass      = FieldRow
	textInputClass     = TextInput
	readonlyInputClass = ReadonlyInput
	inputLabelClass    = InputLabel
	fullDividerClass   = FullDivider
	footerClass        = Footer
	badgeClass         = Badge
	appShellClass      = AppShell
	sidebarSurface     = SidebarSurface
	sidebarBaseClass   = SidebarBase
	sidebarItemClass   = SidebarItem

	configurationSidebarClass = ConfigurationSidebar

	scrollFillClass = ScrollFill

	// Buttons and controls.
	primaryButtonClass       = PrimaryButton
	secondaryButtonClass     = SecondaryButton
	dangerButtonClass        = DangerButton
	configActionClass        = ConfigAction
	configActionPrimaryClass = ConfigActionPrimary
	configActionDangerClass  = "rounded-lg border border-danger-border px-4 py-2 text-sm font-semibold " + textDangerClass + " hover:bg-danger-hover"
	iconButtonClass          = IconButton
	chipClass                = Chip

	selectedChipClass   = SelectedChip
	unselectedChipClass = UnselectedChip
	optionSurfaceClass  = OptionSurface
	optionSelectedClass = OptionSelected

	// Fixed decoration colors and overlays.
	syncDotClass      = SyncDot
	onColorBadgeClass = OnColorBadge
	onColorTextClass  = OnColorText
)

var stickDotRimColor = StickDotRim

// activeSurfaceStyle is the row and control fill for the current appearance.
func (m *appModel) activeSurfaceStyle() core.Style {
	if m.cx.Dark() {
		return core.Style{Background: core.RGB(0x123638), Color: core.RGB(0xe8eef0)}
	}
	return core.Style{Background: core.RGB(0xdcf2f1), Color: core.RGB(0x122023)}
}
