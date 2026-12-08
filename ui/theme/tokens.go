package theme

import "github.com/nsgo-dev/nsgo/core"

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
	SwitchKnob    = "size-5 rounded-full bg-white shadow"
	AccentHover   = "hover:bg-accent-fill-hover"
	RowHover      = "hover:bg-surface-hover"
	HoverText     = "hover:text-text"
	Disabled      = "opacity-45"

	// Selection.
	SelectedBorder = "border-selection-border"
	SelectedText   = TextAccent
	SelectedRing2  = "shadow-[0_0_0_2px_rgba(4,248,246,0.18)]"
	SelectedRing3  = "shadow-[0_0_0_3px_rgba(4,248,246,0.18)]"
	SelectedRing4  = "shadow-[0_0_0_4px_rgba(4,248,246,0.18)]"

	// Typography.
	PageTitle      = "text-xl font-semibold tracking-tight " + TextPrimary
	SectionTitle   = "text-base font-semibold " + TextPrimary
	CardTitle      = "text-sm font-semibold " + TextPrimary
	RowTitle       = "text-sm font-medium " + TextPrimary
	BodyText       = "text-sm " + TextPrimary
	MutedText      = "text-sm " + TextMuted
	SmallMuted     = "text-xs " + TextMuted
	SectionLabel   = "text-xs font-semibold uppercase tracking-wider " + TextMuted
	SectionHeading = "text-lg font-semibold " + TextPrimary
	DangerTitle    = "text-sm font-semibold " + TextDanger

	// Page containers.
	PageContent     = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
	PageContentWide = "mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-6 md:px-6"
	PageContentFull = "mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-6 md:px-6"

	// Surfaces and rows.
	Card           = "rounded border " + Border + " " + Surface
	CardHeader     = "border-b " + Border + " px-4 py-3"
	Panel          = "rounded-xl border " + Border + " " + Surface
	FieldRow       = "rounded-lg border " + DividerBorder
	TextInput      = "w-full rounded border border-line bg-inset-soft px-3 py-2 text-sm " + TextPrimary + " placeholder:text-faint focus:border-selection-border focus:outline-none"
	ReadonlyInput  = "w-full rounded border border-line bg-inset px-3 py-2 text-sm " + TextMuted
	InputLabel     = "text-xs font-medium " + TextMuted
	FullDivider    = "h-px w-full " + DividerColor
	Footer         = "shrink-0 border-t " + Border + " " + FooterSurface + " px-4 py-3"
	Badge          = "rounded bg-badge px-2 py-0.5 text-xs font-semibold " + TextPrimary
	AppShell       = "flex h-full w-full bg-background " + TextPrimary
	SidebarSurface = "border-r " + Border + " " + Surface
	SidebarBase    = "flex h-full shrink-0 flex-col " + SidebarSurface
	SidebarItem    = "flex h-10 w-full items-center overflow-hidden rounded px-1.5 transition-colors " + TextMuted + " " + RowHover + " " + HoverText

	ConfigurationSidebar = "flex h-full shrink-0 flex-col gap-1 border-r " + Border + " " + InsetSurface + " px-2 pt-3"

	ScrollFill = "min-h-0 flex-1"

	// Buttons and controls.
	PrimaryButton       = "rounded " + AccentFill + " px-3 py-2 text-sm font-semibold " + TextOnAccent + " " + AccentHover + " active:bg-accent-active"
	SecondaryButton     = "rounded border " + Border + " bg-transparent px-3 py-2 text-sm font-medium " + TextPrimary + " " + RowHover
	DangerButton        = "rounded border border-danger-border bg-transparent px-3 py-2 text-sm font-medium " + TextDanger + " hover:bg-danger-hover"
	ConfigAction        = "rounded-lg border " + Border + " px-4 py-2 text-sm font-semibold " + TextPrimary + " " + RowHover
	ConfigActionPrimary = "rounded-lg " + AccentFill + " px-4 py-2 text-sm font-semibold " + TextOnAccent + " " + AccentHover
	IconButton          = "flex size-8 items-center justify-center rounded-md border " + Border + " " + TextMuted + " " + RowHover
	Chip                = "rounded-md border transition-colors " + Border + " px-2 py-1 text-xs font-medium " + TextPrimary + " " + RowHover

	SelectedChip   = "border " + SelectedBorder + " " + SelectedFill + " " + SelectedText + " " + SelectedRing2
	UnselectedChip = "border " + Border + " " + InsetSurface + " " + TextMuted + " hover:border-selection-border"
	OptionSurface  = "border " + Border + " " + InsetSurface + " " + TextPrimary + " hover:border-selection-border"
	OptionSelected = "border " + SelectedBorder + " " + SelectedFill + " " + SelectedText

	// Fixed decoration colors and overlays.
	SyncDot      = "mt-0.5 size-1.5 rounded-full bg-[#e1a14b]"
	OnColorBadge = "rounded-full bg-black/45 px-2 py-0.5 text-white"
	OnColorText  = "text-white"
)

// StickDotRim is the white rim drawn around the live stick dot.
var StickDotRim = core.RGB(0xffffff)
