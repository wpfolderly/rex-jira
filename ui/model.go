package ui

import (
	"context"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"rex-jira/jira"
)

type Source interface {
	Fetch(context.Context) ([]jira.Issue, error)
}
type result struct {
	issues []jira.Issue
	err    error
}
type item struct{ jira.Issue }

func (i item) FilterValue() string { return i.Key }

type Model struct {
	read                  reader
	source                Source
	ctx                   context.Context
	list                  list.Model
	width, height, offset int
	loading, detail       bool
	err                   error
}

func New(ctx context.Context, source Source) *Model {
	l := list.New(nil, delegate{}, 80, 18)
	l.SetShowTitle(false)
	l.SetShowFilter(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	return &Model{ctx: ctx, source: source, list: l, width: 80, height: 22, loading: true}
}
func (m *Model) Init() tea.Cmd {
	return func() tea.Msg {
		issues, err := m.source.Fetch(m.ctx)
		return result{issues, err}
	}
}
func (m *Model) selected() jira.Issue {
	i, _ := m.list.SelectedItem().(item)
	return i.Issue
}
func (m *Model) replace(issues []jira.Issue) {
	key := m.selected().Key
	items := make([]list.Item, len(issues))
	idx := -1
	for n, i := range issues {
		items[n] = item{i}
		if i.Key == key {
			idx = n
		}
	}
	if idx < 0 {
		idx = 0
		m.detail = false
		m.offset = 0
	}
	m.list.SetItems(items)
	m.list.Select(idx)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case loaded:
		return m, m.loaded(v)
	case thumbnail:
		if v.ctx == m.read.ctx {
			if v.img != nil {
				m.read.images[v.id] = v.img
				m.renderReader()
			}
			return m, m.nextImage()
		}
	case opened:
		if v.ctx == m.read.ctx && v.err != nil {
			m.read.message = "Không mở được trình duyệt. Dùng Cmd + click."
		}
	case tea.WindowSizeMsg:
		m.width = max(1, v.Width)
		m.renderReader()
		m.height = max(1, v.Height)
		m.list.SetSize(m.listWidth(), m.bodyHeight())
	case result:
		m.loading = false
		m.err = v.err
		if v.err == nil {
			m.replace(v.issues)
			m.offset = 0
			if m.detail {
				return m, m.loadDetail()
			}
			m.stopReader()
		}
	case tea.KeyMsg:
		switch v.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			if !m.loading {
				m.loading = true
				m.err = nil
				return m, m.Init()
			}
		case "tab", "shift+tab":
			if m.detail {
				step := 1
				if v.String() == "shift+tab" {
					step = -1
				}
				m.cycle(step)
			}
		case "pgdown", "pgup":
			if m.detail {
				step := max(1, m.bodyHeight()-1)
				if v.String() == "pgup" {
					step = -step
				}
				m.offset += step
			}
		case "o":
			if m.detail {
				return m, m.openLink()
			}
		case "enter":
			if m.detail {
				return m, m.openLink()
			}
			if len(m.list.Items()) > 0 {
				m.detail = true
				return m, m.loadDetail()
			}
		case "esc":
			m.stopReader()
			m.detail = false
			m.offset = 0
		case "j", "down":
			if m.detail {
				m.offset++
			} else if m.list.Index()+1 < len(m.list.Items()) {
				m.list.CursorDown()
			}
		case "k", "up":
			if m.detail {
				m.offset--
			} else if m.list.Index() > 0 {
				m.list.CursorUp()
			}
		}
	}
	if m.detail {
		m.offset = max(0, min(m.offset, len(m.detailLines())-m.bodyHeight()))
	}
	return m, nil
}
