package jira

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type Comment struct {
	Author  struct{ DisplayName string }
	Created string
	Body    Node
}

type CommentPage struct {
	Comments       []Comment
	StartAt, Total int
}

func (c *Client) Comments(ctx context.Context, key string, start int) (CommentPage, error) {
	var p CommentPage
	path := fmt.Sprintf("/rest/api/3/issue/%s/comment?orderBy=-created&startAt=%d&maxResults=25", url.PathEscape(key), start)
	data, err := c.get(ctx, path, "application/json", 8<<20)
	if err != nil {
		return p, err
	}
	if json.Unmarshal(data, &p) != nil || p.Comments == nil {
		return CommentPage{}, errors.New("Không đọc được bình luận Jira.")
	}
	return p, nil
}

func (c *Client) AddComment(ctx context.Context, key, text string) error {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return errors.New("Bình luận đang trống.")
	}
	var paragraphs []any
	for _, line := range strings.Split(text, "\n") {
		content := []any{}
		if line != "" {
			content = append(content, map[string]string{"type": "text", "text": line})
		}
		paragraphs = append(paragraphs, map[string]any{"type": "paragraph", "content": content})
	}
	body, err := json.Marshal(map[string]any{"body": map[string]any{"type": "doc", "version": 1, "content": paragraphs}})
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "/rest/api/3/issue/"+url.PathEscape(key)+"/comment", "application/json", 0, body, 201)
	return err
}

type Transition struct {
	ID, Name string
	To       struct{ Name string }
	Fields   map[string]struct{ Required, HasDefaultValue bool }
}

func (t Transition) NeedsFields() bool {
	for _, field := range t.Fields {
		if field.Required && !field.HasDefaultValue {
			return true
		}
	}
	return false
}

func (c *Client) Transitions(ctx context.Context, key string) ([]Transition, error) {
	data, err := c.get(ctx, "/rest/api/3/issue/"+url.PathEscape(key)+"/transitions?expand=transitions.fields", "application/json", 2<<20)
	if err != nil {
		return nil, err
	}
	var res struct{ Transitions []Transition }
	if json.Unmarshal(data, &res) != nil || res.Transitions == nil {
		return nil, errors.New("Không đọc được quy trình Jira.")
	}
	return res.Transitions, nil
}

func (c *Client) Transition(ctx context.Context, key, id string) error {
	if id == "" {
		return errors.New("Thiếu mã chuyển trạng thái.")
	}
	body, err := json.Marshal(map[string]any{"transition": map[string]string{"id": id}})
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "/rest/api/3/issue/"+url.PathEscape(key)+"/transitions", "application/json", 0, body, 204)
	return err
}
