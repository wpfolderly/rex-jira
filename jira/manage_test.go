package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestManagementAPI(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		user, token, ok := r.BasicAuth()
		if !ok || user != "me@example.com" || token != "secret" {
			t.Error("missing auth")
		}
		if r.Method == "POST" && r.Header.Get("Content-Type") != "application/json" {
			t.Error("wrong media type")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /rest/api/3/issue/A-1/comment":
			q := r.URL.Query()
			if q.Get("startAt") != "25" || q.Get("orderBy") != "-created" {
				t.Error("bad ordering")
			}
			fmt.Fprint(w, `{"total":26,"startAt":25,"comments":[{"author":{"displayName":"Mai"},"body":{"type":"doc","version":1,"content":[]}}]}`)
		case "POST /rest/api/3/issue/A-1/comment":
			var msg struct {
				Body struct {
					Version int
					Type    string
					Content []Node
				}
			}
			if json.NewDecoder(r.Body).Decode(&msg) != nil || msg.Body.Version != 1 || msg.Body.Type != "doc" || len(msg.Body.Content) != 3 || msg.Body.Content[2].Content[0].Text != "hai" {
				t.Error("invalid ADF")
			}
			w.WriteHeader(201)
		case "GET /rest/api/3/issue/A-1/transitions":
			if r.URL.Query().Get("expand") != "transitions.fields" {
				t.Error("missing field metadata")
			}
			fmt.Fprint(w, `{"transitions":[{"id":"42","name":"Finish","to":{"name":"Done"},"fields":{"resolution":{"required":true}}},{"id":"3","to":{"name":"Review"}}]}`)
		case "POST /rest/api/3/issue/A-1/transitions":
			var data map[string]map[string]string
			if json.NewDecoder(r.Body).Decode(&data) != nil || data["transition"]["id"] != "3" {
				t.Error("transition id")
			}
			w.WriteHeader(204)
		default:
			t.Error("unexpected request")
			w.WriteHeader(404)
		}
	})
	ctx := context.Background()
	p, err := c.Comments(ctx, "A-1", 25)
	if err != nil || p.Total != 26 || len(p.Comments) != 1 || p.Comments[0].Author.DisplayName != "Mai" {
		t.Fatal("comments", err)
	}
	if err = c.AddComment(ctx, "A-1", "một\r\n\r\nhai"); err != nil {
		t.Fatal(err)
	}
	if c.AddComment(ctx, "A-1", "  ") == nil {
		t.Fatal("empty comment")
	}
	items, err := c.Transitions(ctx, "A-1")
	if err != nil || len(items) != 2 || !items[0].NeedsFields() || items[1].NeedsFields() {
		t.Fatal("field metadata", err)
	}
	if err = c.Transition(ctx, "A-1", items[1].ID); err != nil {
		t.Fatal(err)
	}
}

func TestWriteErrors(t *testing.T) {
	for _, code := range []int{302, 400, 401, 403, 404, 409, 429, 500} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
			fmt.Fprint(w, "private-data")
		})
		err := c.AddComment(context.Background(), "ABC-1", "private-data")
		if err == nil || strings.Contains(err.Error(), "private-data") {
			t.Fatal(code, err)
		}
	}
}
