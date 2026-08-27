package ui

import "charm.land/bubbles/v2/list"

// sectionItem adapts a section to bubbles/list's DefaultItem interface. The
// `>` prefix on the title echoes manik-prakash.tech's own nav-label style
// ("\ education", "\ experience").
type sectionItem section

func (i sectionItem) Title() string       { return "> " + i.title }
func (i sectionItem) Description() string { return i.description }
func (i sectionItem) FilterValue() string { return i.title }

// menuDelegate builds a list delegate styled for the given theme. Shared by
// newMenu (construction) and RootModel.applyTheme (re-styling in place via
// list.Model.SetDelegate).
func menuDelegate(t Theme) list.ItemDelegate {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(t.Primary).BorderLeftForeground(t.Primary)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(t.Muted).BorderLeftForeground(t.Primary)
	return delegate
}

func newMenu(width, height int, t Theme) list.Model {
	items := make([]list.Item, len(sections))
	for idx, s := range sections {
		items[idx] = sectionItem(s)
	}

	m := list.New(items, menuDelegate(t), width, height)
	m.SetShowTitle(false)
	m.SetShowStatusBar(false)
	m.SetShowHelp(false)
	m.DisableQuitKeybindings()
	// `/` is reserved globally for the command palette (see command.go), so
	// the list's own built-in fuzzy filter is disabled to avoid a conflict.
	m.KeyMap.Filter.SetEnabled(false)

	return m
}
