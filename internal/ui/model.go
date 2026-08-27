// Package ui implements the bubbletea TUI shown to SSH visitors.
package ui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/manik-prakash/manik.sh/internal/content"
	"github.com/manik-prakash/manik.sh/internal/github"
)

const tagline = "Full-stack engineer building |. Ex-Intern @ Arcon."
const shellUser = "manik@ssh"

// RootModel is the top-level bubbletea model for a single SSH session. Every
// SSH connection gets its own independently instantiated RootModel.
type RootModel struct {
	width, height int
	ready         bool

	booting bool
	boot    bootModel
	command commandModel

	theme  Theme
	styles styleSet

	state   viewState
	history []viewState

	menu      list.Model
	static    viewport.Model // About / Education / Contact
	staticRaw string         // last raw markdown set on `static`, for re-theming

	experience   drilldown
	projects     drilldown
	achievements drilldown
	activity     activityModel

	help help.Model
}

// NewRootModel creates a fresh, per-session root model. gh is shared across
// every session (it owns its own internal cache), so passing the same
// *github.Client into every call means the whole server makes at most one
// GitHub API call per cache TTL window.
func NewRootModel(width, height int, gh *github.Client, githubUsername string) RootModel {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}

	theme := defaultTheme()
	m := RootModel{
		width:        width,
		height:       height,
		booting:      true,
		boot:         newBoot(),
		command:      newCommand(),
		theme:        theme,
		styles:       buildStyles(theme),
		state:        viewMenu,
		menu:         newMenu(width, height, theme),
		static:       viewport.New(viewport.WithWidth(width), viewport.WithHeight(height)),
		experience:   newDrilldown(toDetailItems(content.Experiences()), width, height, theme),
		projects:     newDrilldown(toDetailItems(content.Projects()), width, height, theme),
		achievements: newDrilldown(toDetailItems(content.Achievements()), width, height, theme),
		activity:     newActivity(gh, githubUsername, theme),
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
	if m.booting {
		return bootTick()
	}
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

	case bootTickMsg:
		if !m.booting {
			return m, nil
		}
		if done := m.boot.Advance(); done {
			m.booting = false
			return m, nil
		}
		return m, bootTick()

	case tea.KeyPressMsg:
		if m.booting {
			m.booting = false
			// Fall through: this same keypress still performs its normal
			// action (e.g. a leading "/" both dismisses the boot screen and
			// opens the command palette in one go), rather than being
			// silently swallowed just to end the boot sequence.
		}

		if m.command.active {
			switch msg.String() {
			case "esc":
				m.command.Close()
				return m, nil
			case "enter":
				cmd := m.runCommand()
				return m, cmd
			default:
				var cmd tea.Cmd
				m.command, cmd = m.command.Update(msg)
				return m, cmd
			}
		}

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.help.ShowAll = !m.help.ShowAll
			m.layout()
			return m, nil
		case "/":
			cmd := m.command.Open()
			return m, cmd
		}

		switch m.state {
		case viewMenu:
			if msg.String() == "enter" || msg.String() == "l" {
				if item, ok := m.menu.SelectedItem().(sectionItem); ok {
					cmd := m.pushView(item.state)
					return m, cmd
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

		default: // About, Education, Contact, Activity
			switch msg.String() {
			case "esc", "h", "backspace":
				m.popView()
				return m, nil
			}
		}
	}

	return m.delegate(msg)
}

// runCommand parses and executes the command palette's current input.
func (m *RootModel) runCommand() tea.Cmd {
	result := parseCommand(m.command.input.Value())
	switch result.action {
	case actionNavigate:
		m.command.Close()
		return m.pushView(result.target)
	case actionHelp:
		m.command.Close()
		m.help.ShowAll = true
		m.layout()
		return nil
	case actionQuit:
		return tea.Quit
	case actionTheme:
		m.command.Close()
		m.applyTheme(result.theme)
		return nil
	case actionThemeList:
		m.command.feedback = "available themes: " + themeList()
		m.command.feedbackIsError = false
		m.command.input.SetValue("")
		// The feedback line makes the footer one row taller. In AltScreen
		// mode the renderer's frame size is fixed to the terminal's actual
		// dimensions, so without recomputing layout() here the body area
		// stays sized for the old, shorter footer and this new line gets
		// silently clipped off the bottom of the screen.
		m.layout()
		return nil
	case actionError:
		m.command.feedback = result.message
		m.command.feedbackIsError = true
		m.command.input.SetValue("")
		m.layout()
		return nil
	default:
		m.command.Close()
		return nil
	}
}

