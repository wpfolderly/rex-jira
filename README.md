# Rex Jira

TUI chỉ đọc cho Jira Cloud. Chạy trong terminal Rex trên máy đang mở shell. Nếu pane kết nối máy Linux từ xa, hãy dùng binary Linux và đặt biến môi trường trên máy đó.

## Bắt đầu

Cần Go 1.26 trở lên khi biên dịch. Trong thư mục dự án, chạy `go build -o rex-jira .` hoặc dùng bản dựng sẵn trong `dist/`. Với macOS, chọn `rex-jira-mac-arm64` cho Apple Silicon hoặc `rex-jira-mac-amd64` cho Intel. Đổi tên binary đã chọn thành `rex-jira` trong thư mục làm việc.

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
| Enter / Esc | Mở mô tả toàn màn hình / về danh sách |
| PgUp / PgDn | Cuộn theo trang |
| Home / End | Đến đầu hoặc cuối chi tiết |
| Tab / Shift+Tab | Đổi tab trạng thái ở danh sách hoặc chọn liên kết trong chi tiết |
| o hoặc Enter trong chi tiết | Mở liên kết đã chọn, mặc định mở issue trên Jira |
| r | Làm mới, giữ dữ liệu cũ nếu lỗi |
| q hoặc Ctrl+C | Thoát kể cả khi đang tải |

Khi mở chi tiết, ứng dụng tải mô tả và tệp đính kèm từ Jira Cloud. Trong Rex trên Mac, dùng Cmd + click vào liên kết, tên tệp hoặc ảnh. Với bàn phím, Tab chọn liên kết và hiện địa chỉ ở dòng dưới cùng. Khi chạy trên VPS trong Rex, ứng dụng dùng rex-open để mở trình duyệt phía máy khách. Trình duyệt cần có quyền truy cập Jira để đọc tệp riêng tư.

Terminal màu hiển thị bản xem trước tối đa 12 ảnh bằng ký tự màu. Ảnh có tên khớp trong mô tả xuất hiện tại vị trí tham chiếu. Các tệp còn lại nằm ở cuối mô tả. Khi Jira không cung cấp ảnh thu nhỏ, dùng liên kết tệp để xem bản gốc. Emoji tùy chỉnh có thể hiện bằng tên ngắn.

[Enhanced search](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-search/) dùng GET /rest/api/3/search/jql với Basic Auth, timeout 15 giây, không theo chuyển hướng. Chỉ lấy trang đầu tối đa 50 issue. Tab Tất cả hiển thị toàn bộ trang. Các tab khác nhóm theo trạng thái hiện có trên trang, kèm số lượng issue. Vị trí bên phải tính trong tab đang chọn. Thời gian theo múi giờ máy chạy ứng dụng.

## Kiểm tra

Chạy `go test ./...`, `go build ./...` và `go vet ./...`. Tests sử dụng máy chủ TLS cục bộ và dữ liệu giả.

Trong Rex, đối chiếu issue đầu với tìm kiếm Jira cùng tài khoản và JQL sau.

```jql
assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC
```

Thử cả hai nhóm phím di chuyển, mở và đóng chi tiết, nhấn r liên tiếp, thu nhỏ rồi phóng to split pane và thoát. Kiểm tra shell hiện con trỏ và nhận phím bình thường.
