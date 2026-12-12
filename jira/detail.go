package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"regexp"
	"strings"
)

// Node represents an Atlassian Document Format block, inline node or mark.
// Attributes vary by node type (including numeric IDs and list offsets).
type Node struct {
	Type, Text     string
	Attrs          map[string]any
	Content, Marks []Node
}

func (n Node) Attr(key string) string {
	value, _ := n.Attrs[key].(string)
	return value
}

type Attachment struct {
	ID, Filename, MimeType string
	URL                    string `json:"-"`
}
type Detail struct {
	URL         string
	Description Node
	Files       []Attachment
}

var numericID = regexp.MustCompile("^[0-9]+$")

func (c *Client) Detail(ctx context.Context, key string) (Detail, error) {
	var d Detail
	path := url.PathEscape(key)
	data, err := c.get(ctx, "/rest/api/3/issue/"+path+"?fields=description,attachment", "application/json", 8<<20)
	if err != nil {
		return d, err
	}
	var response struct {
		Fields *struct {
			Description json.RawMessage
			Attachment  []Attachment
		}
	}
	invalid := errors.New("Không đọc được mô tả Jira.")
	if json.Unmarshal(data, &response) != nil || response.Fields == nil {
		return d, invalid
	}
	d.URL = c.site + "/browse/" + path
	raw := response.Fields.Description
	if len(raw) > 0 && json.Unmarshal(raw, &d.Description) != nil {
		var plain string
		if json.Unmarshal(raw, &plain) != nil {
			return Detail{}, invalid
		}
		d.Description = Node{Type: "text", Text: plain}
	}
	for _, file := range response.Fields.Attachment {
		if !numericID.MatchString(file.ID) {
			continue
		}
		file.URL = c.site + "/rest/api/3/attachment/content/" + file.ID
		d.Files = append(d.Files, file)
	}
	return d, nil
}

func (c *Client) Thumbnail(ctx context.Context, file Attachment) (image.Image, error) {
	invalid := errors.New("Không có ảnh xem trước")
	if !numericID.MatchString(file.ID) || !strings.HasPrefix(file.MimeType, "image/") {
		return nil, invalid
	}
	data, err := c.get(ctx, "/rest/api/3/attachment/thumbnail/"+file.ID+"?redirect=false&fallbackToDefault=false&width=320&height=240", "image/*", 2<<20)
	if err != nil {
		return nil, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 1024 || cfg.Height > 1024 {
		return nil, invalid
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, invalid
	}
	return img, nil
}
