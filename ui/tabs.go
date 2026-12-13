package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"rex-jira/jira"
)

type statusTab struct {
	name        string
	items       []jira.Issue
	selectedKey string
}

func statusOrder(name string) int {
	switch strings.ToLower(name) {
	case "backlog":
		return 0
	case "to do", "todo", "open", "cần làm":
		return 1
	case "in progress", "đang thực hiện", "đang xử lý":
		return 2
	case "in review", "review", "code review":
		return 3
	case "testing", "in testing", "qa":
		return 4
	case "done", "closed", "hoàn thành":
		return 6
	default:
		return 5
	}
}

func (m *Model) setColumns(columns []jira.Column) {
	m.columns = columns
	m.columnByStatus = make(map[string]int)
	for i, c := range columns {
		for _, status := range c.Statuses {
			if status.ID != "" {
				m.columnByStatus[status.ID] = i
			}
		}
	}
}

func (m *Model) rebuildTabs(issues []jira.Issue) {
	key := m.selected().Key
	previous := ""
	remembered := make(map[string]string)
	if len(m.tabs) > 0 {
		active := m.tabs[m.activeTab]
		previous = active.name
		active.selectedKey = key
		for _, tab := range m.tabs {
			remembered[tab.name] = tab.selectedKey
		}
	}
	m.matchCount = len(issues)
	if len(m.columns) == 0 {
		m.tabs = statusTabs(issues, remembered)
	} else {
		m.tabs = make([]*statusTab, len(m.columns))
		for i, col := range m.columns {
			name := clean(col.Name)
			m.tabs[i] = &statusTab{name: name, selectedKey: remembered[name]}
		}
		for _, issue := range issues {
			if index, ok := m.columnByStatus[issue.StatusID]; ok {
				t := m.tabs[index]
				t.items = append(t.items, issue)
			}
		}
	}
	index := 0
	for n, tab := range m.tabs {
		if tab.name == previous {
			index = n
			break
		}
	}
	if m.detail && previous != "" {
		for i, tab := range m.tabs {
			if tab.name == "" {
				continue
			}
			for _, issue := range tab.items {
				if issue.Key == key {
					index = i
					tab.selectedKey = key
				}
			}
		}
	}
	if len(m.columns) > 0 && len(m.tabs[index].items) == 0 && (previous == "" || m.query != "") {
		for i, tab := range m.tabs {
			if len(tab.items) > 0 {
				index = i
				break
			}
		}
	}
	m.showTab(index)
	if key != m.selected().Key {
		m.detail = false
	}
}

func statusTabs(issues []jira.Issue, remembered map[string]string) []*statusTab {
	// The unnamed tab contains all issues in Jira's original order.
	all := &statusTab{selectedKey: remembered[""]}
	groups := make(map[string]*statusTab)
	var statuses []*statusTab
	for _, issue := range issues {
		name := clean(issue.Status)
		tab := groups[name]
		if tab == nil {
			tab = &statusTab{name: name, selectedKey: remembered[name]}
			groups[name] = tab
			statuses = append(statuses, tab)
		}
		all.items = append(all.items, issue)
		tab.items = append(tab.items, issue)
	}
	sort.Slice(statuses, func(i, j int) bool {
		a, b := statuses[i].name, statuses[j].name
		if statusOrder(a) != statusOrder(b) {
			return statusOrder(a) < statusOrder(b)
		}
		return a < b
	})
	return append([]*statusTab{all}, statuses...)
}

func (m *Model) showTab(index int) {
	m.activeTab = index
	tab := m.tabs[index]

	selected := 0
	for n, row := range tab.items {
		if row.Key == tab.selectedKey {
			selected = n
			break
		}
	}
	m.buildTable(selected)
}

func (m *Model) cycleTab(step int) {
	if len(m.tabs) < 2 {
		return
	}
	m.tabs[m.activeTab].selectedKey = m.selected().Key
	m.showTab((m.activeTab + step + len(m.tabs)) % len(m.tabs))
}

func (m *Model) tabBar(width int) string {
	if width < 1 || len(m.tabs) == 0 {
		return ""
	}
	labels := make([]string, len(m.tabs))
	for n, tab := range m.tabs {
		name := tab.name
		if name == "" {
			name = "Tất cả"
		}
		label := fmt.Sprintf("%s %d", name, len(tab.items))
		if n == m.activeTab {
			labels[n] = bold.Foreground(textColor).Background(focus).Render("[" + clip(label, max(1, width-2)) + "]")
		} else {
			labels[n] = ink(muted).Render(label)
		}
	}
	// Keep the selected tab on screen, even in a narrow split pane.
	left, right := m.activeTab, m.activeTab+1
	bar := labels[left]
	for {
		if left > 0 && lipgloss.Width(labels[left-1])+2+lipgloss.Width(bar) <= width {
			left--
			bar = labels[left] + "  " + bar
		} else if right < len(labels) && lipgloss.Width(bar)+2+lipgloss.Width(labels[right]) <= width {
			bar += "  " + labels[right]
			right++
		} else {
			break
		}
	}
	return clip(bar, width)
}
