package ui

import (
	"context"
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"rex-jira/jira"
	"strings"
	"testing"
)

type fake struct{ calls int }

func (f *fake) Fetch(context.Context) ([]jira.Issue, error) {
	f.calls++
	if f.calls > 1 {
		return nil, errors.New("Thử lại")
	}
	return []jira.Issue{{Key: "AA-1", Summary: "\033[2J\n" + strings.Repeat("中文", 100)}, {Key: "AA-2", Summary: "Kiểm tra", Status: "Open", Priority: "High", Assignee: "Mai", Updated: "today"}}, nil
}
func key(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
func TestFlow(t *testing.T) {
	f := &fake{}
	m := New(context.Background(), f)
	if _, cmd := m.Update(key("r")); cmd != nil || !strings.Contains(m.View(), "Đang tải") {
		t.Fatal("duplicate load")
	}
	for _, k := range []tea.KeyMsg{key("q"), {Type: tea.KeyCtrlC}} {
		if _, cmd := m.Update(k); cmd == nil {
			t.Fatal("cannot quit")
		}
	}
	m.Update(m.Init()())
	if strings.Contains(m.View(), "\033[2J") {
		t.Fatal("control sequence")
	}
	for _, k := range []tea.KeyMsg{key("j"), {Type: tea.KeyUp}, {Type: tea.KeyDown}, key("k"), key("j")} {
		prev := m.table.Cursor()
		m.Update(k)
		if prev == m.table.Cursor() {
			t.Fatal(k)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, s := range []string{"AA-2", "Kiểm tra", "Open", "High", "Mai", "today"} {
		if !strings.Contains(m.View(), s) {
			t.Fatal(m.View())
		}
	}
	_, refresh := m.Update(key("r"))
	if _, cmd := m.Update(key("r")); cmd != nil {
		t.Fatal("overlap")
	}
	m.Update(refresh())
	if !strings.Contains(m.View(), "Thử lại") || m.selected().Key != "AA-2" || !m.detail || f.calls != 2 {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.detail {
		t.Fatal("esc")
	}
	m.Update(result{})
	if !strings.Contains(m.View(), "Không có") {
		t.Fatal(m.View())
	}
}
func TestResize(t *testing.T) {
	m := New(context.Background(), &fake{})
	m.Update(m.Init()())
	for _, w := range []int{1, 9, 22, 44, 80, 99, 100, 132} {
		for _, h := range []int{1, 3, 5, 9, 15, 16, 25} {
			m.Update(tea.WindowSizeMsg{Width: w, Height: h})
			for _, k := range []tea.KeyMsg{{Type: tea.KeyEsc}, {Type: tea.KeyEnter}, key("j")} {
				m.Update(k)
				v := m.View()
				if lipgloss.Width(v) > w || lipgloss.Height(v) != h {
					t.Fatalf("%dx%d %q", w, h, v)
				}
			}
		}
	}
}

func TestStatusTabs(t *testing.T) {
	m := New(context.Background(), &fake{})
	tab := tea.KeyMsg{Type: tea.KeyTab}
	back := tea.KeyMsg{Type: tea.KeyShiftTab}
	m.Update(tab)
	tasks := []jira.Issue{{Key: "R-1", Status: "In Review"}, {Key: "T-1", Status: "To Do"}, {Key: "T-2", Status: "To Do"}}
	m.Update(result{issues: tasks})
	m.Update(tab)
	if m.selected().Key != "T-1" || len(m.table.Rows()) != 2 || strings.Contains(m.View(), "R-1") {
		t.Fatal(m.View())
	}
	m.Update(key("j"))
	m.Update(tab)
	m.Update(tea.WindowSizeMsg{Width: 18, Height: 10})
	if m.selected().Key != "R-1" || !strings.Contains(m.header(1), "In Review") {
		t.Fatal(m.View())
	}
	m.Update(tab)
	if m.activeTab != 0 {
		t.Fatal("expected wrap to all")
	}
	m.Update(back)
	m.Update(back)
	if m.selected().Key != "T-2" {
		t.Fatal(m.View())
	}
	m.Update(result{issues: []jira.Issue{tasks[2], tasks[1]}})
	if m.selected().Key != "T-2" || m.activeTab != 1 {
		t.Fatal(m.View())
	}
	m.Update(result{issues: tasks[:1]})
	if m.activeTab != 0 || m.selected().Key != "R-1" {
		t.Fatal(m.View())
	}
	m.Update(result{})
	m.Update(back)
	if len(m.table.Rows()) != 0 {
		t.Fatal(m.View())
	}
}
