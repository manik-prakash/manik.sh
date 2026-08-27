package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/manik-prakash/manik.sh/internal/github"
)

func keyMsg(text string, code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Text: text, Code: code})
}

func typeString(m RootModel, s string) RootModel {
	for _, r := range s {
		next, _ := m.Update(keyMsg(string(r), r))
		m = next.(RootModel)
	}
	return m
}

// newSizedModel builds a model, resizes it, and skips the boot sequence
// (any keypress dismisses it instantly) so tests can drive real navigation.
func newSizedModel(t *testing.T) RootModel {
	t.Helper()
	m := NewRootModel(0, 0, github.NewClient(""), "manik-prakash")

	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(RootModel)

	if !m.booting {
		t.Fatalf("expected a fresh model to start in the boot sequence")
	}
	next, _ = m.Update(keyMsg(" ", ' '))
	m = next.(RootModel)
	if m.booting {
		t.Fatalf("expected any keypress to skip the boot sequence")
	}
	return m
}

// TestFirstKeypressSkipsBootAndStillActs reproduces a real user report: typing
// "/theme list" immediately on connect appeared to do nothing. Root cause:
// the very first keypress of a session was being swallowed entirely just to
// dismiss the boot sequence, so a leading "/" only skipped the boot screen
// and never opened the command palette — the user would have needed to press
// "/" a second time.
func TestFirstKeypressSkipsBootAndStillActs(t *testing.T) {
	m := NewRootModel(0, 0, github.NewClient(""), "manik-prakash")
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(RootModel)

	if !m.booting {
		t.Fatalf("expected a fresh model to start in the boot sequence")
	}

	// The very first keypress of the whole session is "/" - as a real user
	// typing "/theme list" right away would send.
	next, _ = m.Update(keyMsg("/", '/'))
	m = next.(RootModel)

	if m.booting {
		t.Fatalf("expected the first keypress to also end the boot sequence")
	}
	if !m.command.active {
		t.Fatalf("expected that same first '/' keypress to also open the command palette, not just dismiss the boot screen")
	}
}

func TestMenuShowsAllSections(t *testing.T) {
	m := newSizedModel(t)
	v := m.View().Content
	// The gradient banner styles each character separately, breaking up the
	// literal "MANIK PRAKASH" substring, so check the tagline (single style,
	// contiguous) and the `>`-prefixed section titles instead.
	for _, want := range []string{tagline, "About", "Education", "Experience", "Projects", "Achievements", "Activity", "Contact"} {
		if !strings.Contains(v, want) {
			t.Errorf("expected menu view to contain %q, got: %q", want, v)
		}
	}
}

func TestMouseModeEnabled(t *testing.T) {
	m := newSizedModel(t)
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("expected MouseModeCellMotion, got %v", got)
	}
}

func TestStaticSectionShowsRealContent(t *testing.T) {
	m := newSizedModel(t)

	// About is the first menu item.
	next, _ := m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if m.state != viewAbout {
		t.Fatalf("expected state viewAbout, got %v", m.state)
	}
	if !strings.Contains(m.View().Content, "Ex-Intern") {
		t.Fatalf("expected About view to contain real bio content, got: %q", m.View().Content)
	}

	next, _ = m.Update(keyMsg("", tea.KeyEscape))
	m = next.(RootModel)
	if m.state != viewMenu {
		t.Fatalf("expected esc to return to menu, got %v", m.state)
	}
}

func TestExperienceDrilldownShowsRealContent(t *testing.T) {
	m := newSizedModel(t)

	// Down twice: About -> Education -> Experience.
	next, _ := m.Update(keyMsg("j", 'j'))
	m = next.(RootModel)
	next, _ = m.Update(keyMsg("j", 'j'))
	m = next.(RootModel)
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if m.state != viewExperience {
		t.Fatalf("expected state viewExperience, got %v", m.state)
	}
	if !strings.Contains(m.View().Content, "Arcon") {
		t.Fatalf("expected experience list to mention Arcon, got: %q", m.View().Content)
	}

	// Enter drills into the first (selected) experience's detail.
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)
	if !m.experience.showingDetail {
		t.Fatalf("expected experience drilldown to be showing detail")
	}
	if !strings.Contains(m.View().Content, ".NET") {
		t.Fatalf("expected Arcon detail body to render, got: %q", m.View().Content)
	}

	// esc: detail -> list (still in viewExperience).
	next, _ = m.Update(keyMsg("", tea.KeyEscape))
	m = next.(RootModel)
	if m.state != viewExperience || m.experience.showingDetail {
		t.Fatalf("expected esc to return to the experience list, got state=%v showingDetail=%v", m.state, m.experience.showingDetail)
	}

	// esc again: list -> menu.
	next, _ = m.Update(keyMsg("", tea.KeyEscape))
	m = next.(RootModel)
	if m.state != viewMenu {
		t.Fatalf("expected second esc to return to menu, got %v", m.state)
	}
}

