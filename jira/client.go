package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const jql = "assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC"
const fields = "summary,status,priority,assignee,updated"

type Issue struct {
	Key, Summary, Status, Priority, Assignee, Updated, StatusID string
}

type Client struct {
	site, email, token, boardID string
	http                        *http.Client
}

var sitePattern = regexp.MustCompile(`^https://[a-zA-Z0-9][a-zA-Z0-9-]*\.atlassian\.net/?$`)

func New(getenv func(string) string) (*Client, error) {
	var missing []string
	read := func(name string) string {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}
	site, email, token := read("JIRA_URL"), read("JIRA_EMAIL"), read("JIRA_TOKEN")
	if len(missing) > 0 {
		return nil, errors.New("Thiếu biến môi trường " + strings.Join(missing, ", "))
	}
	if !sitePattern.MatchString(site) {
		return nil, errors.New("JIRA_URL cần có dạng https://ten-site.atlassian.net")
	}
	boardID, err := ParseBoard(site, getenv("JIRA_BOARD_ID"))
	if err != nil {
		return nil, err
	}
	return &Client{site: strings.TrimSuffix(site, "/"), email: email, token: token, boardID: boardID, http: &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

type named struct{ Name, ID string }
type page struct {
	Issues []struct {
		Key    string
		Fields struct {
			Summary, Updated string
			Priority, Status named
			Assignee         struct{ DisplayName string }
		}
	}
}

func networkError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("Jira phản hồi quá chậm. Nhấn r để thử lại.")
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	return errors.New("Không kết nối được Jira. Kiểm tra mạng và JIRA_URL.")
}

func (c *Client) Fetch(ctx context.Context) ([]Issue, error) {
	params := url.Values{"jql": {jql}, "fields": {fields}, "maxResults": {"50"}}
	endpoint := "/rest/api/3/search/jql"
	if c.boardID != "" {
		endpoint = "/rest/software/1.0/board/" + c.boardID + "/issue"
	}
	body, err := c.get(ctx, endpoint+"?"+params.Encode(), "application/json", 4<<20)
	if err != nil {
		return nil, err
	}
	var p page
	if json.Unmarshal(body, &p) != nil || p.Issues == nil {
		return nil, errors.New("Dữ liệu Jira không hợp lệ. Kiểm tra JIRA_URL.")
	}
	issues := make([]Issue, 0, len(p.Issues))
	for _, item := range p.Issues {
		f := item.Fields
		issues = append(issues, Issue{item.Key, f.Summary, f.Status.Name, f.Priority.Name, f.Assignee.DisplayName, f.Updated, f.Status.ID})
	}
	return issues, nil
}

func (c *Client) get(ctx context.Context, path, accept string, limit int64) ([]byte, error) {
	return c.request(ctx, path, accept, limit, nil, http.StatusOK)
}

func (c *Client) request(ctx context.Context, path, accept string, limit int64, payload []byte, want int) ([]byte, error) {
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, c.site+path, bytes.NewReader(payload))
	if err != nil {
		return nil, errors.New("Không tạo được yêu cầu Jira")
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.SetBasicAuth(c.email, c.token)
	req.Header.Set("Accept", accept)
	res, err := c.http.Do(req)
	if err != nil {
		if payload != nil {
			return nil, errors.New("Chưa rõ kết quả. Kiểm tra Jira trước khi gửi lại.")
		}
		return nil, networkError(err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case want:
		if payload != nil {
			return nil, nil
		}
	case 400, 409, 422:
		if payload == nil {
			return nil, fmt.Errorf("Jira trả về HTTP %d. Kiểm tra yêu cầu.", res.StatusCode)
		}
		return nil, errors.New("Jira từ chối thay đổi. Kiểm tra dữ liệu hoặc tải lại.")
	case 404:
		return nil, errors.New("Không tìm thấy task hoặc bạn thiếu quyền truy cập.")
	case 401:
		return nil, errors.New("Sai email hoặc API token đã hết hạn. Kiểm tra JIRA_EMAIL và JIRA_TOKEN.")
	case 403:
		return nil, errors.New("Không có quyền thực hiện thao tác này. Kiểm tra tài khoản và quyền truy cập.")
	case 429:
		return nil, errors.New("Jira giới hạn số yêu cầu. Vui lòng thử lại sau.")
	default:
		return nil, fmt.Errorf("Jira trả về HTTP %d. Kiểm tra JIRA_URL hoặc thử lại sau.", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, networkError(err)
	}
	if int64(len(body)) > limit {
		return nil, errors.New("Phản hồi Jira vượt giới hạn kích thước.")
	}
	return body, nil
}

// Verify checks that Jira recognizes the supplied credentials.
func (c *Client) Verify(ctx context.Context) error {
	body, err := c.get(ctx, "/rest/api/3/myself", "application/json", 1<<20)
	if err != nil {
		return err
	}
	var me struct {
		AccountID string `json:"accountId"`
	}
	if json.Unmarshal(body, &me) != nil || me.AccountID == "" {
		return errors.New("Jira không xác nhận được tài khoản.")
	}
	return nil
}
