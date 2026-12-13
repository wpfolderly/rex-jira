# Rex Jira

TUI cho Jira Cloud hỗ trợ tìm task, bình luận và chuyển trạng thái. Chạy trong terminal Rex trên máy đang mở shell. Nếu pane kết nối máy Linux từ xa, hãy dùng binary Linux và cấu hình Jira trên máy đó.

## Bắt đầu

Cần Go 1.26 trở lên khi biên dịch. Trong thư mục dự án, chạy `go build -o rex-jira .` hoặc dùng bản dựng sẵn trong `dist/`. Với macOS, chọn `rex-jira-mac-arm64` cho Apple Silicon hoặc `rex-jira-mac-amd64` cho Intel. Đổi tên binary đã chọn thành `rex-jira` trong thư mục làm việc.

Dùng [API token Atlassian không có scopes](https://support.atlassian.com/atlassian-account/docs/manage-api-tokens-for-your-atlassian-account/) và email tài khoản. Ứng dụng chỉ nhận URL site HTTPS dạng bên dưới. Token có scopes dùng gateway `api.atlassian.com/ex/jira/{cloudId}` và chưa được hỗ trợ. Nếu tổ chức cấm API token, hãy dừng ở bước cấu hình.

Chạy `./rex-jira --settings` để lưu cấu hình, sau đó mở `./rex-jira`.

Nếu muốn dùng biến môi trường trong zsh trên Mac hoặc Bash, thay tên site và email, rồi nhập token khi được nhắc. Khối lệnh chạy trong shell con để token nhập vào không tồn tại trong shell chính.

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

## Dùng cột của board Jira

1. Mở **Jira: Settings** hoặc chạy `./dist/rex-jira --settings`. Dán link board cùng site hoặc số sau `/boards/` vào ô **Board Jira**. Giữ nguyên URL, email và để trống token nếu đã lưu.
2. Nhấn **Enter** để kiểm tra quyền đọc cấu hình và lưu ID. Đóng sidebar bằng **q**, mở lại bằng **⌘⇧J**. Nhấn **r** để cập nhật khi cấu hình cột thay đổi.
3. Để quay về danh sách cá nhân trên mọi dự án, xóa ID trong Settings và lưu. Nếu chạy bằng bộ biến môi trường, có thể đặt thêm `JIRA_BOARD_ID`.

Ứng dụng lấy tên, thứ tự và ID trạng thái theo [cấu hình board Jira](https://developer.atlassian.com/cloud/jira/software/rest/api-group-board/). Mỗi cột có trạng thái được gán tương ứng một tab, kể cả khi số task bằng 0. Các trạng thái cùng cột được gộp lại. Bảng vẫn ghi trạng thái thực của từng task. Không thêm tab Tất cả. Khi không đọc được cấu hình, ứng dụng báo lỗi và giữ dữ liệu lần tải thành công gần nhất.

Danh sách lấy tối đa 50 task chưa giải quyết được giao cho bạn trên board. Không đồng bộ lựa chọn sprint, bộ lọc nhanh hoặc tùy chọn hiển thị riêng trong trình duyệt. Form chỉ lưu ID cùng thông tin đăng nhập đã mã hóa. Hộp thoại Rex Input cũ giữ ID nếu không đổi site và email.

## Sử dụng

Bảng Jira dùng `bubbles/table`, mỗi task một dòng. Từ 54 cột terminal, bảng hiển thị mã, tiêu đề, trạng thái và ưu tiên. Khi thu hẹp pane, bảng ẩn ưu tiên, sau đó ẩn trạng thái dưới 38 cột. Dòng dưới bảng hiển thị thông tin của task đang chọn khi đủ chiều cao và không có bộ lọc.

| Phím | Tác dụng |
| --- | --- |
| / | Lọc theo mã hoặc tiêu đề trong tất cả tab. Enter giữ bộ lọc, Esc hủy hoặc xóa bộ lọc đã áp dụng |
| c | Xem bình luận của task đang chọn, mới nhất trước. ↑↓ cuộn, ←→ đổi trang, r tải lại |
| a trong bình luận | Soạn bình luận. Enter xuống dòng, Ctrl+S gửi lên Jira, Esc quay lại |
| s | Chọn bước chuyển trạng thái bằng ↑↓. Enter xem lại, Enter lần nữa xác nhận, Esc hủy |
| j / ↓ và k / ↑ | Di chuyển hoặc cuộn chi tiết |
| Enter / Esc | Mở mô tả toàn màn hình / về danh sách |
| PgUp / PgDn | Cuộn theo trang |
| Home / End | Đến đầu hoặc cuối bảng hay nội dung chi tiết |
| Tab / Shift+Tab | Đổi tab trạng thái ở danh sách hoặc chọn liên kết trong chi tiết |
| o hoặc Enter trong chi tiết | Mở liên kết đã chọn, mặc định mở issue trên Jira |
| r | Làm mới, giữ dữ liệu cũ nếu lỗi |
| q hoặc Ctrl+C | Thoát kể cả khi đang tải |

Tìm kiếm không phân biệt hoa thường, chỉ xét tối đa 50 task đã tải. Có thể mở bình luận và chuyển trạng thái từ danh sách hoặc chi tiết. Bình luận được gửi dưới dạng văn bản nhiều dòng với quyền hiển thị mặc định của Jira. Nếu gửi lỗi, bản nháp vẫn còn trong màn hình bình luận. Khi chưa rõ kết quả do mất kết nối, kiểm tra Jira trước khi gửi lại.

Danh sách trạng thái lấy từ workflow Jira của từng task. Với bước yêu cầu thêm trường bắt buộc, hãy mở task trên Jira để nhập. Sau khi chuyển thành công, danh sách tự tải lại. Task đã có resolution sẽ rời danh sách chưa giải quyết.

Khi mở chi tiết, ứng dụng tải mô tả và tệp đính kèm từ Jira Cloud. Trong Rex trên Mac, dùng Cmd + click vào liên kết, tên tệp hoặc ảnh. Với bàn phím, Tab chọn liên kết và hiện địa chỉ ở dòng dưới cùng. Khi chạy trên VPS trong Rex, ứng dụng dùng rex-open để mở trình duyệt phía máy khách. Trình duyệt cần có quyền truy cập Jira để đọc tệp riêng tư.

Terminal màu hiển thị bản xem trước tối đa 12 ảnh bằng ký tự màu. Ảnh có tên khớp trong mô tả xuất hiện tại vị trí tham chiếu. Các tệp còn lại nằm ở cuối mô tả. Khi Jira không cung cấp ảnh thu nhỏ, dùng liên kết tệp để xem bản gốc. Emoji tùy chỉnh có thể hiện bằng tên ngắn.

Khi để trống board, [Enhanced search](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-search/) dùng GET /rest/api/3/search/jql với Basic Auth, timeout 15 giây, không theo chuyển hướng. Chỉ lấy trang đầu tối đa 50 issue. Tab Tất cả hiển thị toàn bộ trang. Các tab khác nhóm theo trạng thái hiện có trên trang, kèm số lượng issue. Vị trí bên phải tính trong tab đang chọn. Thời gian theo múi giờ máy chạy ứng dụng.

## Kiểm tra

Chạy `go test ./...`, `go build ./...` và `go vet ./...`. Tests sử dụng máy chủ TLS cục bộ và dữ liệu giả.

Trong Rex, đối chiếu issue đầu với tìm kiếm Jira cùng tài khoản và JQL sau.

```jql
assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC
```

Thử cả hai nhóm phím di chuyển, mở và đóng chi tiết, nhấn r liên tiếp, thu nhỏ rồi phóng to split pane và thoát. Kiểm tra shell hiện con trỏ và nhận phím bình thường.

## Workspace theo task trong Rex

Trong Rex, nhấn **⌘⇧J** để mở thanh Jira bên phải hoặc chuyển focus giữa Jira và pane làm việc. Cũng có thể chọn **Jira: Toggle sidebar** trong Command Palette. Nếu chưa cấu hình, sidebar mở form URL, email, API token và board tùy chọn. Mở **Jira: Settings** trong Command Palette để chỉnh sửa. **Jira: Settings (Rex Input)** vẫn cung cấp ba hộp thoại gốc của Rex.

Dùng **Tab / Shift+Tab** để đổi ô và **⌘V** hoặc **Paste into Pane** để dán từng giá trị. Token hiển thị rõ kèm số ký tự. Khi Rex gửi sự kiện dán, token mới thay toàn bộ nội dung ô. Nếu đã lưu, form điền sẵn URL và email rồi chọn ô token. Để trống để giữ token khi URL và email không đổi. **Enter** xác thực và lưu, **Esc** hủy trước khi lưu. Khi xác thực lỗi, form giữ dữ liệu để sửa. Nếu sidebar đang chạy, nhấn **q** rồi mở lại bằng **⌘⇧J**.

Ứng dụng lưu URL, email và token trên máy chạy tiến trình Rex Jira. Mỗi máy có cấu hình riêng.

- **macOS** dùng Keychain của tài khoản hiện tại, service `com.wpfolderly.rex-jira`, account `default`. Cho phép truy cập Keychain khi macOS hỏi. Nếu từng dùng bản Linux, nhập cấu hình một lần trên Mac. Không sao chép tệp .cred.
- **Linux** dùng `/usr/bin/systemd-creds` với khóa host và cần quyền truy cập khóa này. Tệp `~/.config/rex/rex-jira.cred` có quyền 0600. Quản trị viên máy chủ có thể giải mã.

Sidebar ưu tiên cấu hình đã lưu. CLI ưu tiên biến môi trường nếu bất kỳ biến Jira nào được đặt.

Để cài trên máy chủ, đặt dự án ở `~/projects/rex`, chạy `go build -o dist/rex-jira .`, chép `integration/jira.lua` vào `~/.config/rex/`, thêm `require("jira")` vào `~/.config/rex/init.lua` rồi chạy `rex config check && rex config reload`.

Chọn issue ở danh sách hoặc chi tiết, nhấn **W**. Dùng **← / →** chọn repo, **Tab** đổi giữa Codex và Claude Code, **↑ / ↓** cuộn prompt, **Esc** hủy. **Enter** mở workspace và gửi prompt cho agent đã chọn. Prompt gồm mã, tiêu đề, URL, mô tả Markdown và tên tệp. Prompt được truyền qua đối số của tiến trình agent và có thể xuất hiện trong danh sách tiến trình của máy chủ.

- Ứng dụng tìm các repo con trực tiếp của `~/projects` hoặc `REX_JIRA_PROJECTS` và repo của thư mục hiện hành. Chọn repo trên cùng máy chạy Rex server và CLI agent.
- Cửa sổ mang tên `KEY-123 · repo`. Mở lại sẽ focus cửa sổ đã có. Đóng cửa sổ để khởi chạy lại với agent khác.
- Branch `feature/KEY-123` dùng worktree hiện có nếu đang checkout. Nếu chưa có, ứng dụng tạo worktree dưới `~/.local/share/rex-jira/worktrees`, dùng branch cục bộ cùng tên hoặc tạo branch từ HEAD hiện tại của repo. Worktree và thay đổi được giữ sau khi đóng cửa sổ.
- Pane trái trên chạy agent, dưới là shell. Pane phải hiển thị bản chụp mô tả và liên kết tại lúc mở. Dữ liệu truyền qua socket Unix tạm. Mở lại Jira để làm mới dữ liệu.

### Cài phím tắt trên máy chạy Rex server

Đặt dự án tại `~/projects/rex` hoặc điều chỉnh đường dẫn trong `integration/jira.lua`. Build bằng `go build -o dist/rex-jira .`. Chép `integration/jira.lua` vào thư mục cấu hình Rex với tên `jira.lua`, thêm `require("jira")` vào `init.lua`, chạy `rex config check` rồi `rex config reload`. Từ một pane Rex, dùng `rex do jira_toggle` để thử. Phím W cũng dùng được khi khởi động trực tiếp bằng `./dist/rex-jira`.
