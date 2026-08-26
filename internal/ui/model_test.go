package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func keyMsg(text string, code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Text: text, Code: code})
}

func newSizedModel(t *testing.T) RootModel {
	t.Helper()
	m := NewRootModel(0, 0)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(RootModel)
}

func TestMenuShowsAllSections(t *testing.T) {
	m := newSizedModel(t)
	v := m.View().Content
	for _, want := range []string{"Manik Prakash", "About", "Education", "Experience", "Projects", "Achievements", "Contact"} {
		if !strings.Contains(v, want) {
			t.Errorf("expected menu view to contain %q, got: %q", want, v)
		}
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
