package ui

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// detailItem is the shape a content entry must satisfy to be shown in a
// list->detail drilldown screen (Experience, Projects, Achievements all
// implement this directly, with zero UI-side wrapping).
type detailItem interface {
	list.DefaultItem
	Markdown() string
}

// drilldown is a reusable list+detail pattern: a bubbles/list index that,
// on enter, opens a glamour-rendered viewport for the selected item. esc
// steps back from detail to list; the caller (RootModel) is responsible for
// stepping back from list to menu once the drilldown reports it's exhausted.
type drilldown struct {
	list          list.Model
	detail        viewport.Model
	items         []detailItem
	showingDetail bool
	width, height int
}

func newDrilldown(items []detailItem, width, height int) drilldown {
	listItems := make([]list.Item, len(items))
	for i, it := range items {
		listItems[i] = it
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(colorAccent).BorderLeftForeground(colorAccent)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(colorMuted).BorderLeftForeground(colorAccent)

	l := list.New(listItems, delegate, width, height)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	d := drilldown{
		list:   l,
		detail: viewport.New(viewport.WithWidth(width), viewport.WithHeight(height)),
		items:  items,
	}
	d.SetSize(width, height)
	return d
}

// SetSize resizes both the list and the detail viewport, re-wrapping the
// currently open detail's markdown at the new width.
func (d *drilldown) SetSize(width, height int) {
	d.width, d.height = width, height
	d.list.SetSize(width, height)
	d.detail.SetWidth(width)
	d.detail.SetHeight(height)
	if d.showingDetail {
		d.renderSelected()
	}
}

func (d *drilldown) renderSelected() {
	if it, ok := d.list.SelectedItem().(detailItem); ok {
		d.detail.SetContent(renderMarkdown(it.Markdown(), d.width))
	}
}

// Enter opens the detail view for the currently selected list item. It's a
// no-op if the list is empty.
func (d *drilldown) Enter() {
	if len(d.items) == 0 {
		return
	}
	d.showingDetail = true
	d.renderSelected()
	d.detail.GotoTop()
}

// Back steps from detail back to the list. It reports whether it consumed
// the back action (true) or was already showing the list (false), in which
// case the caller should navigate up a level itself.
func (d *drilldown) Back() bool {
	if d.showingDetail {
		d.showingDetail = false
		return true
	}
	return false
}

func (d drilldown) Update(msg tea.Msg) (drilldown, tea.Cmd) {
	var cmd tea.Cmd
	if d.showingDetail {
		d.detail, cmd = d.detail.Update(msg)
	} else {
		d.list, cmd = d.list.Update(msg)
	}
	return d, cmd
}

func (d drilldown) View() string {
	if d.showingDetail {
		return d.detail.View()
	}
	return d.list.View()
}
