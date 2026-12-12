package ui

import (
	"context"
	"encoding/json"
	"image"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/seflue/adf-converter/adf"
	"rex-jira/jira"
)

type richSource struct{ fake }

func (*richSource) Detail(context.Context, string) (jira.Detail, error) {
	return jira.Detail{URL: "https://jira.example/browse/A-1", Description: jira.Node{Type: "doc", Content: []jira.Node{
		{Type: "paragraph", Content: []jira.Node{
			{Type: "emoji", Attrs: map[string]any{"text": "🚀"}},
			{Type: "text", Text: "Xem tài liệu hướng dẫn sử dụng ứng dụng", Marks: []adf.Mark{{Type: "link", Attrs: map[string]any{"href": "https://example.org/docs"}}}},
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

func TestDescriptionViewport(t *testing.T) {
	m := New(context.Background(), &richSource{})
	m.Update(result{issues: []jira.Issue{{Key: "A-1"}}})
	m.Update(tea.WindowSizeMsg{Width: 45, Height: 10})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	msg := cmd().(loaded)
	msg.data.Description.Content = append(msg.data.Description.Content,
		jira.Node{Type: "mediaSingle", Content: []jira.Node{{Type: "media", Attrs: map[string]any{"alt": "example.png"}}}},
		jira.Node{Type: "codeBlock", Attrs: map[string]any{"language": "go"}, Content: []jira.Node{{Type: "text", Text: "var value = 42"}}},
		jira.Node{Type: "paragraph", Content: []jira.Node{{Type: "text", Text: "https://example.org/raw"}}},
	)
	m.Update(msg)
	doc := m.read.doc
	rendered := ansi.Strip(strings.Join(doc.lines, "\n"))
	if !strings.Contains(rendered, "value") || strings.Count(rendered, "example.png") != 1 || strings.Index(rendered, "value") < strings.Index(rendered, "example.png") {
		t.Fatal(rendered)
	}
	if len(doc.links) != 4 || doc.links[2].target != "https://example.org/raw" {
		t.Fatal(doc.links)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if m.read.viewport.YOffset == 0 {
		t.Fatal("page down did not scroll")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if !strings.Contains(ansi.Strip(m.View()), "Mở trên Jira") {
		t.Fatal(m.View())
	}
	m.Update(tea.WindowSizeMsg{Width: 87, Height: 48})
	if m.read.viewport.YOffset != 0 || !strings.Contains(m.View(), "A-1") {
		t.Fatal(m.View())
	}
}

func TestMixedDescription(t *testing.T) {
	var root adf.Node
	err := json.Unmarshal([]byte(`{"type":"doc","version":1,"content":[
 {"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Deployment"}]},
 {"type":"paragraph","content":[{"type":"mention","attrs":{"id":"123","text":"@Mai"}},{"type":"text","text":" "},{"type":"status","attrs":{"text":"Ready","color":"green"}}]},
 {"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Owner"}]}]}]},{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"Team"}]}]}]}]},
 {"type":"paragraph","content":[{"type":"text","text":"Unsafe","marks":[{"type":"link","attrs":{"href":"file:///tmp/demo"}}]}]}
 ]}`), &root)
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{9, 32, 80} {
		d := renderDocument(jira.Detail{Description: root}, nil, width)
		text := ansi.Strip(strings.Join(d.lines, "\n"))
		for _, want := range []string{"@Mai", "Ready", "Owner", "Team"} {
			if !strings.Contains(text, want) {
				t.Fatalf("missing %s at width %d: %q", want, width, text)
			}
		}
		if len(d.links) != 0 || strings.Contains(text, "<span") {
			t.Fatal(text, d.links)
		}
	}
}
