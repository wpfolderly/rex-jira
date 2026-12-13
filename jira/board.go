package jira

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var boardPath = regexp.MustCompile(`/boards/([0-9]+)(/|$)`)

// ParseBoard accepts a numeric ID, a Jira board link or a classic rapidView link.
// Only the numeric ID is used in requests to the configured Jira site.
func ParseBoard(site, input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}
	id := input
	if !numericID.MatchString(input) {
		u, err := url.Parse(input)
		if err != nil || u.User != nil || u.Scheme != "https" || !strings.EqualFold("https://"+u.Host, strings.TrimSuffix(site, "/")) {
			return "", errors.New("Dùng ID hoặc link board cùng site Jira.")
		}
		if match := boardPath.FindStringSubmatch(u.Path); match != nil {
			id = match[1]
		} else {
			id = u.Query().Get("rapidView")
		}
	}
	n, err := strconv.ParseUint(id, 10, 63)
	if err != nil || n == 0 {
		return "", errors.New("Không tìm thấy ID board hợp lệ.")
	}
	return strconv.FormatUint(n, 10), nil
}

type Column struct {
	Name     string
	Statuses []struct{ ID string }
}

func (c *Client) BoardColumns(ctx context.Context) ([]Column, error) {
	if c.boardID == "" {
		return nil, nil
	}
	body, err := c.get(ctx, "/rest/agile/1.0/board/"+c.boardID+"/configuration", "application/json", 2<<20)
	if err != nil {
		return nil, fmt.Errorf("Không tải được cột. Kiểm tra ID và quyền xem board. %w", err)
	}
	var cfg struct{ ColumnConfig struct{ Columns []Column } }
	if json.Unmarshal(body, &cfg) != nil {
		return nil, errors.New("Cấu hình board không hợp lệ.")
	}
	var visible []Column
	for _, col := range cfg.ColumnConfig.Columns {
		if strings.TrimSpace(col.Name) != "" && len(col.Statuses) > 0 {
			visible = append(visible, col)
		}
	}
	if len(visible) == 0 {
		return nil, errors.New("Board không có cột được gán trạng thái. Kiểm tra cấu hình board.")
	}
	return visible, nil
}
