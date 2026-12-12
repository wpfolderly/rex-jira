package ui

import (
	"fmt"
	"image"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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

var oscLink = regexp.MustCompile("\x1b\\]8;;([^\x07]*)\x07")

// Close each hyperlink before the terminal draws a new row. This also makes
// the first visible row clickable after the start of a link scrolls offscreen.
func (d *document) add(text string) {
	active := ""
	for _, line := range strings.Split(ansi.Wrap(text, max(2, d.width), ""), "\n") {
		prefix := ""
		if active != "" {
			prefix = ansi.SetHyperlink(active)
		}
		for _, match := range oscLink.FindAllStringSubmatch(line, -1) {
			active = match[1]
			if active != "" {
				d.links = append(d.links, link{active, len(d.lines)})
			}
		}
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

var webURL = regexp.MustCompile(`https?://[^\s<>"\x00-\x1f]+`)

func inline(n jira.Node) string {
	switch n.Type {
	case "hardBreak":
		return "\n"
	case "emoji":
		if s := n.Attr("text"); s != "" {
			return clean(s)
		}
		return clean(n.Attr("shortName"))
	case "mention", "status":
		return ink(lavender).Render(clean(n.Attr("text")))
	case "inlineCard", "blockCard", "embedCard":
		return hyperlink(clean(n.Attr("url")), n.Attr("url"))
	case "date":
		if ts, err := strconv.ParseInt(n.Attr("timestamp"), 10, 64); err == nil {
			return time.UnixMilli(ts).UTC().Format("02/01/2006")
		}
		return clean(n.Attr("timestamp"))
	case "text":
		style := lipgloss.NewStyle()
		target := ""
		for _, mark := range n.Marks {
			switch mark.Type {
			case "link":
				target = mark.Attr("href")
			case "strong":
				style = style.Bold(true)
			case "em":
				style = style.Italic(true)
			case "strike":
				style = style.Strikethrough(true)
			case "underline":
				style = style.Underline(true)
			case "code":
				style = style.Foreground(amber)
			}
		}
		s := plain(n.Text)
		if target != "" {
			return hyperlink(style.Render(s), target)
		}
		return style.Render(webURL.ReplaceAllStringFunc(s, func(raw string) string {
			u := strings.TrimRight(raw, ".,;!?")
			return hyperlink(u, u) + raw[len(u):]
		}))
	}
	var b strings.Builder
	for _, child := range n.Content {
		b.WriteString(inline(child))
	}
	return b.String()
}
func (d *document) block(n jira.Node, prefix string) {
	switch n.Type {
	case "paragraph", "text", "blockCard", "embedCard", "heading", "codeBlock", "taskItem":
		var b strings.Builder
		b.WriteString(prefix)
		if n.Type == "taskItem" {
			if n.Attr("state") == "DONE" {
				b.WriteString("[x] ")
			} else {
				b.WriteString("[ ] ")
			}
		}
		if n.Type == "text" || strings.HasSuffix(n.Type, "Card") {
			b.WriteString(inline(n))
		}
		for _, child := range n.Content {
			if child.Type == "mediaInline" {
				d.media(child)
				continue
			}
			b.WriteString(inline(child))
		}
		s := b.String()
		switch n.Type {
		case "heading":
			s = ink(lavender).Bold(true).Render(s)
		case "codeBlock":
			s = ink(amber).Render(s)
		}
		d.add(s)
	case "bulletList", "orderedList":
		start, _ := n.Attrs["order"].(float64)
		for j, child := range n.Content {
			marker := "• "
			if n.Type == "orderedList" {
				marker = fmt.Sprintf("%d. ", max(1, int(start))+j)
			}
			d.block(child, prefix+marker)
		}
	case "blockquote", "panel":
		for _, child := range n.Content {
			d.block(child, prefix+"│ ")
		}
	case "rule":
		d.add(ink(border).Render(strings.Repeat("─", d.width)))
	case "media", "mediaInline":
		d.media(n)
	case "tableRow":
		var cells []string
		for _, cell := range n.Content {
			cells = append(cells, inline(cell))
		}
		d.add(strings.Join(cells, " │ "))
	default:
		for j, child := range n.Content {
			d.block(child, prefix)
			if j == 0 && prefix != "" {
				prefix = "  "
			}
		}
	}
}

func (d *document) media(n jira.Node) {
	alt := n.Attr("alt")
	for _, f := range d.files {
		if f.ID == n.Attr("id") || strings.EqualFold(alt, f.Filename) && alt != "" && !d.used[f.ID] {
			d.file(f)
			return
		}
	}
	if alt == "" {
		alt = "Ảnh / tệp trong Jira"
	}
	if target := n.Attr("url"); safeURL(target) != "" {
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
	d.block(detail.Description, "")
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
