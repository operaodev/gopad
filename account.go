package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/ui/screens"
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
	return screens.Account(screens.AccountProps{
		ScreenTestID: "account-screen",
		TitleTestID:  "account-title",
		FormTestID:   "account-form",
		Title:        locales.AccountTitle(m.cx),
		Subtitle:     locales.AccountSubtitle(m.cx),
		SectionTitle: func() string {
			if m.accountCreating.Get() {
				return locales.AccountCreate(m.cx)
			}
			return locales.AccountSignIn(m.cx)
		},

		Email:      m.accountEmail.Get,
		Password:   m.accountPassword.Get,
		Confirm:    m.accountConfirm.Get,
		OnEmail:    m.accountEmail.Set,
		OnPassword: m.accountPassword.Set,
		OnConfirm:  m.accountConfirm.Set,

		EmailLabel:          locales.AccountEmail(m.cx),
		EmailPlaceholder:    locales.AccountEmailPlaceholder(m.cx),
		PasswordLabel:       locales.AccountPassword(m.cx),
		PasswordPlaceholder: locales.AccountPasswordPlaceholder(m.cx),
		ConfirmLabel:        locales.AccountConfirmPassword(m.cx),
		ConfirmPlaceholder:  locales.AccountConfirmPasswordPlaceholder(m.cx),
		SignInLabel:         locales.AccountSignIn(m.cx),
		CreateLabel:         locales.AccountCreate(m.cx),
		BackToSignInLabel:   locales.AccountBackToSignIn(m.cx),

		Creating: m.accountCreating.Get,
		SignIn:   func() {},
		Create:   func() {},
		ShowCreate: func() {
			m.accountConfirm.Set("")
			m.accountCreating.Set(true)
		},
		BackToSignIn: func() {
			m.accountConfirm.Set("")
			m.accountCreating.Set(false)
		},
	})
}
