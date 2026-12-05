# Chạy Go Playground local

Editor nằm trong HTML; nút **Chạy** gửi mã tới endpoint `/compile` của server local. Server chuyển tiếp request tới Go Playground chính thức.

## Yêu cầu
- Go 1.23 trở lên.
- Kết nối Internet để gửi mã tới dịch vụ Go Playground.

## Cách chạy thông thường (cùng origin)

Từ thư mục gốc repository:

```bash
cd playground
go run .
```

Mở [http://localhost:8080](http://localhost:8080). Vì trang HTML và endpoint `/compile` cùng origin, bạn không cần cấu hình CORS.

Không mở HTML bằng cách nhấp đúp.

## Dùng nút Run từ ChatGPT Preview

ChatGPT Preview không nằm trên origin `http://localhost:8080`. Vì vậy đường dẫn tương đối `/compile` sẽ trỏ vào host Preview, không phải server local. HTML hiện tự dùng URL tuyệt đối `http://localhost:8080/compile` khi nó được mở từ Preview.

Để server chấp nhận request cross-origin, cần thêm **origin chính xác** của Preview vào allowlist:

1. Mở Lesson 01 trong ChatGPT Preview.
2. Tìm dòng `Preview origin: ...` bên dưới editor.
3. Nếu đó là một origin HTTPS cụ thể, sao chép nguyên origin (chỉ scheme + host + port, không có path).
4. Khởi động lại server với origin đó trong biến môi trường.

macOS / Linux:

```bash
cd playground
PLAYGROUND_ALLOWED_ORIGINS="http://localhost:8080,http://127.0.0.1:8080,https://PREVIEW-ORIGIN-HERE" go run .
```

PowerShell:

```powershell
cd playground
$env:PLAYGROUND_ALLOWED_ORIGINS="http://localhost:8080,http://127.0.0.1:8080,https://PREVIEW-ORIGIN-HERE"
go run .
```

Thay `https://PREVIEW-ORIGIN-HERE` bằng đúng giá trị hiển thị. Không thêm dấu `/` ở cuối.

**Không thêm `null` và không dùng `*`**. Origin `null` thường biểu thị một tài liệu có opaque origin/sandbox; cho phép nó sẽ mở quyền quá rộng và không giải quyết được các giới hạn iframe/Local Network Access.

## Giới hạn riêng của ChatGPT Preview và Edge

- ChatGPT code preview chạy trong sandbox; chính sách network access của Preview/workspace có thể yêu cầu cấp quyền hoặc chặn kết nối ngoài.
- Microsoft Edge từ phiên bản 143 áp dụng Local Network Access khi trang public kết nối tới localhost. Edge yêu cầu quyền người dùng; request từ iframe còn phụ thuộc việc trang cha có cấp quyền `local-network-access` cho iframe hay không.
- CORS chỉ quyết định server có cho phép một origin đọc response hay không. Nó không thể vượt qua CSP, sandbox hoặc Permissions Policy của iframe.
- Nếu Preview origin là `null`, hoặc Edge báo quyền Local Network bị chặn, chạy Lesson 01 qua tab riêng `http://localhost:8080`. Cách này cùng origin và là phương án local ổn định nhất.
- Nếu cần chạy ngay trong Preview mà host không cấp Local Network Access, cần triển khai proxy thành một HTTPS endpoint công khai có authentication và CORS allowlist; không nên mở local proxy ra mọi origin.

## Giới hạn thực thi

Go Playground chạy code trong sandbox có giới hạn CPU, memory và thời gian. Không dùng để benchmark, truy cập mạng, đọc/ghi file tùy ý hoặc kiểm thử production.
