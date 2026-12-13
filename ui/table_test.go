package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"rex-jira/jira"
)

func TestTableLayoutAndSelection(t *testing.T) {
	m := New(context.Background(), &fake{})
	tasks := make([]jira.Issue, 50)
	for n := range tasks {
		tasks[n] = jira.Issue{Key: fmt.Sprintf("DEV-%02d", n), Summary: "Sửa hiển thị 日本語 📋", Status: "In Progress", Priority: "High"}
	}
	m.Update(result{issues: tasks})
	check := func() {
		t.Helper()
		view := ansi.Strip(m.View())
		if !strings.Contains(view, "›"+m.selected().Key) && !strings.Contains(view, "› "+m.selected().Key) {
			t.Fatalf("missing selection %s\n%s", m.selected().Key, view)
		}
	}
	for _, size := range [][2]int{{80, 12}, {42, 15}, {32, 11}, {112, 19}, {75, 4}, {78, 10}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		check()
		if size[0] == 80 {
			for _, text := range []string{"Mã", "Tiêu đề", "Trạng thái", "Ưu tiên", "↑ High"} {
				if !strings.Contains(m.View(), text) {
					t.Fatal(m.View())
				}
			}
		}
		for _, k := range []tea.KeyType{tea.KeyEnd, tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyPgDown, tea.KeyDown, tea.KeyUp, tea.KeyEnd} {
			m.Update(tea.KeyMsg{Type: k})
			check()
		}
		if m.selected().Key != "DEV-49" {
			t.Fatal(m.selected())
		}
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m.Update(result{issues: tasks})
		check()
	}
}
