package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// bootLines is the terse "system log" shown once per session before the
// menu appears — the single deliberate motion moment in the app.
var bootLines = []string{
	"Establishing session...",
	"Loading profile: manik...",
	"Ready.",
}

const bootLineInterval = 250 * time.Millisecond

type bootTickMsg struct{}

// bootModel drives the boot-sequence animation. It reveals bootLines one at
// a time via tea.Tick and is skippable instantly on any keypress.
type bootModel struct {
	linesShown int
}

// newBoot starts with the first line already visible, so the screen isn't
// blank while the first tick is in flight.
func newBoot() bootModel {
	return bootModel{linesShown: 1}
}

func bootTick() tea.Cmd {
	return tea.Tick(bootLineInterval, func(time.Time) tea.Msg { return bootTickMsg{} })
}

// Advance reveals the next line. It reports whether the sequence is now
// complete (all lines shown).
func (b *bootModel) Advance() bool {
	if b.linesShown < len(bootLines) {
		b.linesShown++
	}
	return b.linesShown >= len(bootLines)
}

func (b bootModel) View(styles styleSet) string {
	var out strings.Builder
	for i := range b.linesShown {
		out.WriteString(styles.Prompt.Render("$ ") + bootLines[i] + "\n")
	}
	return out.String()
}
