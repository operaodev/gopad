package screens

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// AccountProps describes the sign-in and account creation form.
type AccountProps struct {
	ScreenTestID string
	TitleTestID  string
	FormTestID   string

	Title        string
	Subtitle     string
	SectionTitle func() string

	Email      func() string
	Password   func() string
	Confirm    func() string
	OnEmail    func(string)
	OnPassword func(string)
	OnConfirm  func(string)

	EmailLabel          string
	EmailPlaceholder    string
	PasswordLabel       string
	PasswordPlaceholder string
	ConfirmLabel        string
	ConfirmPlaceholder  string
	SignInLabel         string
	CreateLabel         string
	BackToSignInLabel   string

	Creating     func() bool
	SignIn       func()
	Create       func()
	ShowCreate   func()
	BackToSignIn func()
}

// Account renders the account screen.
func Account(props AccountProps) core.Node {
	const (
		pageClass      = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
		cardClass      = "rounded border border-border bg-surface"
		headerClass    = "border-b border-border px-4 py-3"
		cardTitle      = "text-sm font-semibold text-text"
		pageTitle      = "text-xl font-semibold tracking-tight text-text"
		pageSubtitle   = "text-sm text-text-muted"
		formClass      = "flex flex-col gap-4 p-4"
		fieldClass     = "flex flex-col gap-1"
		labelClass     = "text-xs font-medium text-text-muted"
		inputClass     = "w-full rounded border border-line bg-inset-soft px-3 py-2 text-sm text-text placeholder:text-faint focus:border-selection-border focus:outline-none"
		actionsClass   = "flex flex-wrap items-center justify-end gap-2"
		primaryClass   = "rounded bg-accent-fill px-3 py-2 text-sm font-semibold text-accent-ink transition-colors hover:bg-accent-fill-hover active:bg-accent-active"
		secondaryClass = "rounded border border-border bg-transparent px-3 py-2 text-sm font-medium text-text transition-colors hover:bg-surface-hover"
	)
	field := func(testID, label, placeholder string, masked bool, keyboard core.KeyboardType, autoComplete core.AutoComplete, value func() string, onChange func(string)) core.Node {
		return core.View{Class: fieldClass, Children: []core.Node{
			core.Text{Class: labelClass, ContentFunc: func() string { return label }},
			base.Input{
				TestID:        testID,
				Class:         inputClass,
				Value:         value,
				Placeholder:   placeholder,
				Masked:        masked,
				KeyboardType:  keyboard,
				AutoComplete:  autoComplete,
				NoAutoCorrect: true,
				OnChange:      onChange,
			},
		}}
	}
	login := core.View{Class: formClass, Children: []core.Node{
		field("account-email", props.EmailLabel, props.EmailPlaceholder, false, core.KeyboardEmail, core.AutoCompleteEmail, props.Email, props.OnEmail),
		field("account-password", props.PasswordLabel, props.PasswordPlaceholder, true, core.KeyboardDefault, core.AutoCompletePassword, props.Password, props.OnPassword),
		core.View{Class: actionsClass, Children: []core.Node{
			base.Button{TestID: "account-create", Class: secondaryClass, Label: props.CreateLabel, OnPress: func(core.PressEvent) { props.ShowCreate() }, Children: []core.Node{
				core.Text{ContentFunc: func() string { return props.CreateLabel }},
			}},
			base.Button{TestID: "account-sign-in", Class: primaryClass, Label: props.SignInLabel, OnPress: func(core.PressEvent) { props.SignIn() }, Children: []core.Node{
				core.Text{ContentFunc: func() string { return props.SignInLabel }},
			}},
		}},
	}}
	create := core.View{Class: formClass, Children: []core.Node{
		field("account-email", props.EmailLabel, props.EmailPlaceholder, false, core.KeyboardEmail, core.AutoCompleteEmail, props.Email, props.OnEmail),
		field("account-password", props.PasswordLabel, props.PasswordPlaceholder, true, core.KeyboardDefault, core.AutoCompleteNewPassword, props.Password, props.OnPassword),
		field("account-confirm-password", props.ConfirmLabel, props.ConfirmPlaceholder, true, core.KeyboardDefault, core.AutoCompleteNewPassword, props.Confirm, props.OnConfirm),
		core.View{Class: actionsClass, Children: []core.Node{
			base.Button{TestID: "account-back-to-sign-in", Class: secondaryClass, Label: props.BackToSignInLabel, OnPress: func(core.PressEvent) { props.BackToSignIn() }, Children: []core.Node{
				core.Text{ContentFunc: func() string { return props.BackToSignInLabel }},
			}},
			base.Button{TestID: "account-create", Class: primaryClass, Label: props.CreateLabel, OnPress: func(core.PressEvent) { props.Create() }, Children: []core.Node{
				core.Text{ContentFunc: func() string { return props.CreateLabel }},
			}},
		}},
	}}
	return core.Scroll{TestID: props.ScreenTestID, Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: pageClass, Children: []core.Node{
			core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
				core.Text{TestID: props.TitleTestID, Class: pageTitle, ContentFunc: func() string { return props.Title }},
				core.Text{Class: pageSubtitle, ContentFunc: func() string { return props.Subtitle }},
			}},
			core.View{TestID: props.FormTestID, Class: cardClass, Children: []core.Node{
				core.View{Class: headerClass, Children: []core.Node{
					core.Text{Class: cardTitle, ContentFunc: props.SectionTitle},
				}},
				core.Dynamic(func(*core.Scope) core.Node {
					if props.Creating() {
						return create
					}
					return login
				}),
			}},
		}},
	}}
}
