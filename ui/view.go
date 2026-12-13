package ui

import (
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	lavender  = lipgloss.AdaptiveColor{Light: "#5943aa", Dark: "#c4b5fd"}
	blue      = lipgloss.AdaptiveColor{Light: "#175bb0", Dark: "#89baff"}
	mint      = lipgloss.AdaptiveColor{Light: "#007361", Dark: "#65dfc2"}
	amber     = lipgloss.AdaptiveColor{Light: "#925000", Dark: "#f9c776"}
	coral     = lipgloss.AdaptiveColor{Light: "#bb3047", Dark: "#ff8799"}
	muted     = lipgloss.AdaptiveColor{Light: "#52607a", Dark: "#a0aec8"}
	border    = lipgloss.AdaptiveColor{Light: "#bbc2d3", Dark: "#404b66"}
	focus     = lipgloss.AdaptiveColor{Light: "#e1ebff", Dark: "#263754"}
	textColor = lipgloss.AdaptiveColor{Light: "#15213b", Dark: "#f1f5ff"}
	bold      = lipgloss.NewStyle().Bold(true)
)

func ink(color lipgloss.TerminalColor) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(color)
}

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

func clip(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return ansi.Truncate(s, w, "…")
}

func fill(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

func statusColor(s string) lipgloss.TerminalColor {
	switch strings.ToLower(s) {
	case "in progress", "đang thực hiện", "đang xử lý":
		return mint
	case "review", "in review", "code review":
		return lavender
	case "blocked", "on hold":
		return coral
	default:
		return muted
	}
}

func priority(s string) (string, lipgloss.TerminalColor) {
	switch strings.ToLower(s) {
	case "highest", "critical", "high", "cao", "blocker":
		return "↑ " + s, coral
	case "low", "lowest", "thấp":
		return "↓ " + s, blue
	case "medium", "normal", "trung bình":
		return "= " + s, amber
	default:
		return s, muted
	}
}

type delegate struct{}

func (delegate) Height() int                         { return 2 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }
func (delegate) Render(w io.Writer, l list.Model, n int, v list.Item) {
	i := v.(item)
	width := l.Width()
	base := lipgloss.NewStyle()
	prefix := "  "
	if n == l.Index() {
		base = base.Background(focus).Foreground(textColor)
		prefix = "› "
	}
	keyWidth := min(11, max(4, width/4))
	key := fill(clean(i.Key), keyWidth)
	title := fill(clean(i.Summary), width-keyWidth-3)
	first := base.Foreground(blue).Bold(true).Render(prefix+key+" ") + base.Bold(n == l.Index()).Render(title)
	indent := 2
	if width >= 44 {
		indent = keyWidth + 3
	}
	status := clean(i.Status)
	p, color := priority(clean(i.Priority))
	available := max(1, width-indent)
	statusWidth := max(1, available-2-min(available/2, lipgloss.Width(p)))
	left := clip("● "+status, statusWidth)
	if width >= 44 {
		left = fill(left, min(statusWidth, 17))
	}
	right := fill(p, available-lipgloss.Width(left)-2)
	second := base.Foreground(statusColor(status)).Render(strings.Repeat(" ", indent)+left+"  ") + base.Foreground(color).Render(right)
	fmt.Fprint(w, clip(first, width), "\n", clip(second, width))
}

func (m *Model) split() bool { return m.width >= 100 && m.height >= 16 }
func (m *Model) listWidth() int {
	if m.split() {
		return m.width - m.width*2/5
	}
	return m.width
}
func (m *Model) bodyHeight() int {
	if m.height >= 9 {
		return m.height - 4
	}
	return max(1, m.height-2)
}
func (m *Model) detailLines() []string {
	width := m.width
	if m.split() && !m.detail {
		width -= m.listWidth() + 1
	}
	pad := ""
	if width >= 20 {
		pad = "  "
		width -= 4
	}
	i := m.selected()
	updated := clean(i.Updated)
	for _, layout := range []string{"2006-01-02T15:04:05-0700", time.RFC3339} {
		if t, err := time.Parse(layout, updated); err == nil {
			updated = t.Local().Format("02/01/2006 15:04 MST")
			break
		}
	}
	var lines []string
	add := func(s string, style lipgloss.Style) {
		for _, line := range strings.Split(ansi.Wrap(s, max(2, width), ""), "\n") {
			lines = append(lines, pad+style.Render(line))
		}
	}
	add(clean(i.Key), ink(blue).Bold(true))
	add(clean(i.Summary), bold)
	if m.bodyHeight() >= 9 && !m.detail {
		lines = append(lines, "", pad+ink(border).Render(strings.Repeat("─", width)), "")
	}
	field := func(label, value string, style lipgloss.Style) {
		if width >= 12+lipgloss.Width(value) {
			lines = append(lines, pad+ink(muted).Render(fill(label, 12))+style.Render(value))
		} else {
			add(label, ink(muted))
			add(value, style)
		}
	}
	status := clean(i.Status)
	p, color := priority(clean(i.Priority))
	field("Trạng thái", "● "+status, ink(statusColor(status)))
	field("Ưu tiên", p, ink(color))
	field("Phụ trách", clean(i.Assignee), lipgloss.NewStyle())
	field("Cập nhật", updated, lipgloss.NewStyle())
	if m.detail {
		lines = append(lines, "")
		if m.read.message != "" {
			add(m.read.message, ink(amber))
		}
		for row, line := range m.read.doc.lines {
			if n := m.read.current; n >= 0 && n < len(m.read.doc.links) && m.read.doc.links[n].row == row && pad != "" {
				lines = append(lines, ink(mint).Render("› ")+line)
				continue
			}
			lines = append(lines, pad+line)
		}
	}
	return lines
}

func (m *Model) header(count int) string {
	badge := bold.Background(lavender).Foreground(lipgloss.AdaptiveColor{Light: "#ffffff", Dark: "#161627"}).Render(" JIRA ")
	position := ""
	if count > 0 && m.width >= 36 && (m.detail || m.width >= 64) {
		position = fmt.Sprintf(" %d / %d ", m.list.Index()+1, count)
	}
	if m.width < 26 || (!m.detail && m.width < 64 && len(m.tabs) > 1) {
		badge = ""
	} else {
		badge += "  "
	}
	width := m.width - lipgloss.Width(badge) - len(position)
	title := m.tabBar(width)
	if m.detail {
		title = bold.Render("Chi tiết")
	}
	return badge + fill(title, width) + ink(blue).Bold(true).Render(position)
}

func (m *Model) footer(count int) string {
	if m.search != nil {
		return m.search.input.View()
	}
	if m.loading {
		return ink(blue).Render(" Đang tải…  q thoát")
	}
	if m.err != nil && count > 0 {
		return ink(coral).Render("! " + m.err.Error())
	}
	if m.notice != "" {
		return ink(mint).Render(m.notice)
	}
	hint := func(key, label string) string { return ink(lavender).Bold(true).Render(key) + ink(muted).Render(label) }
	if m.source == nil {
		return hint("↑↓", " cuộn  ") + hint("Tab", " link  ") + hint("o", " mở  ") + hint("q", " thoát")
	}
	if m.detail && m.read.current >= 0 && m.read.current < len(m.read.doc.links) {
		return hint("o mở  ", m.read.doc.links[m.read.current].target)
	}
	if m.detail && m.read.message != "" && m.read.data.URL != "" {
		return ink(amber).Render(m.read.message)
	}
	if m.width < 48 {
		if m.detail {
			return hint("c", " bình luận  ") + hint("s", " trạng thái  ") + hint("Esc", " về")
		}
		return hint("/", " tìm  ") + hint("c", " bình luận  ") + hint("s", " trạng thái  ") + hint("w", "  r  q")
	}
	nav := hint("/", " tìm  ")
	if m.detail {
		nav = hint("Esc", " về  ")
	} else if m.query != "" {
		nav = hint("Esc", " xóa  ")
	}
	actions := hint("c", " bình luận  ") + hint("s", " trạng thái  ") + hint("w", " workspace  ")
	if m.width < 68 {
		actions = hint("c", " bình luận  ") + hint("s", " trạng thái  ") + hint("w", "  ")
	}
	if m.width >= 84 {
		if m.detail {
			nav += hint("Tab", " link  ") + hint("o", " mở  ")
		} else {
			nav += hint("Tab", " cột  ") + hint("Enter", " mở  ")
		}
	}
	return nav + actions + hint("r", " tải lại  ") + hint("q", " thoát")
}

func (m *Model) View() string {
	if m.manage != nil {
		return m.managementView()
	}
	if m.work != nil {
		return m.workView()
	}
	count := len(m.list.Items())
	h := m.bodyHeight()
	rows := make([]string, h)
	if count == 0 {
		message := "Không có công việc chưa giải quyết."
		if m.query != "" {
			message = "Không tìm thấy trong các task đã tải."
		}
		style := ink(mint)
		if m.loading {
			message = "Đang tải Jira…"
			style = ink(blue)
		} else if m.err != nil {
			message = m.err.Error()
			style = ink(coral)
		}
		lines := strings.Split(ansi.Wrap(message, max(2, m.width), ""), "\n")
		start := max(0, (h-len(lines))/2)
		for n, line := range lines[:min(h, len(lines))] {
			rows[start+n] = style.Render(lipgloss.PlaceHorizontal(m.width, lipgloss.Center, line))
		}
	} else if m.detail {
		copy(rows, strings.Split(m.read.viewport.View(), "\n"))
	} else {
		copy(rows, strings.Split(m.list.View(), "\n"))
		if m.split() {
			lines := m.detailLines()
			divider := ink(border).Render("│")
			for n := range rows {
				line := ""
				if n < len(lines) {
					line = lines[n]
				}
				rows[n] = fill(rows[n], m.listWidth()) + divider + line
			}
		}
	}
	if m.height >= 9 {
		rule := ink(border).Render(strings.Repeat("─", m.width))
		lower := rule
		if m.source != nil && m.width < 84 && count > 0 {
			if m.detail {
				lower = ink(muted).Render(" ↑↓ Cuộn   Tab Link   o Mở   w Workspace")
			} else {
				lower = ink(muted).Render(" Tab Cột   ↑↓ Chọn   Enter Mở   w Workspace")
			}
		}
		if len(m.tabs) > 0 && !m.detail && (m.search != nil || m.query != "") {
			lower = ink(muted).Render(fmt.Sprintf(" %d/%d đã tải · Enter lọc · Esc hủy", len(m.tabs[0].items), len(m.issues)))
			if m.search == nil {
				lower = ink(blue).Render(" / " + m.query + "  ·  Esc xóa")
			}
		}
		rows = append(append([]string{rule}, rows...), lower)
	}
	if m.height >= 3 {
		rows = append([]string{m.header(count)}, rows...)
	}
	if m.height >= 2 {
		rows = append(rows, m.footer(count))
	}
	for n, row := range rows {
		rows[n] = clip(row, m.width)
	}
	return strings.Join(rows, "\n")
}
