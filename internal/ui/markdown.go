package ui

import "charm.land/glamour/v2"

// renderMarkdown renders md to styled ANSI at the given wrap width, using
// the named glamour standard style (e.g. "dark", "light", "dracula",
// "tokyo-night", "ascii" — see theme.go). Falls back to the raw markdown if
// the renderer fails to construct, so a bad style name never takes down a
// session.
func renderMarkdown(md string, width int, glamourStyle string) string {
	if width < 20 {
		width = 20
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(glamourStyle),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return md
	}
	out, err := r.Render(md)
	if err != nil {
		return md
	}
	return out
}
