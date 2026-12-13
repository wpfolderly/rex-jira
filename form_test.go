package main

import (
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestSettingsFormPaste(t *testing.T) {
	m := newSettingsForm("", settings{"https://example.atlassian.net", "a@example.com", "old-secret", ""})
	m.Init()
	if m.active != 2 || strings.Contains(m.View(), "old-secret") {
		t.Fatal("unexpected defaults")
	}
	paste := func(s string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(s)}) }
	paste("wrong")
	long := strings.Repeat("abc+/-=", 100)
	paste(" " + long + "\r\n")
	if m.inputs[2].Value() != long || !strings.Contains(m.View(), "700 ký tự") {
		t.Fatal("paste lost content")
	}
	paste("a\nb")
	if m.problem == "" || m.inputs[2].Value() != long {
		t.Fatal("accepted multiline")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.active != 1 {
		t.Fatal("backward navigation")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.saving || cmd == nil {
		t.Fatal("submit")
	}
	m.Update(saveResult{err: errors.New("test error")})
	if m.saving || m.saved || m.inputs[2].Value() != long || m.problem == "" {
		t.Fatal("retry")
	}
}

func TestBoardForm(t *testing.T) {
	old := settings{URL: "https://example.atlassian.net", Email: "test@example.com", Token: "dummy", BoardID: "5"}
	m := newSettingsForm("", old)
	m.Init()
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.active != 3 || m.inputs[3].Value() != "5" {
		t.Fatal("board not restored")
	}
	m.inputs[2].SetValue("dummy-new")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune("42")})
	if m.inputs[3].Value() != "42" || m.inputs[2].Value() != "dummy-new" {
		t.Fatal("pasting board must only replace the board field")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune("https://other.atlassian.net/boards/1")})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil || m.problem == "" {
		t.Fatal("foreign site accepted")
	}
	s, err := parseSettings(strings.NewReader(old.URL+"\n"+old.Email+"\n"), old)
	if err != nil || s.BoardID != "5" {
		t.Fatal("legacy settings lost board")
	}
}