func TestQuitSendsCommand(t *testing.T) {
	m := newSizedModel(t)
	_, cmd := m.Update(keyMsg("q", 'q'))
	if cmd == nil {
		t.Fatalf("expected quit command after q")
	}
}

func TestCommandPaletteNavigatesToSection(t *testing.T) {
	m := newSizedModel(t)

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	if !m.command.active {
		t.Fatalf("expected / to open the command palette")
	}

	m = typeString(m, "cd contact")
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if m.command.active {
		t.Fatalf("expected the command palette to close after a successful command")
	}
	if m.state != viewContact {
		t.Fatalf("expected 'cd contact' to navigate to viewContact, got %v", m.state)
	}
}

func TestCommandPaletteUnknownCommandShowsError(t *testing.T) {
	m := newSizedModel(t)

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	m = typeString(m, "nonsense")
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if !m.command.active {
		t.Fatalf("expected the palette to stay open after an unknown command")
	}
	if !m.command.feedbackIsError {
		t.Fatalf("expected feedbackIsError to be true for an unknown command")
	}
	if !strings.Contains(m.command.feedback, "command not found") {
		t.Fatalf("expected an in-voice error message, got: %q", m.command.feedback)
	}
}

func TestCommandPaletteEscCloses(t *testing.T) {
	m := newSizedModel(t)

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	next, _ = m.Update(keyMsg("", tea.KeyEscape))
	m = next.(RootModel)

	if m.command.active {
		t.Fatalf("expected esc to close the command palette")
	}
	if m.state != viewMenu {
		t.Fatalf("expected esc-closing the palette to leave state untouched, got %v", m.state)
	}
}

func TestCommandPaletteSwitchesTheme(t *testing.T) {
	m := newSizedModel(t)
	if m.theme.Slug != "teal" {
		t.Fatalf("expected a fresh model to start on the default 'teal' theme, got %s", m.theme.Slug)
	}

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	m = typeString(m, "theme dracula")
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if m.command.active {
		t.Fatalf("expected the palette to close after a successful theme switch")
	}
	if m.theme.Slug != "dracula" {
		t.Fatalf("expected theme to switch to dracula, got %s", m.theme.Slug)
	}
}

func TestCommandPaletteThemeListDoesNotCloseOrError(t *testing.T) {
	m := newSizedModel(t)

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	m = typeString(m, "theme list")
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if !m.command.active {
		t.Fatalf("expected 'theme list' to keep the palette open")
	}
	if m.command.feedbackIsError {
		t.Fatalf("expected 'theme list' feedback to not be an error")
	}
	if !strings.Contains(m.command.feedback, "dracula") {
		t.Fatalf("expected the theme list to mention 'dracula', got: %q", m.command.feedback)
	}
}

func TestCommandPaletteUnknownThemeShowsError(t *testing.T) {
	m := newSizedModel(t)

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	m = typeString(m, "theme nonexistent")
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if m.theme.Slug != "teal" {
		t.Fatalf("expected theme to remain unchanged after an unknown theme name, got %s", m.theme.Slug)
	}
	if !m.command.feedbackIsError || !strings.Contains(m.command.feedback, "theme not found") {
		t.Fatalf("expected an in-voice theme-not-found error, got feedback=%q isError=%v", m.command.feedback, m.command.feedbackIsError)
	}
}

func TestReconnectAlwaysStartsOnDefaultTheme(t *testing.T) {
	m := newSizedModel(t)
	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	m = typeString(m, "theme matrix")
	next, _ = m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)
	if m.theme.Slug != "matrix" {
		t.Fatalf("setup failed: expected theme matrix, got %s", m.theme.Slug)
	}

	fresh := newSizedModel(t)
	if fresh.theme.Slug != "teal" {
		t.Fatalf("expected a new session to start on the default theme regardless of other sessions, got %s", fresh.theme.Slug)
	}
}

func TestActivitySectionShowsFallbackWithoutToken(t *testing.T) {
	m := newSizedModel(t)

	next, _ := m.Update(keyMsg("/", '/'))
	m = next.(RootModel)
	m = typeString(m, "cd activity")
	next, cmd := m.Update(keyMsg("", tea.KeyEnter))
	m = next.(RootModel)

	if m.state != viewActivity {
		t.Fatalf("expected 'cd activity' to navigate to viewActivity, got %v", m.state)
	}
	if cmd == nil {
		t.Fatalf("expected entering Activity to kick off a load command")
	}

	// tea.Batch's Cmd, when run, yields a BatchMsg of the individual Cmds
	// (the real bubbletea runtime would run each concurrently); simulate
	// that here to reach the activityLoadedMsg that carries the no-token
	// error into the model.
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("expected the activity load command to be a tea.Batch")
	}
	for _, c := range batch {
		if msg := c(); msg != nil {
			next, _ = m.Update(msg)
			m = next.(RootModel)
		}
	}

	if !strings.Contains(m.View().Content, "unavailable") {
		t.Fatalf("expected a fallback message with no GITHUB_TOKEN configured, got: %q", m.View().Content)
	}
}
