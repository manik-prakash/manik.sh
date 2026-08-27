package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// commandModel is the `/`-triggered command palette, mirroring
// manik-prakash.tech's own "press / for terminal" feature.
type commandModel struct {
	input           textinput.Model
	active          bool
	feedback        string
	feedbackIsError bool
}

func newCommand() commandModel {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "whoami, cd <section>, theme <name>, resume, contact, help, exit"
	return commandModel{input: ti}
}

// Open shows the palette, ready for input.
func (c *commandModel) Open() tea.Cmd {
	c.active = true
	c.feedback = ""
	c.input.SetValue("")
	return c.input.Focus()
}

// Close hides the palette without acting on its contents.
func (c *commandModel) Close() {
	c.active = false
	c.input.Blur()
}

func (c commandModel) Update(msg tea.Msg) (commandModel, tea.Cmd) {
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	return c, cmd
}

func (c commandModel) View(styles styleSet) string {
	view := styles.Prompt.Render(c.input.View())
	if c.feedback != "" {
		if c.feedbackIsError {
			view += "\n" + styles.Error.Render(c.feedback)
		} else {
			view += "\n" + styles.Prompt.Render(c.feedback)
		}
	}
	return view
}

// commandAction describes what a parsed command should make the RootModel
// do, since command.go has no access to RootModel's navigation state.
type commandAction int

const (
	actionNone commandAction = iota
	actionNavigate
	actionHelp
	actionQuit
	actionError
	actionTheme
	actionThemeList
)

type commandResult struct {
	action  commandAction
	target  viewState
	theme   Theme
	message string
}

// parseCommand interprets one command-palette line. Section and theme
// lookups are prefix-matched so "cd exp" reaches Experience and "theme drac"
// reaches Dracula.
func parseCommand(raw string) commandResult {
	fields := strings.Fields(strings.TrimSpace(raw))
	if len(fields) == 0 {
		return commandResult{action: actionNone}
	}

	cmd := strings.ToLower(fields[0])
	arg := strings.ToLower(strings.Join(fields[1:], " "))

	switch cmd {
	case "whoami":
		return commandResult{action: actionNavigate, target: viewAbout}
	case "resume", "contact":
		return commandResult{action: actionNavigate, target: viewContact}
	case "help", "?":
		return commandResult{action: actionHelp}
	case "clear", "menu":
		return commandResult{action: actionNavigate, target: viewMenu}
	case "cd":
		if arg == "" {
			return commandResult{action: actionNavigate, target: viewMenu}
		}
		if target, ok := matchSection(arg); ok {
			return commandResult{action: actionNavigate, target: target}
		}
		return commandResult{action: actionError, message: "cd: no such section: " + arg}
	case "theme":
		if arg == "" || arg == "list" {
			return commandResult{action: actionThemeList}
		}
		if t, ok := themeBySlug(arg); ok {
			return commandResult{action: actionTheme, theme: t}
		}
		return commandResult{action: actionError, message: "theme not found: " + arg + " — try `theme list`"}
	case "exit", "quit":
		return commandResult{action: actionQuit}
	default:
		return commandResult{action: actionError, message: "command not found: " + cmd + " — try help"}
	}
}

func matchSection(arg string) (viewState, bool) {
	for _, s := range sections {
		if strings.HasPrefix(s.slug, arg) || strings.Contains(strings.ToLower(s.title), arg) {
			return s.state, true
		}
	}
	return viewMenu, false
}
