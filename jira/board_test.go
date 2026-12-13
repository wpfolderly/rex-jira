package jira

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestParseBoard(t *testing.T) {
	const site = "https://example.atlassian.net"
	for _, input := range []string{"42", site + "/jira/software/projects/DEMO/boards/42?quickFilter=1", site + "/jira/software/c/projects/TEST/boards/42/backlog", site + "/secure/RapidBoard.jspa?rapidView=42"} {
		if id, e := ParseBoard(site, input); e != nil || id != "42" {
			t.Fatal(input, id, e)
		}
	}
	for _, input := range []string{"0", "1/../../", site + "/boards/foo", "https://other.atlassian.net/boards/42", "http://example.atlassian.net/boards/42"} {
		if _, e := ParseBoard(site, input); e == nil {
			t.Fatal(input)
		}
	}
}

func TestBoardRequests(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/agile/1.0/board/42/configuration":
			fmt.Fprint(w, `{"columnConfig":{"columns":[{"name":"Queue","statuses":[{"id":"4"},{"id":"7"}]},{"name":"Unused","statuses":[]},{"name":"Ready","statuses":[{"id":"12"}]}]}}`)
		case "/rest/software/1.0/board/42/issue":
			if r.URL.Query().Get("jql") != jql || r.URL.Query().Get("fields") != fields {
				t.Error("missing personal filter")
			}
			fmt.Fprint(w, `{"issues":[{"key":"A-1","fields":{"status":{"id":"7","name":"Waiting"}}}]}`)
		default:
			t.Error("unexpected endpoint")
			w.WriteHeader(404)
		}
	})
	ctx := context.Background()
	c.boardID = "42"
	cols, err := c.BoardColumns(ctx)
	if err != nil || len(cols) != 2 || cols[0].Name != "Queue" || cols[1].Name != "Ready" || len(cols[0].Statuses) != 2 {
		t.Fatal(cols, err)
	}
	rows, err := c.Fetch(ctx)
	if err != nil || len(rows) != 1 || rows[0].StatusID != "7" || rows[0].Status != "Waiting" {
		t.Fatal(rows, err)
	}
}
