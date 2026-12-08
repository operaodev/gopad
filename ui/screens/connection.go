package screens

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/ui/components"
)

// ConnectionNotice is a warning shown above the connection cards.
type ConnectionNotice struct {
	Title  string
	Detail string
}

// ConnectedDevice describes the active controller card.
type ConnectedDevice struct {
	Title           string
	Name            string
	Detail          string
	DisconnectLabel string
	OnDisconnect    func()
}

// ConnectingDevice describes the in-flight connection card.
type ConnectingDevice struct {
	Name        string
	CancelLabel string
	Busy        func() bool
	OnCancel    func()
}

// ConnectionProps describes the connection screen without an app model.
type ConnectionProps struct {
	ScreenTestID string
	TitleTestID  string
	Title        string
	Subtitle     string

	Notice     func() *ConnectionNotice
	Connected  func() *ConnectedDevice
	Connecting func() *ConnectingDevice
	Icon       func() *core.SVG

	DevicesTitle   string
	ScanAgainLabel string
	Scanning       func() bool
	ScanDisabled   func() bool
	OnScan         func()
	DeviceList     core.Node
}

// Connection renders the connected, connecting and nearby device cards.
func Connection(props ConnectionProps) core.Node {
	const (
		pageClass   = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
		cardClass   = "rounded border border-border bg-surface"
		headerClass = "border-b border-border px-4 py-3"
		cardTitle   = "text-sm font-semibold text-text"
		rowClass    = "flex items-center gap-3 px-4 py-3"
		titleClass  = "truncate text-sm font-semibold text-text"
		detailClass = "truncate text-xs text-text-muted"
		actionClass = "shrink-0 rounded border border-border px-3 py-1.5 text-xs font-medium text-accent transition-colors hover:bg-surface-hover disabled:opacity-50"
		dangerClass = "shrink-0 rounded border border-danger-border px-3 py-1.5 text-xs font-medium text-danger-text transition-colors hover:bg-danger-hover"
		noticeClass = "flex items-start gap-2 rounded border border-danger-notice-border bg-danger-surface px-4 py-3"
	)
	icon := func() *core.SVG {
		if props.Icon != nil {
			return props.Icon()
		}
		return lucide.Gamepad2()
	}
	notice := core.Show{
		When: func() bool { return props.Notice() != nil },
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:     "connect-notice",
				Class:      noticeClass,
				Role:       core.RoleStatus,
				LiveRegion: core.LiveRegionAssertive,
				Children: []core.Node{
					core.Icon{Class: "mt-0.5 size-4 shrink-0 text-danger-text", SVG: lucide.CircleAlert()},
					core.View{Class: "flex min-w-0 flex-col gap-0.5", Children: []core.Node{
						core.Text{TestID: "connect-notice-title", Class: "text-sm font-semibold text-danger-text", ContentFunc: func() string {
							if n := props.Notice(); n != nil {
								return n.Title
							}
							return ""
						}},
						core.Text{TestID: "connect-notice-detail", Class: "text-xs text-text", ContentFunc: func() string {
							if n := props.Notice(); n != nil {
								return n.Detail
							}
							return ""
						}},
					}},
				},
			}
		},
	}
	connected := core.Show{
		When: func() bool { return props.Connected() != nil },
		Then: func(*core.Scope) core.Node {
			return core.View{TestID: "connected", Class: cardClass, Children: []core.Node{
				core.View{Class: headerClass, Children: []core.Node{
					core.Text{Class: cardTitle, ContentFunc: func() string {
						if c := props.Connected(); c != nil {
							return c.Title
						}
						return ""
					}},
				}},
				core.View{Class: rowClass, Children: []core.Node{
					core.Icon{TestID: "connected-gamepad", Class: "size-9 shrink-0 text-accent", SVG: icon()},
					core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
						core.Text{Class: titleClass, ContentFunc: func() string {
							if c := props.Connected(); c != nil {
								return c.Name
							}
							return ""
						}},
						core.Text{TestID: "connected-detail", Class: detailClass, ContentFunc: func() string {
							if c := props.Connected(); c != nil {
								return c.Detail
							}
							return ""
						}},
					}},
					base.Button{
						TestID: "disconnect",
						Class:  dangerClass,
						LabelFunc: func() string {
							if c := props.Connected(); c != nil {
								return c.DisconnectLabel
							}
							return ""
						},
						OnPress: func(core.PressEvent) {
							if c := props.Connected(); c != nil {
								c.OnDisconnect()
							}
						},
						Children: []core.Node{core.Text{ContentFunc: func() string {
							if c := props.Connected(); c != nil {
								return c.DisconnectLabel
							}
							return ""
						}}},
					},
				}},
			}}
		},
	}
	connecting := core.Show{
		When: func() bool { return props.Connecting() != nil },
		Then: func(*core.Scope) core.Node {
			return core.View{TestID: "connecting", Class: cardClass + " flex items-center gap-3 px-4 py-3", Children: []core.Node{
				core.Icon{Class: "size-9 shrink-0 text-text", SVG: icon()},
				core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
					core.Text{Class: titleClass, ContentFunc: func() string {
						if c := props.Connecting(); c != nil {
							return c.Name
						}
						return ""
					}},
				}},
				base.Button{
					TestID: "cancel-connect",
					Class:  actionClass,
					LabelFunc: func() string {
						if c := props.Connecting(); c != nil {
							return c.CancelLabel
						}
						return ""
					},
					Disabled: func() bool {
						c := props.Connecting()
						return c != nil && c.Busy()
					},
					OnPress: func(core.PressEvent) {
						if c := props.Connecting(); c != nil {
							c.OnCancel()
						}
					},
					Children: []core.Node{core.Text{ContentFunc: func() string {
						if c := props.Connecting(); c != nil {
							return c.CancelLabel
						}
						return ""
					}}},
				},
			}}
		},
	}
	devices := core.View{TestID: "devices-panel", Class: cardClass, Children: []core.Node{
		core.View{Class: headerClass + " flex items-center justify-between gap-3", Children: []core.Node{
			core.Text{Class: cardTitle, ContentFunc: func() string { return props.DevicesTitle }},
			base.Button{
				TestID: "scan-again",
				Class:  "flex items-center gap-1.5 rounded px-2 py-1 text-xs font-medium text-accent transition-colors hover:bg-surface-hover disabled:opacity-40",
				Label:  props.ScanAgainLabel,
				Disabled: func() bool {
					return props.ScanDisabled()
				},
				OnPress: func(core.PressEvent) { props.OnScan() },
				Children: []core.Node{
					core.Icon{
						TestID: "scan-icon",
						Class:  "size-3.5",
						SVG:    lucide.RefreshCw(),
						StyleFunc: func() core.Style {
							if props.Scanning() {
								return core.Style{Animation: core.KeyframeAnimation{Keyframes: core.KeyframesSpin}}
							}
							return core.Style{}
						},
					},
					core.Text{ContentFunc: func() string { return props.ScanAgainLabel }},
				},
			},
		}},
		props.DeviceList,
	}}
	return core.Scroll{TestID: props.ScreenTestID, Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: pageClass, Children: []core.Node{
			components.PageHeader(components.HeaderProps{
				TitleTestID: props.TitleTestID,
				Title:       func() string { return props.Title },
				Subtitle:    func() string { return props.Subtitle },
			}),
			notice,
			connected,
			connecting,
			devices,
		}},
	}}
}
