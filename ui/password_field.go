package ui

import "github.com/xmhrnx/giode/v2"

// newPasswordField is a masked field for a backup password.
func newPasswordField(placeholder string) *giode.InputElement {
	return giode.Input.Text(placeholder, giode.Styles{BorderRadius: 10, Background: "theme.background", BorderColor: "theme.border",
		Padding: giode.SymmetricInset(16, 14), FontSize: 16}).Password(true).Autofill(giode.AutofillNewPassword)
}
