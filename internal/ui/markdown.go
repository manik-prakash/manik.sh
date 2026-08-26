package ui

import "charm.land/glamour/v2"

// renderMarkdown renders md to styled ANSI at the given wrap width. Falls
// back to the raw markdown if the renderer fails to construct (should not
// happen with the built-in "dark" style, but this keeps a render error from
// ever taking down a session).
func renderMarkdown(md string, width int) string {
	if width < 20 {
		width = 20
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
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
