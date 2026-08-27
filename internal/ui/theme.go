package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// Theme is a self-contained color identity: a small accent palette plus a
// matching glamour markdown style, so switching themes keeps the chrome and
// the rendered markdown coherent with each other.
type Theme struct {
	Slug         string
	Label        string
	Primary      color.Color // banner, accents, selection
	Secondary    color.Color // tags, dates, prompts
	Muted        color.Color // descriptions, help text
	Faint        color.Color // borders
	Error        color.Color // command-not-found, fallbacks
	GlamourStyle string
}

// c is shorthand for lipgloss.Color(s), used throughout the themes table.
// An empty string yields lipgloss's "no color" value, used by the ascii
// theme to fall back to the terminal's own default foreground.
func c(s string) color.Color { return lipgloss.Color(s) }

// newTheme is a small constructor so each themes-table entry stays one line.
func newTheme(slug, label, primary, secondary, muted, faint, errorColor, glamourStyle string) Theme {
	return Theme{
		Slug: slug, Label: label,
		Primary: c(primary), Secondary: c(secondary), Muted: c(muted), Faint: c(faint), Error: c(errorColor),
		GlamourStyle: glamourStyle,
	}
}

// themes is the curated set, ordered dark to light. themes[0] is the
// default a fresh session starts on.
var themes = []Theme{
	newTheme("teal", "Teal", "#5FD7C4", "#E0A458", "243", "238", "#E06C75", "dark"),
	newTheme("dracula", "Dracula", "#BD93F9", "#FF79C6", "#6272A4", "#44475A", "#FF5555", "dracula"),
	newTheme("matrix", "Matrix", "#00FF41", "#008F11", "#3A5F3A", "#1F3B1F", "#FF3333", "dark"),
	newTheme("nord", "Nord", "#88C0D0", "#EBCB8B", "#4C566A", "#434C5E", "#BF616A", "dark"),
	newTheme("gruvbox", "Gruvbox", "#FE8019", "#FABD2F", "#928374", "#3C3836", "#FB4934", "dark"),
	newTheme("monokai", "Monokai", "#A6E22E", "#E6DB74", "#75715E", "#49483E", "#F92672", "dark"),
	newTheme("one-dark", "One Dark", "#61AFEF", "#E5C07B", "#5C6370", "#3E4451", "#E06C75", "dark"),
	newTheme("tokyo-night", "Tokyo Night", "#7AA2F7", "#BB9AF7", "#565F89", "#414868", "#F7768E", "tokyo-night"),
	newTheme("catppuccin-mocha", "Catppuccin Mocha", "#CBA6F7", "#FAB387", "#6C7086", "#45475A", "#F38BA8", "dark"),
	newTheme("amber", "Amber", "#FFB000", "#CC8B00", "#7A5C1E", "#3D2E0F", "#FF4444", "dark"),
	newTheme("solarized-dark", "Solarized Dark", "#268BD2", "#B58900", "#586E75", "#073642", "#DC322F", "dark"),
	newTheme("solarized-light", "Solarized Light", "#268BD2", "#CB4B16", "#93A1A1", "#EEE8D5", "#DC322F", "light"),
	newTheme("catppuccin-latte", "Catppuccin Latte", "#8839EF", "#FE640B", "#9CA0B0", "#CCD0DA", "#D20F39", "light"),
	newTheme("paper", "Paper", "#2563EB", "#B45309", "#6B7280", "#D1D5DB", "#DC2626", "light"),
	newTheme("ascii", "ASCII", "", "", "", "", "", "ascii"),
}

// defaultTheme is the theme every fresh session starts on.
func defaultTheme() Theme { return themes[0] }

// themeBySlug prefix-matches arg against each theme's slug or label,
// mirroring matchSection's behavior for `cd <section>`.
func themeBySlug(arg string) (Theme, bool) {
	arg = strings.ToLower(strings.TrimSpace(arg))
	for _, t := range themes {
		if strings.HasPrefix(t.Slug, arg) || strings.Contains(strings.ToLower(t.Label), arg) {
			return t, true
		}
	}
	return Theme{}, false
}

// themeList renders the available slugs as a single comma-separated line,
// for the `theme` / `theme list` command.
func themeList() string {
	names := make([]string, len(themes))
	for i, t := range themes {
		names[i] = t.Slug
	}
	return strings.Join(names, ", ")
}
