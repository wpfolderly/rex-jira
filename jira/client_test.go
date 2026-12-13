package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	cfg := map[string]string{"JIRA_TOKEN": "secret"}
	_, err := New(func(k string) string { return cfg[k] })
	if err == nil || err.Error() != "Thiếu biến môi trường JIRA_URL, JIRA_EMAIL" {
		t.Fatal(err)
	}
	cfg["JIRA_EMAIL"] = "name@example.org"
	for _, s := range []string{"http://name.atlassian.net", "https://secret@name.atlassian.net", "https://name.atlassian.net/foo", "https://name.atlassian.net.example.org"} {
		cfg["JIRA_URL"] = s
		if _, err = New(func(k string) string { return cfg[k] }); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal(err)
		}
	}
}
func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	cfg := map[string]string{"JIRA_URL": "https://name.atlassian.net/", "JIRA_EMAIL": "me@example.com", "JIRA_TOKEN": "secret"}
	c, err := New(func(k string) string { return cfg[k] })
	if err != nil {
		t.Fatal(err)
	}
	c.site = srv.URL
	c.http.Transport = srv.Client().Transport
	return c
}
func TestFetch(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		u, p, ok := r.BasicAuth()
		if !ok || u != "me@example.com" || p != "secret" || r.Method != "GET" || r.URL.Path != "/rest/api/3/search/jql" || q.Get("jql") != "assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC" || q.Get("maxResults") != "50" || q.Get("fields") != "summary,status,priority,assignee,updated" {
			t.Error("unexpected request")
		}
		fmt.Fprint(w, `{"issues":[{"key":"A-2","fields":{"summary":"Hello","status":{"name":"New"},"priority":{"name":"High"},"assignee":{"displayName":"Mai"},"updated":"now"}},{"key":"A-1","fields":{"priority":null,"assignee":null}}]}`)
	})
	got, err := c.Fetch(context.Background())
	if err != nil || len(got) != 2 || got[0] != (Issue{"A-2", "Hello", "New", "High", "Mai", "now", ""}) || got[1].Priority != "" {
		t.Fatal(got, err)
	}
}
func TestResponses(t *testing.T) {
	for _, tc := range []struct {
		code       int
		body, want string
	}{
		{200, `{"issues":[]}`, ""}, {200, "secret", "không hợp lệ"}, {401, "secret", "token"}, {403, "secret", "quyền"}, {429, "secret", "giới hạn"}, {500, "secret", "500"}, {302, "secret", "302"},
	} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/other" {
				t.Error("followed redirect")
				return
			}
			w.Header().Set("Location", "/other")
			w.WriteHeader(tc.code)
			fmt.Fprint(w, tc.body)
		})
		got, err := c.Fetch(context.Background())
		if tc.want == "" {
			if err != nil || len(got) > 0 {
				t.Fatal(err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "secret") {
			t.Fatal(tc.code, err)
		}
	}
}
func TestTimeout(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	c.http.Timeout = 100 * time.Millisecond
	if _, err := c.Fetch(context.Background()); err == nil || !strings.Contains(err.Error(), "chậm") {
		t.Fatal(err)
	}
}

func TestVerify(t *testing.T) {
	for _, body := range []string{`{"accountId":"abc"}`, `{}`, "invalid"} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/rest/api/3/myself" {
				t.Error("wrong endpoint")
			}
			fmt.Fprint(w, body)
		})
		if (c.Verify(context.Background()) == nil) != (body == `{"accountId":"abc"}`) {
			t.Error("unexpected verification result")
		}
	}
}
