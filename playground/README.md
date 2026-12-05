# Go Playground local — công cụ tùy chọn

**Không cần thư mục này cho quy trình học thông thường.** Mỗi bài HTML hướng dẫn sao chép code và mở [Go Playground chính thức](https://go.dev/play/) ở tab riêng.

Thư mục này giữ lại một proxy local thử nghiệm cho mục đích nghiên cứu cách tích hợp editor với Playground API. Nó có thể cần cấu hình CORS/HTTPS tunnel khi truy cập từ iframe hoặc website khác. Đây không phải thành phần bắt buộc của giáo trình.

Nếu muốn thử proxy local:
```bash
cd playground
go run .
```

Sau đó mở http://localhost:8080 trong tab trình duyệt riêng. Cấu hình nâng cao (allowlist origin/tunnel) chỉ dành cho thử nghiệm; không triển khai public mà chưa bổ sung authentication, rate limiting và kiểm soát truy cập.

Go Playground có sandbox và giới hạn tài nguyên. Không sử dụng để benchmark, chạy tải production hoặc thực thi code cần truy cập file/network tùy ý.
