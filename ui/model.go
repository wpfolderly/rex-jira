package ui

import (
	"context"
	"fmt"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"io"
	"rex-jira/jira"
	"strings"
	"time"
	"unicode"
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
	source                Source
	ctx                   context.Context
	list                  list.Model
	width, height, offset int
	loading, detail       bool
	err                   error
}

func New(ctx context.Context, source Source) *Model {
	l := list.New(nil, delegate{}, 80, 20)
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
func (m *Model) bodyHeight() int { return max(1, m.height-2) }
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = max(1, v.Width)
		m.height = max(1, v.Height)
		m.list.SetSize(m.width, m.bodyHeight())
	case result:
		m.loading = false
		m.err = v.err
		if v.err == nil {
			m.replace(v.issues)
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
		case "enter":
			if len(m.list.Items()) > 0 {
				m.detail = true
			}
		case "esc":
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

var (
	accent  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	bold    = lipgloss.NewStyle().Bold(true)
	warning = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
)

func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return strings.TrimSpace(s)
}
func clip(s string, w int) string { return ansi.Truncate(s, max(1, w), "…") }

type delegate struct{}

func (delegate) Height() int                         { return 2 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }
func (delegate) Render(w io.Writer, l list.Model, n int, v list.Item) {
	i := v.(item)
	width := max(1, l.Width()-2)
	prefix := "  "
	style := lipgloss.NewStyle()
	if n == l.Index() {
		prefix = "› "
		style = accent
	}
	key := clip(clean(i.Key), max(5, width/3))
	title := clip(key+"  "+clean(i.Summary), width)
	status := clip(clean(i.Status), max(1, width*3/5))
	meta := clip(status+" · "+clean(i.Priority), width)
	fmt.Fprint(w, style.Render(prefix+title), "\n  ", meta)
}

func (m *Model) detailLines() []string {
	i := m.selected()
	updated := clean(i.Updated)
	for _, layout := range []string{"2006-01-02T15:04:05-0700", time.RFC3339} {
		if t, err := time.Parse(layout, updated); err == nil {
			updated = t.Local().Format("02/01/2006 15:04 MST")
			break
		}
	}
	lines := []string{accent.Render(clip(clean(i.Key), m.width))}
	for _, s := range []string{clean(i.Summary), "", "Trạng thái  " + clean(i.Status), "Ưu tiên     " + clean(i.Priority), "Phụ trách   " + clean(i.Assignee), "Cập nhật    " + updated} {
		lines = append(lines, strings.Split(ansi.Wrap(s, max(2, m.width), ""), "\n")...)
	}
	return lines
}
func (m *Model) View() string {
	count := len(m.list.Items())
	header := "JIRA  Công việc của tôi"
	if m.detail {
		header = "JIRA  Chi tiết"
	}
	if count > 0 {
		header = fmt.Sprintf("%d/%d  %s", m.list.Index()+1, count, header)
	}
	footer := "↑↓ j/k  Enter mở  r tải lại  q thoát"
	if m.width < 36 {
		footer = "j/k Enter r q"
	}
	var body []string
	switch {
	case m.detail:
		lines := m.detailLines()
		body = lines[m.offset:min(len(lines), m.offset+m.bodyHeight())]
		footer = "Esc quay lại  r tải lại  q thoát"
		if len(lines) > len(body) {
			footer = "Esc  ↑↓ cuộn  r  q"
		}
	case count > 0:
		body = strings.Split(m.list.View(), "\n")
	case m.loading:
		body = []string{"Đang tải Jira…"}
	case m.err != nil:
		body = strings.Split(ansi.Wrap(m.err.Error(), max(2, m.width), ""), "\n")
	default:
		body = strings.Split(ansi.Wrap("Không có công việc chưa giải quyết.", max(2, m.width), ""), "\n")
	}
	if count == 0 {
		footer = "r tải lại  q thoát"
	}
	if m.loading {
		footer = "Đang tải…  q thoát"
	}
	if m.err != nil && count > 0 {
		footer = warning.Render(clip("! "+m.err.Error(), m.width))
	}
	rows := []string{}
	if m.height >= 3 {
		rows = append(rows, bold.Render(clip(header, m.width)))
	}
	for n := 0; n < m.bodyHeight(); n++ {
		line := ""
		if n < len(body) {
			line = clip(body[n], m.width)
		}
		rows = append(rows, line)
	}
	if m.height >= 2 {
		rows = append(rows, clip(footer, m.width))
	}
	return strings.Join(rows, "\n")
}
