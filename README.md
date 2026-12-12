# Rex Jira

TUI chỉ đọc cho Jira Cloud. Chạy trong terminal Rex trên máy đang mở shell. Nếu pane kết nối máy Linux từ xa, hãy dùng binary Linux và đặt biến môi trường trên máy đó.

## Bắt đầu

Cần Go 1.23 trở lên khi biên dịch. Trong thư mục dự án, chạy `go build -o rex-jira .` hoặc dùng bản dựng sẵn trong `dist/`. Với macOS, chọn `rex-jira-mac-arm64` cho Apple Silicon hoặc `rex-jira-mac-amd64` cho Intel. Đổi tên binary đã chọn thành `rex-jira` trong thư mục làm việc.

Dùng [API token Atlassian không có scopes](https://support.atlassian.com/atlassian-account/docs/manage-api-tokens-for-your-atlassian-account/) và email tài khoản. Ứng dụng chỉ nhận URL site HTTPS dạng bên dưới. Token có scopes dùng gateway `api.atlassian.com/ex/jira/{cloudId}` và chưa được hỗ trợ. Nếu tổ chức cấm API token, hãy dừng ở bước cấu hình.

Trong zsh trên Mac hoặc Bash, thay tên site và email, rồi nhập token khi được nhắc. Khối lệnh chạy trong shell con để token nhập vào không tồn tại trong shell chính.

```sh
(
  export JIRA_URL='https://ten-site.atlassian.net'
  export JIRA_EMAIL='ban@example.com'
  printf 'Jira API token: '
  IFS= read -rs JIRA_TOKEN || exit 1
  printf '\n'
  export JIRA_TOKEN
  ./rex-jira
)
```

Nếu đã cấp đủ ba biến, chỉ cần chạy `./rex-jira` hoặc `go run .`. Bản Go cài riêng tại máy phát triển này có thể dùng qua `export PATH="$PWD/.tools/go/bin:$PATH"`. Không có bước đọc .env. Không đưa token vào đối số, tệp dự án hay lịch sử shell.

## Sử dụng

| Phím | Tác dụng |
| --- | --- |
| j / ↓ và k / ↑ | Di chuyển hoặc cuộn chi tiết |
| Enter / Esc | Mở chi tiết / về danh sách |
| r | Làm mới, giữ dữ liệu cũ nếu lỗi |
| q hoặc Ctrl+C | Thoát kể cả khi đang tải |

[Enhanced search](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-search/) dùng GET /rest/api/3/search/jql với Basic Auth, timeout 15 giây, không theo chuyển hướng. Chỉ lấy trang đầu tối đa 50 issue. Số đếm trên màn hình là vị trí trong trang này. Thời gian theo múi giờ máy chạy ứng dụng.

## Kiểm tra

Chạy `go test ./...`, `go build ./...` và `go vet ./...`. Tests sử dụng máy chủ TLS cục bộ và dữ liệu giả.

Trong Rex, đối chiếu issue đầu với tìm kiếm Jira cùng tài khoản và JQL sau.

```jql
assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC
```

Thử cả hai nhóm phím di chuyển, mở và đóng chi tiết, nhấn r liên tiếp, thu nhỏ rồi phóng to split pane và thoát. Kiểm tra shell hiện con trỏ và nhận phím bình thường.
