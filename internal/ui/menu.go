package ui

import "charm.land/bubbles/v2/list"

// sectionItem adapts a section to bubbles/list's DefaultItem interface.
type sectionItem section

func (i sectionItem) Title() string       { return i.title }
func (i sectionItem) Description() string { return i.description }
func (i sectionItem) FilterValue() string { return i.title }

func newMenu(width, height int) list.Model {
	items := make([]list.Item, len(sections))
	for idx, s := range sections {
		items[idx] = sectionItem(s)
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(colorAccent).BorderLeftForeground(colorAccent)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(colorMuted).BorderLeftForeground(colorAccent)

	m := list.New(items, delegate, width, height)
	m.Title = "Manik Prakash"
	m.Styles.Title = bannerStyle
	m.SetShowStatusBar(false)
	m.SetShowHelp(false)
	m.DisableQuitKeybindings()

	return m
}
