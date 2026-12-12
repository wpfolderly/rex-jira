package jira

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"testing"
)

func TestDetailAndThumbnail(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := r.BasicAuth(); !ok {
			t.Error("missing credentials")
		}
		switch r.URL.Path {
		case "/rest/api/3/issue/WEB-8":
			if r.URL.Query().Get("fields") != "description,attachment" {
				t.Error("wrong fields")
			}
			fmt.Fprint(w, `{"fields":{"description":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Xem"}]}]},"attachment":[{"id":"12","filename":"a.png","mimeType":"image/png","content":"https://other.example/file"},{"id":"../other"}]}}`)
		case "/rest/api/3/attachment/thumbnail/12":
			if r.URL.Query().Get("redirect") != "false" {
				t.Error("redirects")
			}
			png.Encode(w, image.NewRGBA(image.Rect(0, 0, 4, 5)))
		default:
			t.Error("unexpected endpoint")
		}
	})
	ctx := context.Background()
	d, err := c.Detail(ctx, "WEB-8")
	if err != nil || len(d.Files) != 1 || d.Files[0].URL != c.site+"/rest/api/3/attachment/content/12" || d.Description.Content[0].Content[0].Text != "Xem" {
		t.Fatal(err, d)
	}
	img, err := c.Thumbnail(ctx, d.Files[0])
	if err != nil || img.Bounds().Dy() != 5 {
		t.Fatal(err)
	}
}
