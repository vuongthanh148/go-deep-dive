# Chạy Go Playground local và từ ChatGPT Preview

Editor nằm trong HTML; nút **Chạy** gửi mã tới endpoint `/compile` của server Go. Server chuyển tiếp request tới Go Playground chính thức.

## Yêu cầu
- Go 1.23 trở lên.
- Kết nối Internet để gửi mã tới dịch vụ Go Playground.
- Chỉ khi muốn chạy từ ChatGPT Preview: cài `cloudflared` (macOS: `brew install cloudflared`).

## Cách chạy thông thường (cùng origin)

Từ thư mục gốc repository:

```bash
cd playground
go run .
```

Mở [http://localhost:8080](http://localhost:8080). Vì trang HTML và endpoint `/compile` cùng origin, không cần cấu hình CORS.

Không mở HTML bằng cách nhấp đúp.

## Dùng nút Run từ ChatGPT Preview

ChatGPT Preview chạy trong một origin riêng. Edge/Preview có thể chặn website trong iframe kết nối tới `localhost` do Local Network Access hoặc sandbox policy. CORS không thể tự vượt qua chặn này.

Cách thử nghiệm thuận tiện hơn là dùng HTTPS Quick Tunnel. Quick Tunnel tạo URL `trycloudflare.com` tạm thời trỏ về server local.

### Bước 1 — Lấy chính xác Preview origin

Trong Lesson 01, xem dòng **Preview origin** bên dưới editor. Sao chép toàn bộ origin (chỉ scheme + hostname + port nếu có; không thêm path). Ví dụ hình thức:

```text
https://<preview-host>
```

### Bước 2 — Khởi động Go server với CORS allowlist

macOS / Linux:

```bash
cd playground
PLAYGROUND_ALLOWED_ORIGINS="http://localhost:8080,http://127.0.0.1:8080,https://<preview-host>" go run .
```

Thay `https://<preview-host>` bằng origin đầy đủ vừa sao chép. Không thêm dấu `/` ở cuối. Mặc định server bind vào `127.0.0.1:8080`.

### Bước 3 — Mở một Terminal thứ hai và khởi động tunnel

Cài đặt nếu chưa có:

```bash
brew install cloudflared
```

Sau đó chạy:

```bash
cloudflared tunnel --url http://localhost:8080
```

Cloudflare sẽ in ra URL dạng `https://random-words.trycloudflare.com`. Giữ cả hai tiến trình (Go server và cloudflared) đang chạy.

### Bước 4 — Dán endpoint vào editor trong ChatGPT Preview

Ở ô **Địa chỉ dịch vụ chạy mã (Compile endpoint)**, nhập:

```text
https://random-words.trycloudflare.com/compile
```

Thay hostname bằng URL tunnel thật được in trong Terminal, rồi bấm **Áp dụng** và **Chạy**.

### Bước 5 — Đóng tunnel sau khi học xong

Nhấn `Ctrl+C` trong Terminal đang chạy cloudflared. Quick Tunnel dừng hoạt động khi tiến trình kết thúc; hostname mới sẽ được tạo ở lần chạy tiếp theo.

## Lưu ý bảo mật

- Quick Tunnel là public URL: bất kỳ ai có URL đều có thể truy cập service trong thời gian tunnel chạy. CORS allowlist chỉ giới hạn browser nào được đọc response; nó không phải authentication và không ngăn client tự gửi HTTP request.
- Chỉ dùng tunnel tạm thời cho mục đích học; không chia sẻ URL và tắt tunnel ngay sau khi sử dụng.
- Không dùng cách này cho dữ liệu nhạy cảm hoặc workload production. Nếu cần sử dụng lâu dài, triển khai endpoint HTTPS riêng có authentication, rate limiting và monitoring.
- Quick Tunnels dành cho testing/development, không có uptime guarantee; hostname đổi mỗi lần khởi động và giới hạn tối đa 200 request đồng thời.
- Không thêm origin `null` và không cấu hình wildcard `*`.
- Nếu Edge/Preview vẫn chặn request tới tunnel URL, kiểm tra Network Access của Preview và lỗi CORS trong DevTools. Dùng tab riêng `http://localhost:8080` là phương án local ổn định.

## Giới hạn Go Playground

Code chạy trong sandbox của Go Playground với giới hạn CPU, memory và thời gian. Không dùng để benchmark, truy cập mạng, đọc/ghi file tùy ý hoặc kiểm thử production.
