package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

// Keep a stable column layout while switching tabs and filtering.
func (m *Model) buildTable(selected int) {
	width := m.tableWidth()
	keyWidth := 5
	for _, issue := range m.issues {
		keyWidth = max(keyWidth, lipgloss.Width(clean(issue.Key)))
	}
	keyWidth = min(keyWidth, max(1, width/4), 14)
	statusWidth, priorityWidth := 0, 0
	if width >= 38 {
		statusWidth = min(16, max(11, width/4))
	}

	// The marker takes the first space of the key cell.
	gap := 1
	if width >= 54 {
		gap = 2
		priorityWidth = 10
	}
	summaryWidth := width - keyWidth - 2*gap
	if statusWidth > 0 {
		summaryWidth -= statusWidth + gap
	}
	if priorityWidth > 0 {
		summaryWidth -= priorityWidth + gap
	}
	cols := []table.Column{
		{Title: "Mã", Width: keyWidth},
		{Title: "Tiêu đề", Width: max(0, summaryWidth)},
		{Title: "Trạng thái", Width: statusWidth},
		{Title: "Ưu tiên", Width: priorityWidth},
	}
	issues := m.tabs[m.activeTab].items
	rows := make([]table.Row, len(issues))
	for n, i := range issues {
		p, _ := priority(clean(i.Priority))
		rows[n] = table.Row{clean(i.Key), clean(i.Summary), clean(i.Status), p}
	}
	styles := table.Styles{
		Header: ink(blue).Bold(true).PaddingLeft(gap),
		Cell:   lipgloss.NewStyle().PaddingLeft(gap),
		Selected: bold.Foreground(textColor).Background(focus).Transform(func(row string) string {
			return "›" + strings.TrimPrefix(row, " ")
		}),
	}
	m.table = table.New(table.WithStyles(styles), table.WithColumns(cols), table.WithRows(rows),
		table.WithWidth(width), table.WithHeight(max(2, m.bodyHeight())), table.WithFocused(true))
	// MoveDown also scrolls the viewport to the restored issue.
	if selected > 0 {
		m.table.MoveDown(selected)
	}
}