// applyTheme switches the active Theme, restyling every child component in
// place: the menu and drilldown list delegates, the activity spinner, and
// whatever markdown is currently on screen (re-rendered at the new theme's
// glamour style).
func (m *RootModel) applyTheme(t Theme) {
	m.theme = t
	m.styles = buildStyles(t)

	m.menu.SetDelegate(menuDelegate(t))
	m.experience.ApplyTheme(t)
	m.projects.ApplyTheme(t)
	m.achievements.ApplyTheme(t)
	m.activity.ApplyTheme(t)

	if m.staticRaw != "" {
		m.static.SetContent(renderMarkdown(m.staticRaw, m.width, t.GlamourStyle))
	}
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
	case viewActivity:
		m.activity, cmd = m.activity.Update(msg)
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
// loads that section's content (or kicks off its async fetch) as needed.
func (m *RootModel) pushView(state viewState) tea.Cmd {
	m.history = append(m.history, m.state)
	m.state = state

	switch state {
	case viewAbout:
		m.staticRaw = content.About()
		m.static.SetContent(renderMarkdown(m.staticRaw, m.width, m.theme.GlamourStyle))
		m.static.GotoTop()
	case viewEducation:
		m.staticRaw = content.EducationMarkdown()
		m.static.SetContent(renderMarkdown(m.staticRaw, m.width, m.theme.GlamourStyle))
		m.static.GotoTop()
	case viewContact:
		m.staticRaw = content.ContactMarkdown()
		m.static.SetContent(renderMarkdown(m.staticRaw, m.width, m.theme.GlamourStyle))
		m.static.GotoTop()
	case viewActivity:
		return m.activity.Load()
	}
	return nil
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
			gradientText("MANIK PRAKASH", m.theme),
			m.styles.Tagline.Render(tagline),
		)
	}

	path := ""
	for _, s := range sections {
		if s.state == m.state {
			path = s.slug
			break
		}
	}
	if d := m.activeDrilldown(); d != nil && d.showingDetail {
		if it, ok := d.list.SelectedItem().(detailItem); ok {
			path += "/" + slugify(it.Title())
		}
	}

	crumb := m.styles.Prompt.Render(shellUser+" ~ $ ") + "cd " + path
	return m.styles.Breadcrumb.Width(m.width).Render(crumb)
}

func (m RootModel) footerView() string {
	if m.command.active {
		return m.styles.Footer.Width(m.width).Render(m.command.View(m.styles))
	}

	var k help.KeyMap = detailKeyMap{}
	switch m.state {
	case viewMenu:
		k = keys
	case viewExperience, viewProjects, viewAchievements:
		if d := m.activeDrilldown(); d != nil && !d.showingDetail {
			k = keys
		}
	}
	return m.styles.Footer.Width(m.width).Render(m.help.View(k))
}

// View implements tea.Model.
func (m RootModel) View() tea.View {
	var page string
	if m.booting {
		page = bodyStyle.Render(m.boot.View(m.styles))
	} else {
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
		case viewActivity:
			body = m.activity.View(m.styles, m.theme)
		default:
			body = m.static.View()
		}

		page = lipgloss.JoinVertical(lipgloss.Left, header, bodyStyle.Render(body), footer)
	}

	v := tea.NewView(page)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// slugify turns a detail item's title into a short path-like segment for the
// shell-prompt breadcrumb, e.g. "Summer Intern · Arcon" -> "summer-intern-arcon".
func slugify(s string) string {
	var b strings.Builder
	lastHyphen := true
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastHyphen = false
		default:
			if !lastHyphen {
				b.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
