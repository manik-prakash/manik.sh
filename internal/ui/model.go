// Package ui implements the bubbletea TUI shown to SSH visitors.
package ui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/manik-prakash/sshManik/internal/content"
)

const tagline = "Full-stack engineer building |. Ex-Intern @ Arcon."

// RootModel is the top-level bubbletea model for a single SSH session. Every
// SSH connection gets its own independently instantiated RootModel.
type RootModel struct {
	width, height int
	ready         bool

	state   viewState
	history []viewState

	menu   list.Model
	static viewport.Model // About / Education / Contact

	experience   drilldown
	projects     drilldown
	achievements drilldown

	help help.Model
}

// NewRootModel creates a fresh, per-session root model.
func NewRootModel(width, height int) RootModel {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}

	m := RootModel{
		width:        width,
		height:       height,
		state:        viewMenu,
		menu:         newMenu(width, height),
		static:       viewport.New(viewport.WithWidth(width), viewport.WithHeight(height)),
		experience:   newDrilldown(toDetailItems(content.Experiences()), width, height),
		projects:     newDrilldown(toDetailItems(content.Projects()), width, height),
		achievements: newDrilldown(toDetailItems(content.Achievements()), width, height),
		help:         help.New(),
	}
	m.layout()
	return m
}

// toDetailItems adapts a concrete content slice (which already satisfies
// detailItem structurally) into the []detailItem the drilldown needs.
func toDetailItems[T detailItem](items []T) []detailItem {
	out := make([]detailItem, len(items))
	for i, it := range items {
		out[i] = it
	}
	return out
}

// Init implements tea.Model.
func (m RootModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.layout()
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.help.ShowAll = !m.help.ShowAll
			m.layout()
			return m, nil
		}

		switch m.state {
		case viewMenu:
			if msg.String() == "enter" || msg.String() == "l" {
				if item, ok := m.menu.SelectedItem().(sectionItem); ok {
					m.pushView(item.state)
				}
				return m, nil
			}

		case viewExperience, viewProjects, viewAchievements:
			d := m.activeDrilldown()
			switch msg.String() {
			case "enter", "l":
				d.Enter()
				return m, nil
			case "esc", "h", "backspace":
				if !d.Back() {
					m.popView()
				}
				return m, nil
			}

		default: // static viewport sections: About, Education, Contact
			switch msg.String() {
			case "esc", "h", "backspace":
				m.popView()
				return m, nil
			}
		}
	}

	return m.delegate(msg)
}

// delegate forwards msg to whichever sub-model is currently active.
func (m RootModel) delegate(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.state {
	case viewMenu:
		m.menu, cmd = m.menu.Update(msg)
	case viewExperience:
		m.experience, cmd = m.experience.Update(msg)
	case viewProjects:
		m.projects, cmd = m.projects.Update(msg)
	case viewAchievements:
		m.achievements, cmd = m.achievements.Update(msg)
	default:
		m.static, cmd = m.static.Update(msg)
	}
	return m, cmd
}

// activeDrilldown returns a pointer to the drilldown for the current state.
// Only valid when m.state is one of the three drilldown sections.
func (m *RootModel) activeDrilldown() *drilldown {
	switch m.state {
	case viewExperience:
		return &m.experience
	case viewProjects:
		return &m.projects
	case viewAchievements:
		return &m.achievements
	default:
		return nil
	}
}

// pushView navigates forward to state, remembering where we came from, and
// loads that section's content into the static viewport if applicable.
func (m *RootModel) pushView(state viewState) {
	m.history = append(m.history, m.state)
	m.state = state

	switch state {
	case viewAbout:
		m.static.SetContent(renderMarkdown(content.About(), m.width))
		m.static.GotoTop()
	case viewEducation:
		m.static.SetContent(renderMarkdown(content.EducationMarkdown(), m.width))
		m.static.GotoTop()
	case viewContact:
		m.static.SetContent(renderMarkdown(content.ContactMarkdown(), m.width))
		m.static.GotoTop()
	}
}

// popView returns to the previous view, or the menu if there is no history.
func (m *RootModel) popView() {
	if len(m.history) == 0 {
		m.state = viewMenu
		return
	}
	m.state = m.history[len(m.history)-1]
	m.history = m.history[:len(m.history)-1]
}

// layout recomputes header/footer heights and resizes every child component.
func (m *RootModel) layout() {
	header := m.headerView()
	footer := m.footerView()
	bodyHeight := max(m.height-lipgloss.Height(header)-lipgloss.Height(footer), 1)

	m.menu.SetSize(m.width, bodyHeight)
	m.static.SetWidth(m.width)
	m.static.SetHeight(bodyHeight)
	m.experience.SetSize(m.width, bodyHeight)
	m.projects.SetSize(m.width, bodyHeight)
	m.achievements.SetSize(m.width, bodyHeight)
}

func (m RootModel) headerView() string {
	if m.state == viewMenu {
		return lipgloss.JoinVertical(lipgloss.Left,
			bannerStyle.Render("Manik Prakash"),
			taglineStyle.Render(tagline),
		)
	}

	crumb := "Manik Prakash"
	for _, s := range sections {
		if s.state == m.state {
			crumb += " ▸ " + s.title
			break
		}
	}
	if d := m.activeDrilldown(); d != nil && d.showingDetail {
		if it, ok := d.list.SelectedItem().(detailItem); ok {
			crumb += " ▸ " + it.Title()
		}
	}
	return breadcrumbStyle.Width(m.width).Render(crumb)
}

func (m RootModel) footerView() string {
	var k help.KeyMap = detailKeyMap{}
	switch m.state {
	case viewMenu:
		k = keys
	case viewExperience, viewProjects, viewAchievements:
		if d := m.activeDrilldown(); d != nil && !d.showingDetail {
			k = keys
		}
	}
	return footerStyle.Width(m.width).Render(m.help.View(k))
}

// View implements tea.Model.
func (m RootModel) View() tea.View {
	header := m.headerView()
	footer := m.footerView()

	var body string
	switch m.state {
	case viewMenu:
		body = m.menu.View()
	case viewExperience:
		body = m.experience.View()
	case viewProjects:
		body = m.projects.View()
	case viewAchievements:
		body = m.achievements.View()
	default:
		body = m.static.View()
	}

	page := lipgloss.JoinVertical(lipgloss.Left, header, bodyStyle.Render(body), footer)

	v := tea.NewView(page)
	v.AltScreen = true
	return v
}
