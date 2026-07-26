package utils

import tea "charm.land/bubbletea/v2"

// NewAltView creates a new view with the given string and sets the AltScreen property to true.
func NewAltView(s string) tea.View {
	v := tea.NewView(s)
	v.AltScreen = true
	return v
}
