package ui

import (
	"fmt"
	"image"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"charm.land/glamour/v2"
	gansi "charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/seflue/adf-converter/adf"
	"github.com/seflue/adf-converter/adf/defaults"

	"rex-jira/jira"
)

type link struct {
	target string
	row    int
}
type document struct {
	width  int
	lines  []string
	links  []link
	files  []jira.Attachment
	used   map[string]bool
	images map[string]image.Image
}

func safeURL(raw string) string {
	if len(raw) > 4096 || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return u.String()
}
func hyperlink(label, target string) string {
	target = safeURL(target)
	if target == "" {
		return label
	}
	return ansi.SetHyperlink(target) + ink(blue).Underline(true).Render(label) + ansi.ResetHyperlink()
}

// Glamour includes an optional id in OSC 8 links. Normalize it for Rex,
// reject non-web destinations and index the rendered rows for Tab navigation.
var oscLink = regexp.MustCompile("\x1b\\]8;[^;\x07]*;([^\x07]*)\x07")

func (d *document) add(text string) {
	active := ""
	for _, line := range strings.Split(ansi.Wrap(text, max(2, d.width), ""), "\n") {
		prefix := ""
		if active != "" {
			prefix = ansi.SetHyperlink(active)
		}
		line = oscLink.ReplaceAllStringFunc(line, func(seq string) string {
			active = safeURL(oscLink.FindStringSubmatch(seq)[1])
			if active == "" {
				return ansi.ResetHyperlink()
			}
			if len(d.links) == 0 || d.links[len(d.links)-1].target != active {
				d.links = append(d.links, link{active, len(d.lines)})
			}
			return ansi.SetHyperlink(active)
		})
		if active != "" {
			line += ansi.ResetHyperlink()
		}
		d.lines = append(d.lines, prefix+line)
	}
}

func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return ' '
		}
		return r
	}, s)
}

func (d *document) description(root adf.Node) {
	if root.Type == "" {
		return
	}
	style := styles.LightStyleConfig
	if lipgloss.HasDarkBackground() {
		style = styles.DarkStyleConfig
	}
	if lipgloss.ColorProfile() == termenv.Ascii {
		style = styles.NoTTYStyleConfig
	}
	style.Document.Margin = new(uint)
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(style),
		glamour.WithWordWrap(max(12, d.width)),
		glamour.WithTableWrap(true),
		glamour.WithEmoji(),
		glamour.WithHyperlinkMode(gansi.HyperlinkModeInline),
		glamour.WithImageProtocol(gansi.ImageProtocolNone),
	)
	converter := defaults.NewDisplayConverter()
	flush := func(nodes []adf.Node) {
		if len(nodes) == 0 {
			return
		}
		md, _, convertErr := converter.ToMarkdown(adf.Document{Version: 1, Type: "doc", Content: nodes})
		if convertErr != nil || strings.TrimSpace(md) == "" {
			for _, node := range nodes {
				d.fallback(node)
			}
			return
		}
		md = plain(md)
		if err == nil {
			if out, renderErr := renderer.Render(md); renderErr == nil && strings.TrimSpace(out) != "" {
				d.add(strings.Trim(out, "\n"))
				return
			}
		}
		d.add(md)
	}
	if root.Type == "text" {
		root = adf.Node{Type: "doc", Content: []adf.Node{{Type: "paragraph", Content: []adf.Node{root}}}}
	}
	// Keep Jira media out of Markdown so only the authenticated Jira client
	// loads thumbnails. Render surrounding blocks together for lists and tables.
	start := 0
	for i, n := range root.Content {
		switch n.Type {
		case "mediaSingle", "mediaGroup", "media", "mediaInline":
			flush(root.Content[start:i])
			if len(n.Content) == 0 {
				d.media(n)
			} else {
				for _, child := range n.Content {
					d.media(child)
				}
			}
			start = i + 1
		}
	}
	flush(root.Content[start:])
}

func (d *document) fallback(n adf.Node) {
	if n.Text != "" {
		d.add(plain(n.Text))
	}
	for _, child := range n.Content {
		d.fallback(child)
	}
}

func (d *document) media(n jira.Node) {
	alt, _ := n.Attrs["alt"].(string)
	target, _ := n.Attrs["url"].(string)
	for _, f := range d.files {
		if f.ID == n.Attrs["id"] || strings.EqualFold(alt, f.Filename) && alt != "" && !d.used[f.ID] {
			d.file(f)
			return
		}
	}
	if alt == "" {
		alt = "Ảnh / tệp trong Jira"
	}
	if safeURL(target) != "" {
		d.add(hyperlink(clean(alt), target))
		return
	}
	d.add(ink(muted).Render("↳ " + clean(alt) + " · xem tệp bên dưới"))
}
func (d *document) file(f jira.Attachment) {
	d.used[f.ID] = true
	d.add(hyperlink("↗ "+clean(f.Filename), f.URL))
	if img := d.images[f.ID]; img != nil {
		bounds := img.Bounds()
		w := min(d.width, 64, bounds.Dx(), max(1, 24*bounds.Dx()/bounds.Dy()))
		h := min(12, max(1, bounds.Dy()*w/bounds.Dx()/2))
		pixel := func(x, y int) lipgloss.Color {
			r, g, b, _ := img.At(bounds.Min.X+x*bounds.Dx()/w, bounds.Min.Y+y*bounds.Dy()/(2*h)).RGBA()
			return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8))
		}
		for y := 0; y < h; y++ {
			var row strings.Builder
			row.WriteString(ansi.SetHyperlink(f.URL))
			for x := 0; x < w; x++ {
				row.WriteString(ink(pixel(x, 2*y)).Background(pixel(x, 2*y+1)).Render("▀"))
			}
			row.WriteString(ansi.ResetHyperlink())
			d.lines = append(d.lines, row.String())
		}
	}
}
func renderDocument(detail jira.Detail, images map[string]image.Image, width int) document {
	d := document{width: width, files: detail.Files, images: images, used: make(map[string]bool)}
	d.add(ink(lavender).Bold(true).Render("MÔ TẢ"))
	d.description(detail.Description)
	if len(d.lines) == 1 {
		d.add(ink(muted).Render("Chưa có mô tả."))
	}
	if len(d.used) < len(d.files) {
		d.add("")
		d.add(ink(lavender).Bold(true).Render("TỆP ĐÍNH KÈM"))
		for _, f := range d.files {
			if !d.used[f.ID] {
				d.file(f)
			}
		}
	}
	d.add("")
	d.add(hyperlink("Mở trên Jira ↗", detail.URL))
	return d
}
