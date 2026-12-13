package ui

import (
	"context"
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"rex-jira/jira"
	"strings"
	"testing"
)

type boardFake struct{ denied bool }

func (f *boardFake) BoardColumns(context.Context) ([]jira.Column, error) {
	if f.denied {
		return nil, errors.New("board denied")
	}
	return []jira.Column{
		{Name: "Review", Statuses: []struct{ ID string }{{"8"}}},
		{Name: "Queue", Statuses: []struct{ ID string }{{"1"}, {"2"}}},
		{Name: "Done", Statuses: []struct{ ID string }{{"9"}}},
	}, nil
}
func (f *boardFake) Fetch(context.Context) ([]jira.Issue, error) {
	return []jira.Issue{
		{Key: "A-1", Status: "New", StatusID: "1"},
		{Key: "A-2", Status: "Open", StatusID: "2"},
		{Key: "A-3", Status: "Open", StatusID: "18"},
		{Key: "A-4", Status: "Testing", StatusID: "8"},
	}, nil
}
func TestBoardTabsAndSearch(t *testing.T) {
	f := &boardFake{}
	m := New(context.Background(), f)
	m.Update(m.Init()())
	if len(m.tabs) != 3 || len(m.issues) != 3 || m.tabs[0].name != "Review" || m.tabs[1].name != "Queue" || len(m.tabs[1].items) != 2 || len(m.tabs[2].items) != 0 || strings.Contains(m.View(), "Tất cả") {
		t.Fatal(m.View())
	}
	m.Update(key("/"))
	m.Update(key("A-2"))
	if m.matchCount != 1 || m.activeTab != 1 || m.selected().Key != "A-2" {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.selected().Key != "A-4" {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.selected().Key != "" || !strings.Contains(m.View(), "Cột này") {
		t.Fatal(m.View())
	}
	f.denied = true
	m.Update(m.Init()())
	if len(m.tabs) != 3 || m.err == nil || m.tabs[1].name != "Queue" {
		t.Fatal("lost previous board on error")
	}
}
