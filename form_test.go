package main

import (
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestSettingsFormPaste(t *testing.T) {
	m := newSettingsForm("", settings{"https://example.atlassian.net", "a@example.com", "old-secret"})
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
