package ui

import (
	"context"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"rex-jira/jira"
	"rex-jira/workspace"
)

type Source interface {
	Fetch(context.Context) ([]jira.Issue, error)
}
type boardSource interface {
	BoardColumns(context.Context) ([]jira.Column, error)
}
type result struct {
	columns []jira.Column
	issues  []jira.Issue
	err     error
}
type Model struct {
	columns         []jira.Column
	columnByStatus  map[string]int
	matchCount      int
	issues          []jira.Issue
	query, notice   string
	search          *searchBox
	manage          *management
	work            *workDialog
	tabs            []*statusTab
	activeTab       int
	read            reader
	source          Source
	ctx             context.Context
	table           table.Model
	width, height   int
	loading, detail bool
	err             error
}

func New(ctx context.Context, source Source) *Model {
	return &Model{ctx: ctx, source: source, width: 80, height: 22, loading: true}
}
func (m *Model) Init() tea.Cmd {
	if m.source == nil {
		return nil
	}
	return func() tea.Msg {
		var r result
		if board, ok := m.source.(boardSource); ok {
			r.columns, r.err = board.BoardColumns(m.ctx)
			if r.err != nil {
				return r
			}
		}
		r.issues, r.err = m.source.Fetch(m.ctx)
		return r
	}
}
func (m *Model) selected() jira.Issue {
	n := m.table.Cursor()
	if len(m.tabs) == 0 || n < 0 || n >= len(m.tabs[m.activeTab].items) {
		return jira.Issue{}
	}
	return m.tabs[m.activeTab].items[n]
}
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case managementResult:
		return m, m.managed(v)
	case prepared:
		if v.dialog != m.work {
			return m, nil
		}
		d := m.work
		d.pending = false
		if v.err != nil {
			d.message = v.err.Error()
			return m, nil
		}
		d.brief = v.brief
		d.repos = workspace.Repositories()
		if len(d.repos) == 0 {
			d.message = "Không tìm thấy repo. Đặt REX_JIRA_PROJECTS trỏ tới thư mục chứa các repo."
		}
		m.resizeWork()
	case started:
		if v.dialog == m.work {
			if v.err == nil {
				m.work = nil
			} else {
				m.work.starting = false
				m.work.message = v.err.Error()
			}
		}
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
			m.syncViewport()
		}
	case tea.WindowSizeMsg:
		m.width = max(1, v.Width)
		m.height = max(1, v.Height)
		if m.work != nil {
			m.resizeWork()
		}
		if len(m.tabs) > 0 {
			m.buildTable(m.table.Cursor())
		}
		if m.search != nil {
			m.search.input.Width = max(1, m.width-4)
		}
		if m.manage != nil {
			m.resizeManagement()
		}
		if m.detail {
			m.renderReader()
		}
	case result:
		m.loading = false
		m.err = v.err
		if v.err == nil {
			m.setColumns(v.columns)
			m.replace(v.issues)
			if m.detail {
				return m, m.loadDetail()
			}
			m.stopReader()
		}
	case tea.KeyMsg:
		m.notice = ""
		if m.manage != nil {
			return m, m.manageKey(v)
		}
		if m.search != nil {
			return m, m.searchUpdate(v)
		}
		if v.Paste {
			return m, nil
		}
		if m.work != nil {
			return m, m.workKey(v)
		}
		if m.source == nil && (v.String() == "r" || v.String() == "esc") {
			return m, nil
		}
		switch v.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "/":
			if !m.detail && m.source != nil {
				return m, m.startSearch()
			}
		case "c", "C", "s", "S":
			if !m.loading && m.selected().Key != "" {
				return m, m.beginManage(v.String() == "s" || v.String() == "S")
			}
		case "w", "W":
			return m, m.beginWork()
		case "r":
			if !m.loading {
				m.loading = true
				m.err = nil
				return m, m.Init()
			}
		case "tab", "shift+tab":
			step := 1
			if v.String() == "shift+tab" {
				step = -1
			}
			if m.detail {
				m.cycle(step)
			} else {
				m.cycleTab(step)
			}
		case "home":
			if m.detail {
				m.read.viewport.GotoTop()
			} else if len(m.table.Rows()) > 0 {
				m.table.GotoTop()
			}
		case "end":
			if m.detail {
				m.read.viewport.GotoBottom()
			} else if len(m.table.Rows()) > 0 {
				m.table.GotoBottom()
			}
		case "o":
			if m.detail {
				return m, m.openLink()
			}
		case "enter":
			if m.detail {
				return m, m.openLink()
			}
			if len(m.table.Rows()) > 0 {
				m.detail = true
				return m, m.loadDetail()
			}
		case "esc":
			if !m.detail && m.query != "" {
				m.query = ""
				m.replace(m.issues)
				return m, nil
			}
			m.stopReader()
			m.detail = false
		default:
			if m.detail {
				var cmd tea.Cmd
				m.read.viewport, cmd = m.read.viewport.Update(v)
				return m, cmd
			}
			if len(m.table.Rows()) > 0 {
				var cmd tea.Cmd
				m.table, cmd = m.table.Update(v)
				return m, cmd
			}
		}
	default:
		if m.search != nil {
			return m, m.searchUpdate(msg)
		}
		if m.manage != nil && m.manage.writing {
			return m, m.editComment(msg)
		}
	}
	return m, nil
}
