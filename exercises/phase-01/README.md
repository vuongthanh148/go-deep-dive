# Giai đoạn 1 — Go Internals và Memory Model

## Bài tập
1. **Pass-by-value:** viết hàm nhận `int`, thay đổi tham số và chứng minh biến ở caller không đổi.
2. **Pointer:** nhận `*T`, sửa pointee rồi gán lại biến pointer trong hàm; phân biệt hai hiệu ứng.
3. **Slice aliasing:** tạo hai slice dùng chung backing array, thay đổi phần tử và quan sát aliasing.
4. **Append:** so sánh `len < cap` với `len == cap`; giải thích khi nào append có thể tái sử dụng backing array.
5. **Independent copy:** dùng `make` và `copy`; giải thích vì sao đây là shallow copy.
6. **Escape analysis:** chạy `go build -gcflags='-m=2'` và diễn giải thông báo của compiler.

## Cách chạy
Từng thư mục con sẽ chứa chương trình hoàn chỉnh. Từ thư mục ví dụ, chạy:

```bash
go run .
```

Với thí nghiệm phân tích compiler, ghi lại phiên bản toolchain bằng `go version` và lệnh đã chạy.
