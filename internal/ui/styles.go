package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// bodyStyle carries no theme-dependent color, so it stays a plain constant.
var bodyStyle = lipgloss.NewStyle().Padding(0, 1)

// styleSet is every theme-dependent style used across the app, rebuilt
// whenever the active Theme changes (see RootModel.applyTheme).
type styleSet struct {
	Tagline    lipgloss.Style
	Breadcrumb lipgloss.Style
	Footer     lipgloss.Style
	Prompt     lipgloss.Style
	Error      lipgloss.Style
}

// buildStyles computes a fresh styleSet from a Theme. Cheap enough to call
// on every theme switch — just a handful of NewStyle calls.
func buildStyles(t Theme) styleSet {
	return styleSet{
		Tagline: lipgloss.NewStyle().
			Foreground(t.Muted).
			Italic(true),

		Breadcrumb: lipgloss.NewStyle().
			Foreground(t.Secondary).
			Bold(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(t.Faint),

		Footer: lipgloss.NewStyle().
			Foreground(t.Muted).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(t.Faint),

		Prompt: lipgloss.NewStyle().Foreground(t.Secondary).Bold(true),
		Error:  lipgloss.NewStyle().Foreground(t.Error),
	}
}

// gradientText renders s with a per-character gradient blend from the
// theme's primary to secondary color, via lipgloss's built-in CIELAB color
// interpolation. Used once, for the name banner — the single deliberate
// flourish in the app.
func gradientText(s string, t Theme) string {
	runes := []rune(s)
	stops := lipgloss.Blend1D(len(runes), t.Primary, t.Secondary)

	var b strings.Builder
	for i, r := range runes {
		if r == ' ' {
			b.WriteRune(r)
			continue
		}
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(stops[i]).Render(string(r)))
	}
	return b.String()
}
