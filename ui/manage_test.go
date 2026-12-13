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

type managerFake struct {
	posted, changed string
	fail            bool
}

func (f *managerFake) Fetch(context.Context) ([]jira.Issue, error) {
	if f.changed != "" {
		return nil, nil
	}
	return []jira.Issue{{Key: "A-1", Summary: "Kiểm tra", Status: "Open"}, {Key: "B-2", Summary: "Search two", Status: "Review"}}, nil
}
func (f *managerFake) Comments(_ context.Context, k string, start int) (jira.CommentPage, error) {
	var c jira.Comment
	c.Author.DisplayName = "Mai"
	c.Body = jira.Node{Type: "text", Text: "Hello"}
	return jira.CommentPage{Comments: []jira.Comment{c}, StartAt: start, Total: 2}, nil
}
func (f *managerFake) AddComment(_ context.Context, k, v string) error {
	if f.fail {
		return errors.New("denied")
	}
	f.posted = k + ":" + v
	return nil
}
func (f *managerFake) Transitions(context.Context, string) ([]jira.Transition, error) {
	tr := jira.Transition{ID: "7", Name: "Finish"}
	tr.To.Name = "Done"
	return []jira.Transition{tr}, nil
}
func (f *managerFake) Transition(_ context.Context, k, id string) error {
	f.changed = k + ":" + id
	return nil
}

func manageModel() (*Model, *managerFake) {
	f := &managerFake{}
	m := New(context.Background(), f)
	m.Update(m.Init()())
	return m, f
}

func TestSearchAcrossTabs(t *testing.T) {
	m, _ := manageModel()
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(key("/"))
	m.Update(key("TWO"))
	if m.selected().Key != "B-2" || len(m.list.Items()) != 1 {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.activeTab != 1 || m.selected().Key != "A-1" {
		t.Fatal(m.View())
	}
	m.Update(key("/"))
	m.Update(key("b-2"))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(m.Init()())
	if m.selected().Key != "B-2" {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.list.Items()) != 2 {
		t.Fatal(m.View())
	}
}
func TestCommentsFlow(t *testing.T) {
	m, f := manageModel()
	_, cmd := m.Update(key("c"))
	m.Update(cmd())
	if !strings.Contains(m.View(), "Hello") {
		t.Fatal(m.View())
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(cmd())
	if m.manage.page.StartAt != 1 {
		t.Fatal("next page")
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m.Update(cmd())
	if m.manage.page.StartAt != 0 {
		t.Fatal("prev page")
	}
	m.Update(key("a"))
	m.Update(key("q"))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(key("text"))
	send := tea.KeyMsg{Type: tea.KeyCtrlS}
	f.fail = true
	_, cmd = m.Update(send)
	if _, dup := m.Update(send); dup != nil {
		t.Fatal("double post")
	}
	m.Update(cmd())
	if m.manage.editor.Value() != "q\ntext" || !m.manage.writing {
		t.Fatal("draft lost")
	}
	f.fail = false
	_, cmd = m.Update(send)
	_, reload := m.Update(cmd())
	m.Update(reload())
	if f.posted != "A-1:q\ntext" || m.manage.writing {
		t.Fatal(f.posted)
	}
}
func TestStatusFlow(t *testing.T) {
	m, f := manageModel()
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	_, stale := m.Update(key("c"))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	_, load := m.Update(key("s"))
	m.Update(stale())
	if !m.manage.busy {
		t.Fatal("accepted stale comments")
	}
	m.Update(load())
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	if _, cmd := m.Update(enter); cmd != nil || !m.manage.confirm {
		t.Fatal("missing confirmation")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.manage.confirm || f.changed != "" {
		t.Fatal("cancel")
	}
	m.Update(enter)
	_, cmd := m.Update(enter)
	if _, dup := m.Update(enter); dup != nil {
		t.Fatal("duplicate transition")
	}
	_, refresh := m.Update(cmd())
	m.Update(refresh())
	if m.detail || m.selected().Key != "" || f.changed != "A-1:7" {
		t.Fatal(m.View())
	}
}
func TestManageSizes(t *testing.T) {
	for _, action := range []string{"c", "s", "/"} {
		m, _ := manageModel()
		_, cmd := m.Update(key(action))
		if action != "/" {
			m.Update(cmd())
		}
		if action == "c" {
			m.Update(key("a"))
		}
		for _, w := range []int{1, 12, 35, 80} {
			m.Update(tea.WindowSizeMsg{Width: w, Height: 12})
			for _, line := range strings.Split(m.View(), "\n") {
				if lipgloss.Width(line) > w {
					t.Fatal(w, line)
				}
			}
		}
	}
}
