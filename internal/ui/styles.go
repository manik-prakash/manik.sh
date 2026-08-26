package ui

import "charm.land/lipgloss/v2"

// Palette: Dracula-inspired, matches the convention used by real-world
// wish/bubbletea portfolios (e.g. hi.omerduran.dev).
var (
	colorAccent = lipgloss.Color("212") // pink
	colorMuted  = lipgloss.Color("243") // gray
	colorFaint  = lipgloss.Color("238")
)

var (
	bannerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	taglineStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true)

	breadcrumbStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colorFaint)

	footerStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(colorFaint)

	bodyStyle = lipgloss.NewStyle().Padding(0, 1)
)
