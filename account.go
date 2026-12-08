package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

// accountButton is the sidebar entry for the account screen.
func (m *appModel) accountButton() core.Node {
	return m.sidebarItem(
		"account-trigger",
		func() *core.SVG { return lucide.CircleUserRound() },
		func() string { return locales.AccountButton(m.cx) },
		"sidebar-account-label",
		func() bool { return m.screen.Get() == screenAccount },
		m.openAccount,
	)
}

// accountScreen shows the sign-in and account creation form.
func (m *appModel) accountScreen() core.Node {
	const (
		screenTestID = "account-screen"
		titleTestID  = "account-title"
		formTestID   = "account-form"
	)

	return core.Scroll{
		TestID: screenTestID,
		Class:  scrollFillClass,
		Children: []core.Node{
			core.View{
				Class: pageContentClass,
				Children: []core.Node{
					m.pageHeader(pageHeader{
						titleTestID: titleTestID,
						title:       func() string { return locales.AccountTitle(m.cx) },
						subtitle:    func() string { return locales.AccountSubtitle(m.cx) },
					}),
					core.View{
						TestID: formTestID,
						Class:  cardClass,
						Children: []core.Node{
							core.View{
								Class: cardHeaderClass,
								Children: []core.Node{
									core.Text{
										Class:       cardTitleClass,
										ContentFunc: func() string { return locales.AccountTitle(m.cx) },
									},
								},
							},
							core.Dynamic(func(*core.Scope) core.Node {
								if m.accountCreating.Get() {
									return m.accountCreateForm()
								}
								return m.accountLoginForm()
							}),
						},
					},
				},
			},
		},
	}
}

func (m *appModel) accountLoginForm() core.Node {
	const (
		emailTestID    = "account-email"
		passwordTestID = "account-password"
		signInTestID   = "account-sign-in"
		createTestID   = "account-create"
	)

	return core.View{
		Class: "flex flex-col gap-4 p-4",
		Children: []core.Node{
			m.accountField(
				emailTestID,
				func() string { return locales.AccountEmail(m.cx) },
				func() string { return locales.AccountEmailPlaceholder(m.cx) },
				false,
				core.KeyboardEmail,
				core.AutoCompleteEmail,
				m.accountEmail,
			),
			m.accountField(
				passwordTestID,
				func() string { return locales.AccountPassword(m.cx) },
				func() string { return locales.AccountPasswordPlaceholder(m.cx) },
				true,
				core.KeyboardDefault,
				core.AutoCompletePassword,
				m.accountPassword,
			),
			core.View{
				Class: "flex flex-wrap items-center justify-end gap-2",
				Children: []core.Node{
					m.secondaryButton(
						createTestID,
						func() string { return locales.AccountCreate(m.cx) },
						func() {
							m.accountConfirm.Set("")
							m.accountCreating.Set(true)
						},
						false,
					),
					m.primaryButton(
						signInTestID,
						func() string { return locales.AccountSignIn(m.cx) },
						func() {},
					),
				},
			},
		},
	}
}

func (m *appModel) accountCreateForm() core.Node {
	const (
		emailTestID    = "account-email"
		passwordTestID = "account-password"
		confirmTestID  = "account-confirm-password"
		backTestID     = "account-back-to-sign-in"
		createTestID   = "account-create"
	)

	return core.View{
		Class: "flex flex-col gap-4 p-4",
		Children: []core.Node{
			m.accountField(
				emailTestID,
				func() string { return locales.AccountEmail(m.cx) },
				func() string { return locales.AccountEmailPlaceholder(m.cx) },
				false,
				core.KeyboardEmail,
				core.AutoCompleteEmail,
				m.accountEmail,
			),
			m.accountField(
				passwordTestID,
				func() string { return locales.AccountPassword(m.cx) },
				func() string { return locales.AccountPasswordPlaceholder(m.cx) },
				true,
				core.KeyboardDefault,
				core.AutoCompleteNewPassword,
				m.accountPassword,
			),
			m.accountField(
				confirmTestID,
				func() string { return locales.AccountConfirmPassword(m.cx) },
				func() string { return locales.AccountConfirmPasswordPlaceholder(m.cx) },
				true,
				core.KeyboardDefault,
				core.AutoCompleteNewPassword,
				m.accountConfirm,
			),
			core.View{
				Class: "flex flex-wrap items-center justify-end gap-2",
				Children: []core.Node{
					m.secondaryButton(
						backTestID,
						func() string { return locales.AccountBackToSignIn(m.cx) },
						func() {
							m.accountConfirm.Set("")
							m.accountCreating.Set(false)
						},
						false,
					),
					m.primaryButton(
						createTestID,
						func() string { return locales.AccountCreate(m.cx) },
						func() {},
					),
				},
			},
		},
	}
}

func (m *appModel) accountField(testID string, label, placeholder func() string, masked bool, keyboard core.KeyboardType, autoComplete core.AutoComplete, value *core.Signal[string]) core.Node {
	return core.View{
		Class: "flex flex-col gap-1",
		Children: []core.Node{
			core.Text{
				Class:       inputLabelClass,
				ContentFunc: label,
			},
			base.Input{
				TestID:          testID,
				Class:           textInputClass,
				Value:           value.Get,
				PlaceholderFunc: placeholder,
				Masked:          masked,
				KeyboardType:    keyboard,
				AutoComplete:    autoComplete,
				NoAutoCorrect:   true,
				OnChange: func(text string) {
					value.Set(text)
				},
			},
		},
	}
}
