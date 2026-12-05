# Chạy Go Playground local

Editor nằm trong HTML; nút **Chạy** gửi mã tới endpoint `/compile` của server local. Server chuyển tiếp request đến Go Playground chính thức. Cách này giữ trang và API cùng origin, tránh lỗi CORS của trình duyệt.

## Yêu cầu
- Go 1.23 trở lên (server chỉ dùng standard library).
- Kết nối Internet để gửi mã tới dịch vụ Go Playground.

## macOS / Linux
Từ thư mục gốc repository:

```bash
cd playground
go run .
```

## Windows
Từ thư mục gốc repository, mở PowerShell:

```powershell
cd playground
go run .
```

Mở [http://localhost:8080](http://localhost:8080).

Không mở file HTML bằng cách nhấp đúp. Hãy truy cập qua `http://localhost:8080` để trang bài học và endpoint `/compile` cùng origin.

## Giới hạn và an toàn
- Server chỉ bind `127.0.0.1:8080` theo mặc định.
- Endpoint chỉ chuyển tiếp POST `/compile` tới URL Playground cố định, giới hạn body 1 MiB và timeout 60 giây.
- Go Playground chạy code trong sandbox có giới hạn tài nguyên. Không dùng để benchmark, truy cập mạng, đọc/ghi file tùy ý hoặc kiểm thử production.
- Đây là công cụ học tập local, không phải dịch vụ để public lên Internet.
