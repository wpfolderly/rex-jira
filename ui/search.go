package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"rex-jira/jira"
)

type searchBox struct {
	input              textinput.Model
	previous, tab, key string
}

func (m *Model) startSearch() tea.Cmd {
	f := textinput.New()
	f.Prompt = "/ "
	f.Width = max(1, m.width-4)
	f.Placeholder = "Mã hoặc tiêu đề · tối đa 50 task"
	f.SetValue(m.query)
	f.KeyMap.Paste.SetEnabled(false)
	s := &searchBox{input: f, previous: m.query, key: m.selected().Key}
	if len(m.tabs) > 0 {
		s.tab = m.tabs[m.activeTab].name
		if len(m.columns) == 0 {
			m.showTab(0)
		}
	}
	m.search = s
	return s.input.Focus()
}

func (m *Model) searchUpdate(msg tea.Msg) tea.Cmd {
	s := m.search
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyCtrlC:
			return tea.Quit
		case tea.KeyEnter:
			m.search = nil
			return nil
		case tea.KeyEsc:
			m.search = nil
			m.query = s.previous
			m.replace(m.issues)
			for i, t := range m.tabs {
				if t.name == s.tab {
					t.selectedKey = s.key
					m.showTab(i)
					break
				}
			}
			return nil
		}
	}
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	if q := strings.TrimSpace(s.input.Value()); m.query != q {
		m.query = q
		m.replace(m.issues)
	}
	return cmd
}

func (m *Model) replace(issues []jira.Issue) {
	if len(m.columns) > 0 {
		mapped := make([]jira.Issue, 0, len(issues))
		for _, issue := range issues {
			if _, ok := m.columnByStatus[issue.StatusID]; ok {
				mapped = append(mapped, issue)
			}
		}
		issues = mapped
	}
	m.issues = issues
	if m.query == "" {
		m.rebuildTabs(issues)
		return
	}
	needle := strings.ToLower(m.query)
	var matches []jira.Issue
	for _, i := range issues {
		if strings.Contains(strings.ToLower(i.Key+" "+i.Summary), needle) {
			matches = append(matches, i)
		}
	}
	m.rebuildTabs(matches)
}
