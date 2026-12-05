# Go Deep Dive — 24 tuần

Giáo trình Go chuyên sâu dành cho kỹ sư đã có nền tảng lập trình và kinh nghiệm backend. Go là trọng tâm; Node.js/V8/libuv được dùng làm hệ quy chiếu khi so sánh kiến trúc.

## Mục tiêu

- Hiểu sâu Go language semantics, runtime, compiler, memory và scheduler.
- Làm chủ concurrency, networking, performance engineering và distributed systems.
- Thực hành bằng ví dụ hoàn chỉnh, thí nghiệm và benchmark có kiểm soát.
- So sánh Go với Node.js theo cơ chế nội bộ, không ép tương đương một-một.

## Cấu trúc 24 tuần

| Giai đoạn | Chủ đề |
|---|---|
| 1 | Go Internals và Memory Model |
| 2 | Memory Management và Garbage Collection |
| 3 | Concurrency và Parallelism |
| 4 | Runtime và Scheduler |
| 5 | Compiler và Advanced Go |
| 6 | Networking và Backend Engineering |
| 7 | Performance Engineering |
| 8 | Distributed Systems và Architecture |

## Cấu trúc thư mục

```text
.
├── docs/
│   └── lessons/
│       └── phase-01/
│           └── Go-Lesson-01-Memory-Model.html
├── course/
│   └── go-vs-nodejs-comparison.md
├── playground/
│   ├── main.go
│   ├── go.mod
│   └── README.md
├── exercises/
│   ├── phase-01/
│   └── README.md
└── README.md
```

## Bắt đầu học

### 1. Đọc Lesson 01

Mở [`docs/lessons/phase-01/Go-Lesson-01-Memory-Model.html`](docs/lessons/phase-01/Go-Lesson-01-Memory-Model.html) trong trình duyệt. Tài liệu dùng tiếng Việt, có mục lục bên trái, sơ đồ, ví dụ và phần so sánh Go–Node.js.

### 2. Chạy Go Playground local

Yêu cầu Go 1.23+ và kết nối Internet để tải dependency / gọi dịch vụ Go Playground.

```bash
cd playground
go mod tidy
go run .
```

Mở <http://localhost:8080>. Không mở HTML bằng cách nhấp đúp nếu muốn nút Run hoạt động; cần truy cập qua local server để endpoint `/compile` cùng origin.

Lưu ý: Go Playground có sandbox và giới hạn tài nguyên; không dùng để benchmark, truy cập mạng hoặc thử tải production.

## Quy tắc giảng dạy

- Ít nhất 95% giải thích bằng tiếng Việt tự nhiên.
- Go là nội dung chính (70–80%); Node.js là công cụ đối chiếu (20–30%).
- Phân biệt language specification, compiler implementation và runtime implementation.
- Ví dụ phải hoàn chỉnh, chạy được; benchmark không được bịa số liệu.
- Cuối mỗi bài có mục **Go vs Node.js — Điều cần hiểu sau bài học**.

## Tiến độ

- [x] Lesson 01 — Memory Model, Values, Pointers, Slices, Stack & Heap
- [ ] Các bài tiếp theo sẽ được bổ sung theo lộ trình 24 tuần.

## License

Tài liệu hiện được chia sẻ cho mục đích học tập cá nhân. Bổ sung license rõ ràng trước khi tái phân phối rộng rãi.
