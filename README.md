# Go Deep Dive — 24 tuần

Giáo trình Go chuyên sâu dành cho kỹ sư đã có nền tảng lập trình và kinh nghiệm backend. Go là trọng tâm; Node.js/V8/libuv là hệ quy chiếu để giải thích thiết kế và trade-off khi có giá trị kiến trúc.

## Mục tiêu
- Hiểu sâu Go language semantics, compiler, runtime, memory, scheduler và networking.
- Làm chủ concurrency, performance engineering, backend và distributed systems.
- Học bằng giáo trình HTML tiếng Việt, sơ đồ, ví dụ hoàn chỉnh, thí nghiệm và bài tập.
- So sánh Go với Node.js theo cơ chế nội bộ, không ép tương đương một-một.

## Lộ trình 24 tuần

Xem [lộ trình chi tiết](course/24-week-curriculum.md) và [quy chuẩn so sánh Go–Node.js](course/go-vs-nodejs-comparison.md).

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

## Bắt đầu học

### 1. Đọc Lesson 01

Mở [Go-Lesson-01-Memory-Model.html](docs/lessons/phase-01/Go-Lesson-01-Memory-Model.html) trong trình duyệt. Tài liệu dùng tiếng Việt, có mục lục bên trái, sơ đồ, ví dụ và phần so sánh Go–Node.js.

### 2. Chạy editor Go local

Yêu cầu Go 1.23+ và kết nối Internet để gửi code đến dịch vụ Go Playground.

```bash
cd playground
go run .
```

Mở http://localhost:8080. Không mở HTML bằng cách nhấp đúp; cần truy cập qua local server để trang và endpoint `/compile` cùng origin. Hướng dẫn chi tiết ở [playground/README.md](playground/README.md).

### 3. Làm bài tập

Bắt đầu từ [exercises/phase-01](exercises/phase-01/README.md).

## Quy tắc giảng dạy
- Ít nhất 95% phần giải thích bằng tiếng Việt tự nhiên.
- Go là nội dung chính (70–80%); Node.js là công cụ đối chiếu (20–30%).
- Phân biệt language specification, compiler implementation và runtime implementation.
- Code phải hoàn chỉnh, có thể chạy; không dùng pseudocode thay cho ví dụ thực hành.
- Benchmark phải ghi rõ môi trường và workload; không đưa số liệu chưa đo.
- Cuối mỗi bài có mục **Go vs Node.js — Điều cần hiểu sau bài học**.

## Tiến độ
- [x] Lesson 01 — Memory Model, Values, Pointers, Slices, Stack & Heap
- [ ] Các bài tiếp theo sẽ được bổ sung theo lộ trình 24 tuần.

## Cấu trúc repository

```text
.
├── .github/workflows/go.yml
├── course/
│   ├── 24-week-curriculum.md
│   └── go-vs-nodejs-comparison.md
├── docs/lessons/phase-01/
│   └── Go-Lesson-01-Memory-Model.html
├── exercises/phase-01/
├── playground/
│   ├── go.mod
│   ├── main.go
│   └── README.md
└── README.md
```
