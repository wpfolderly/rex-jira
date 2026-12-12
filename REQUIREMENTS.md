# REQUIREMENTS.md — Jira TUI cho Rex trên macOS

Nguồn: [Cuộc trò chuyện Grok được chia sẻ](https://grok.com/share/c2hhcmQtMw_820a04e4-fc7a-4390-a55b-c03ee35acca7). Bản chia sẻ hiển thị 7 lượt: 4 phản hồi Grok và 3 tin nhắn người dùng. Prompt mở đầu không xuất hiện trong bản chia sẻ; mục tiêu ban đầu được suy ra từ tiêu đề và phản hồi đầu tiên. Tài liệu giữ đầy đủ ý theo chủ đề và thứ tự, không phải bản chép nguyên văn.

## 1. Mục tiêu và phạm vi

- Xây dựng ứng dụng dòng lệnh có giao diện tương tác (TUI), viết bằng Go, để xem Jira issues được giao cho người đang đăng nhập. Chạy bên trong Rex trên macOS, cả cửa sổ thường lẫn split pane.
- MVP là công cụ **chỉ đọc**: lấy danh sách issue chưa resolve, di chuyển và xem chi tiết tối thiểu, làm mới, thoát. Không yêu cầu viết GUI, plugin Rex hay dùng Rex SDK/CLI.
- Người dùng hỏi có thể tránh API token hoặc đăng nhập không, nhưng không xác nhận loại Jira hay cơ chế xác thực. **Giả định triển khai MVP: Jira Cloud, có xác thực qua email và API token**. Không cần nhập lại thông tin trong TUI nếu môi trường đã cấp sẵn. Nếu dự án đích là Data Center hoặc chính sách tổ chức không cho dùng token, xác nhận lại trước khi triển khai kết nối thật; giữ lớp Jira độc lập để đổi cơ chế sau.

## 2. Yêu cầu chức năng

| ID | Hành vi |
| --- | --- |
| REQ-01 | Đọc `JIRA_URL`, `JIRA_EMAIL`, `JIRA_TOKEN` từ biến môi trường. Nếu thiếu, nêu đúng tên biến còn thiếu và không gọi API. `.env` chỉ là lựa chọn tiện dụng; nếu hỗ trợ, bỏ khỏi Git và cung cấp file mẫu không chứa bí mật. |
| REQ-02 | Dùng Jira Cloud REST API và JQL mặc định `assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC`. Lấy tối đa 50 issue cho danh sách đầu tiên; sắp xếp do Jira thực hiện. Lấy issue key cùng `summary`, `status`, `priority`, `assignee`, `updated`. |
| REQ-03 | Hiển thị danh sách bằng Bubbles List. Mỗi hàng có key, tiêu đề, trạng thái và mức ưu tiên; chịu được trường rỗng, tiêu đề dài và cửa sổ hẹp. |
| REQ-04 | `j` / `k` hoặc phím ↑ / ↓ để di chuyển; `Enter` mở chi tiết tối thiểu từ dữ liệu đã lấy, `Esc` về danh sách; `r` làm mới, `q` hoặc `Ctrl+C` thoát. Chi tiết tối thiểu gồm key, tiêu đề, trạng thái, ưu tiên, người phụ trách, thời điểm cập nhật; không cần thêm API nếu dữ liệu đã có. |
| REQ-05 | Có trạng thái tải, không có kết quả và lỗi. Fetch bất đồng bộ, giữ phím thoát hoạt động lúc tải. Refresh không tạo nhiều request song song do nhấn lặp và không làm mất danh sách đang xem nếu request mới lỗi. |
| REQ-06 | Xử lý resize qua thông điệp kích thước terminal của Bubble Tea (`tea.WindowSizeMsg` trong ví dụ Grok). Dùng Lip Gloss để định kiểu và giữ giao diện đọc được khi khả năng màu hạn chế. Không cố định kích thước hoặc đòi terminal native API. |

Khi thiếu token, không thử lấy cookie, không scrape UI và không dùng mật khẩu Atlassian. `currentUser()` chỉ phù hợp khi có danh tính; việc một dự án cho phép truy cập ẩn danh không cấp quyền xem task riêng. Giữ token ở tiến trình, không in ra log, thông báo lỗi, file mẫu hay đối số shell. Dùng HTTPS cho Jira Cloud và không chuyển tiếp thông tin xác thực sang một origin khác.

## 3. Hướng dẫn kỹ thuật cho Codex

- Dùng Go modules; ưu tiên Bubble Tea (mô hình `Init` / `Update` / `View`), Bubbles và Lip Gloss. Chọn phiên bản tương thích với nhau; các tên import/chữ ký trong chat là ví dụ, không phải yêu cầu ghim version. `tview` và `gocui` chỉ là lựa chọn từng được nhắc.
- Grok gợi ý `github.com/andygrunwald/go-jira` với Basic Auth và `Issue.Search`. **Đối chiếu API trước khi chọn:** nếu phiên bản client không gọi được enhanced search, dùng `net/http` cho adapter thay vì phụ thuộc endpoint cũ. Dùng `GET` hoặc `POST /rest/api/3/search/jql`; nếu sau này cần đọc thêm trang, dùng `nextPageToken` thay cho `startAt`. Đừng coi `JIRA_URL` dạng site và URL gateway chứa cloud ID là tương đương; triển khai đúng base URL theo loại API token được chọn và ghi rõ trong README.
- Tách UI khỏi adapter Jira để test. Gọi API bằng `context.Context`, có timeout và hủy khi thoát. Hiển thị lỗi cấu hình, xác thực/quyền truy cập, giới hạn yêu cầu hoặc lỗi mạng bằng thông báo dễ hiểu, không lộ thông tin xác thực.
- Luồng Bubble Tea: `Init` lên lịch fetch; `tea.Cmd` trả message dữ liệu hoặc lỗi; `Update` quản lý issues, mục đang chọn, kích thước, trạng thái loading/error và màn hình list/detail; `View` chỉ render. Có thể dùng alternate screen (`tea.WithAltScreen()` trong ví dụ) nếu phù hợp với phiên bản đã chọn. Mouse support là tùy chọn.
- Layout repo tham khảo: `main.go`, `config.go`, `jira/client.go`, `ui/model.go`, `ui/list.go`, `ui/detail.go`, `go.mod`, `README.md`. Hỗ trợ `go run .` và `go build`. Không giả định Go, binary hay biến môi trường trên Mac tự xuất hiện trong pane Rex chạy trên host khác.

## 4. Tiêu chí nghiệm thu

1. `go test ./...` và `go build ./...` chạy thành công. Test dùng fake client hoặc HTTP server cục bộ, không phụ thuộc token thật.
2. Test cấu hình thiếu, request đúng endpoint/JQL/fields, phản hồi thành công, danh sách rỗng, lỗi xác thực và timeout; không để token xuất hiện trong output lỗi.
3. Mở trong Rex macOS: vào danh sách, di chuyển bằng cả hai bộ phím, mở và đóng chi tiết, refresh, thu nhỏ split pane rồi phóng to, thoát và xác nhận shell render bình thường. Nếu Codex không chạy được Rex thật, báo rõ phần chưa kiểm thử thay vì đánh dấu đạt.
4. Khi có quyền Jira Cloud, smoke test chỉ đọc: đối chiếu kết quả đầu tiên với cùng JQL trong Jira. Không thay đổi issue; không cam kết đã kiểm tra với Jira thật khi chỉ dùng dữ liệu mẫu.

## 5. Sau MVP

- Chi tiết bổ sung: mô tả đầy đủ và bình luận; mở issue trong trình duyệt bằng `open` trên macOS (`xdg-open` nếu mở rộng sang Linux).
- Tìm kiếm/lọc bằng Bubbles text input; lọc project, sprint, trạng thái hoặc ưu tiên; JQL tùy chỉnh.
- Cache cục bộ/chế độ offline và nhiều tài khoản; xác định cách bảo vệ và xóa cache trước khi lưu dữ liệu riêng tư.
- Đổi trạng thái Jira là thao tác ghi, không nằm trong MVP. OAuth 2.0 (3LO), Data Center, hỗ trợ nền tảng khác và tích hợp riêng với Rex (OSC báo trạng thái, `rex` CLI) để sau khi có nhu cầu.

## 6. Đối chiếu đủ 7 lượt trong bản chia sẻ

1. **Grok:** Phác thảo app Go cho người quen PHP: tạo module, thêm bộ thư viện Charm và go-jira, cấu hình Jira Cloud bằng email/token, lấy tối đa 50 task cá nhân chưa resolve theo cập nhật mới nhất. Đề xuất model Bubble Tea bất đồng bộ, list và phím tắt, tách `jira/` khỏi `ui/`. Phân biệt MVP danh sách/refresh/thoát với các mở rộng như chi tiết, filter, mở browser, chuyển trạng thái, cache và nhiều tài khoản. Khuyên dùng context, xử lý lỗi tường minh, tách logic để test; dẫn tới các repo thư viện và nhắc `bubble-jira` như ví dụ chưa xác minh. Cuối lượt hỏi muốn skeleton hay đi sâu từng thành phần.
2. **Người dùng:** Hỏi liệu có cách không cần API token hoặc đăng nhập.
3. **Grok:** Giải thích dữ liệu cá nhân cần xác thực; truy cập công khai chỉ đọc những issue được cấp quyền. Scraping/cookie không phải lối đi bền vững; OAuth tránh nhập API token cá nhân nhưng vẫn cần cấp quyền. Khuyên dùng token có hạn và email cho Basic Auth; hỏi lại Jira Cloud hay Server/Data Center và task riêng hay dự án công khai.
4. **Người dùng:** Muốn ứng dụng chạy được trên Rex, đồng thời hỏi GUI của Rex dùng công nghệ gì.
5. **Grok:** Mô tả Rex tách terminal client và multiplexer/server giữ session. Nêu libghostty (Zig), server/CLI Go, client Mac Swift, client iOS/Windows native, và cấu hình Lua; còn nhắc Odin như thông tin chưa chắc chắn về Windows. Đây là bối cảnh, không phải lựa chọn công nghệ cho app; [tài liệu chính thức Rex](https://www.superlogical.com/rex/docs/what-is-rex) xác nhận client native, libghostty và mô hình server/session. Với app Jira chỉ cần TUI chuẩn, hỗ trợ màu và resize; không cần tích hợp Rex đặc biệt.
6. **Người dùng:** Xác nhận đang dùng Rex trên macOS.
7. **Grok:** Chốt khuyến nghị Bubble Tea/Bubbles/Lip Gloss, hỗ trợ true color và co giãn split pane, thử `go run .` hoặc binary. Nhắc alternate screen và mouse tùy chọn. Đề nghị gửi skeleton nạp ba biến môi trường, tải task được giao, dùng Bubbles List và các phím `j/k`, `Enter`, `r`, `q`. Bản chia sẻ không có skeleton hoàn chỉnh ở lượt cuối.

## 7. Tài liệu kỹ thuật

- [Atlassian: Jira Cloud issue search](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-search/) và [Basic Auth](https://developer.atlassian.com/cloud/jira/platform/basic-auth-for-rest-apis/).
- [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), [Lip Gloss](https://github.com/charmbracelet/lipgloss), [go-jira](https://github.com/andygrunwald/go-jira).
- [Superlogical: Rex](https://www.superlogical.com/rex/docs/what-is-rex).

**Phân loại bổ sung:** `Esc`, xử lý refresh lỗi, validation, test và hướng thay endpoint cũ là làm rõ để Codex triển khai; không phải lời xác nhận thêm của người dùng trong Grok.
