package ui

import (
	"context"
	"image"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"rex-jira/jira"
)

type richSource struct{ fake }

func (*richSource) Detail(context.Context, string) (jira.Detail, error) {
	return jira.Detail{URL: "https://jira.example/browse/A-1", Description: jira.Node{Type: "doc", Content: []jira.Node{
		{Type: "paragraph", Content: []jira.Node{
			{Type: "emoji", Attrs: map[string]any{"text": "🚀"}},
			{Type: "text", Text: "Xem tài liệu hướng dẫn sử dụng ứng dụng", Marks: []jira.Node{{Type: "link", Attrs: map[string]any{"href": "https://example.org/docs"}}}},
		}},
	}}, Files: []jira.Attachment{{ID: "1", Filename: "example.png", URL: "https://jira.example/file"}}}, nil
}
func (*richSource) Thumbnail(context.Context, jira.Attachment) (image.Image, error) { return nil, nil }
func TestDocument(t *testing.T) {
	src := &richSource{}
	data, _ := src.Detail(context.Background(), "")
	d := renderDocument(data, map[string]image.Image{"1": image.NewRGBA(image.Rect(0, 0, 8, 8))}, 18)
	s := strings.Join(d.lines, "\n")
	if len(d.links) != 3 || !strings.Contains(s, "🚀") || !strings.Contains(s, "▀") || !strings.Contains(s, "example.png") {
		t.Fatal(s, d.links)
	}
	for _, line := range d.lines {
		if ansi.StringWidth(line) > 18 || strings.Count(line, ansi.SetHyperlink("https://example.org/docs")) > strings.Count(line, ansi.ResetHyperlink()) {
			t.Fatalf("bad wrap: %q", line)
		}
	}
	for _, bad := range []string{"https://example.com/\x1b]52;", "javascript:alert(1)", "file:///tmp/x", "https://name:pass@invalid.org"} {
		if safeURL(bad) != "" {
			t.Fatal(bad)
		}
	}
}
func TestDetailNavigation(t *testing.T) {
	m := New(context.Background(), &richSource{})
	m.Update(result{issues: []jira.Issue{{Key: "A-1"}}})
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 24})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	done := cmd()
	m.Update(done)
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if !strings.Contains(m.View(), "https://example.org/docs") || m.read.current != 0 {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(done)
	if m.read.data.URL != "" || m.detail || done.(loaded).ctx.Err() == nil {
		t.Fatal("stale response")
	}
}
