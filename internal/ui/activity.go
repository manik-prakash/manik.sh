package ui

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/manik-prakash/manik.sh/internal/github"
)

// activityLoadedMsg carries the result of a background contribution-calendar
// fetch back into the bubbletea event loop.
type activityLoadedMsg struct {
	cal *github.Calendar
	err error
}

// activityModel shows a GitHub contribution heatmap. The fetch is async and
// cached at the github.Client level (shared across every SSH session), so
// only the very first visitor after a cache miss ever sees the spinner.
type activityModel struct {
	client   *github.Client
	username string

	loading bool
	loaded  bool
	cal     *github.Calendar
	err     error
	spinner spinner.Model
}

func newActivity(client *github.Client, username string, t Theme) activityModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(t.Secondary).Bold(true)
	return activityModel{client: client, username: username, spinner: s}
}

// ApplyTheme restyles the spinner for the given theme.
func (a *activityModel) ApplyTheme(t Theme) {
	a.spinner.Style = lipgloss.NewStyle().Foreground(t.Secondary).Bold(true)
}

// Load kicks off the fetch if it hasn't already run for this session. Safe
// to call every time the section is opened.
func (a *activityModel) Load() tea.Cmd {
	if a.loaded || a.loading {
		return nil
	}
	a.loading = true
	client, username := a.client, a.username
	fetch := func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cal, err := client.Calendar(ctx, username)
		return activityLoadedMsg{cal: cal, err: err}
	}
	return tea.Batch(a.spinner.Tick, fetch)
}

func (a activityModel) Update(msg tea.Msg) (activityModel, tea.Cmd) {
	switch msg := msg.(type) {
	case activityLoadedMsg:
		a.loading = false
		a.loaded = true
		a.cal = msg.cal
		a.err = msg.err
		return a, nil
	case spinner.TickMsg:
		if a.loading {
			var cmd tea.Cmd
			a.spinner, cmd = a.spinner.Update(msg)
			return a, cmd
		}
	}
	return a, nil
}

func (a activityModel) View(styles styleSet, t Theme) string {
	if a.loading {
		return a.spinner.View() + " loading GitHub activity...\n"
	}
	if a.err != nil || a.cal == nil {
		return styles.Error.Render("Activity data unavailable right now.") + "\n"
	}
	return renderHeatmap(a.cal, t.Primary, t.Faint)
}

// renderHeatmap draws the calendar as a 7-row (Sun-Sat), one-column-per-week
// grid of block characters shaded by a 5-level scale relative to the
// calendar's own busiest day.
func renderHeatmap(cal *github.Calendar, activeColor, dimColor color.Color) string {
	levels := []string{"·", "░", "▒", "▓", "█"}

	maxCount := 1
	for _, week := range cal.Weeks {
		for _, d := range week {
			if d.Count > maxCount {
				maxCount = d.Count
			}
		}
	}

	rows := make([]strings.Builder, 7)
	for _, week := range cal.Weeks {
		for row := range 7 {
			if row >= len(week) {
				rows[row].WriteByte(' ')
				continue
			}
			level := 0
			if count := week[row].Count; count > 0 {
				level = min(1+(count*3)/maxCount, 4)
			}
			style := lipgloss.NewStyle().Foreground(dimColor)
			if level > 0 {
				style = lipgloss.NewStyle().Foreground(activeColor)
			}
			rows[row].WriteString(style.Render(levels[level]))
		}
	}

	var out strings.Builder
	for _, r := range rows {
		out.WriteString(r.String())
		out.WriteByte('\n')
	}
	fmt.Fprintf(&out, "\n%d contributions in the last year\n", cal.Total)
	return out.String()
}
