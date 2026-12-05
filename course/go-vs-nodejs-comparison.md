# Quy chuẩn học so sánh Go và Node.js — áp dụng toàn khóa

## 1. Nguyên tắc

- **Go là đối tượng học chính.** Node.js/V8/libuv là hệ quy chiếu cho người đã có kinh nghiệm Node.js; không dạy Node.js song song.
- Phân bổ tham khảo: 70–80% Go internals/runtime/compiler/performance/architecture; 20–30% so sánh.
- Chỉ so sánh khi có giá trị kiến trúc. Không ép abstraction tương đương một-một.
- Phân biệt: cùng bài toán nhưng khác cơ chế; cùng tên nhưng khác ngữ nghĩa; khác tên nhưng vai trò gần nhau; không có đối ứng trực tiếp.
- Ít nhất 95% giải thích, sơ đồ, bài tập, quiz và feedback bằng tiếng Việt tự nhiên. Giữ nguyên keyword, identifier, API, command và tên công nghệ.

## 2. Khung A–G cho mỗi chủ đề phù hợp

### A. Problem — Bài toán
Nêu vấn đề kỹ thuật, lý do cơ chế tồn tại, điều gì xảy ra nếu thiếu nó, cùng yêu cầu performance, scalability, resource và developer experience.

### B. Node.js implementation
Mô tả luồng thực thi thực tế; vai trò JavaScript, V8, Event Loop, libuv, thread pool, Worker Threads và OS threads khi liên quan. Phân biệt JavaScript execution, asynchronous I/O, thread pool và OS threads.

### C. Go implementation
Mô tả vai trò của language semantics, compiler, runtime, goroutine, scheduler, OS thread và netpoller. Phân biệt abstraction ở cấp ngôn ngữ với implementation của runtime.

### D. Internal mechanism comparison
Dùng bảng khi có ích: kiến trúc, execution model, scheduling, memory, synchronization, resource utilization, performance, failure modes và trade-offs.

### E. Why the designs differ
Giải thích bối cảnh thiết kế và đánh đổi; trường hợp nào mỗi hướng có lợi thế; không kết luận ngôn ngữ nào luôn tốt hơn.

### F. Practical experiment
Khi thích hợp, cung cấp hai chương trình Go/Node.js hoàn chỉnh giải quyết cùng input và workload; hướng dẫn cài/chạy/đo; chỉ số quan sát; kết quả kỳ vọng; yếu tố gây nhiễu. Không dùng pseudocode hoặc benchmark number chưa đo.

### G. Mental model
Kết thúc bằng một mô hình tư duy ngắn, giúp nhớ cơ chế thay vì chỉ nhớ API.

Cuối mỗi bài có phần **Go vs Node.js — What You Should Understand** gồm 3–5 khác biệt, cơ chế nội bộ, trade-off và một câu hỏi tư duy.

## 3. Bản đồ tích hợp 8 giai đoạn

### Giai đoạn 1 — Go Internals & Memory Model
- Value semantics/pass-by-value ↔ JavaScript object reference behavior.
- Go pointers ↔ JavaScript references; nêu rõ không tương đương trực tiếp.
- Go arrays/slices ↔ JavaScript Array; nhấn mạnh slice header, backing array, len/cap và sự khác nhau giữa copy slice descriptor với copy object reference.
- Go maps ↔ JavaScript Map/Object; khác biệt semantics và implementation.
- Interfaces, empty interface, typed nil, method sets ↔ object/prototype/dynamic dispatch ở mức abstraction phù hợp.
- Struct layout/alignment ↔ V8 object representation.
- Stack/heap/escape analysis ↔ V8 allocation và runtime optimization; không coi là cùng cơ chế.

### Giai đoạn 2 — Memory Management & Garbage Collection
- Go allocator, heap, size classes, spans, pages, tiny allocator ↔ V8 allocator và heap spaces.
- Concurrent mark-and-sweep, tri-color marking, write barrier ↔ chiến lược GC của V8 theo phiên bản.
- Allocation rate, object lifetime, GC pressure, pause, throughput, latency.
- GOGC/GOMEMLIMIT ↔ heap limits và cơ chế cấu hình Node/V8.
- Go escape analysis ↔ V8 escape-related optimization: không phải đối ứng một-một.

### Giai đoạn 3 — Concurrency & Synchronization
- Goroutine ↔ async function/Promise: khác biệt giữa task bất đồng bộ và đơn vị thực thi.
- Channel ↔ Promise/message queue: một số bài toán phối hợp gần nhau nhưng semantics khác.
- Mutex/RWMutex/atomic ↔ Worker Threads, SharedArrayBuffer và Atomics.
- WaitGroup ↔ Promise.all ở góc độ chờ hoàn tất, không đồng nhất cơ chế.
- Context cancellation ↔ AbortController/AbortSignal.
- Worker pool Go ↔ Worker Threads pool.
- Phải phân biệt concurrency với parallelism; async/await không tự đồng nghĩa multi-threading; Node.js không chỉ có một thread ở mọi tầng.

### Giai đoạn 4 — Go Runtime & Scheduler
- GMP scheduler ↔ Event Loop và libuv; không xem đây là hai scheduler cùng loại.
- Work stealing ↔ libuv thread pool; giải thích vai trò khác nhau.
- Goroutine lifecycle ↔ callback/task lifecycle.
- Go netpoller ↔ libuv I/O polling.
- Go preemption ↔ JavaScript task scheduling và giới hạn ngắt một đoạn JavaScript đang chạy.
- Blocking syscall trong Go ↔ non-blocking I/O trong Node.js.
- GOMAXPROCS ↔ Worker Threads/cluster; phân biệt process, OS thread và P.

### Giai đoạn 5 — Compiler & Advanced Go
- Go compiler pipeline/AOT ↔ V8 interpreter/baseline/optimizing JIT theo phiên bản.
- SSA, inlining, devirtualization, bounds-check elimination ↔ tối ưu runtime của V8.
- Static typing ↔ dynamic typing và speculative optimization.
- Generics ↔ generic programming patterns trong JavaScript; không khẳng định cùng cơ chế monomorphization.
- Reflection/introspection, linker/binary/deployment.
- Phân biệt compile-time optimization với runtime optimization.

### Giai đoạn 6 — Networking & Backend
- net/http ↔ Node.js http; mô tả đường đi request thực tế.
- Netpoller ↔ libuv polling; TCP, TLS, keep-alive, connection pooling.
- Blocking-style Go API ↔ non-blocking Node API ở bề mặt; giải thích runtime bên dưới.
- Context/deadline ↔ AbortSignal/timeouts.
- Go middleware ↔ Express/Fastify middleware.
- database/sql pool ↔ Node.js database pool.
- Streaming, WebSocket, backpressure và graceful shutdown.

### Giai đoạn 7 — Performance Engineering
- go test -bench, benchmem, pprof, runtime/trace ↔ Node profiler, heap snapshots và performance tracing.
- CPU, heap, allocation, contention, GC, event-loop lag.
- Throughput, p50/p95/p99, cache locality, false sharing.
- sync.Pool ↔ object reuse/pooling trong Node.js; nêu vòng đời và trade-off.
- Benchmark phải ghi workload, phiên bản Go/Node.js, OS, CPU, cấu hình, số lần chạy và giới hạn kết luận.

### Giai đoạn 8 — Distributed Systems & Architecture
- Goroutine-per-request ↔ event-driven request handling.
- Bounded concurrency, backpressure, worker pool, message queue.
- Retry, timeout, cancellation, idempotency, resource management.
- Go microservices ↔ Node.js microservices; so sánh theo workload, latency, throughput, đội ngũ và hệ sinh thái.
- Observability, tracing, production debugging và reliability.
- Không mặc định Go luôn tốt hơn Node.js.

## 4. Chuẩn thí nghiệm và benchmark

1. Hai phiên bản phải giải quyết cùng bài toán, cùng input và workload.
2. Không cố tình viết code kém tối ưu ở một ngôn ngữ.
3. Tách CPU-bound và I/O-bound; tách concurrency và parallelism.
4. Đo throughput, latency p50/p95/p99, CPU và memory khi phù hợp.
5. Ghi phiên bản Go, Node.js, OS, CPU và cấu hình.
6. Chạy nhiều lần; nêu cách tổng hợp kết quả và sai số.
7. Không tạo benchmark number giả; chỉ báo cáo khi thực sự đo.
8. Giải thích bằng cơ chế; lưu ý warm-up JIT, GC, scheduler, connection reuse và tải nền.

## 5. Chuẩn độ chính xác

- Ưu tiên Go specification, Go compiler/runtime source và tài liệu chính thức Node.js, V8, libuv.
- Ghi phiên bản/phạm vi khi mô tả implementation detail.
- Phân biệt language guarantee, compiler behavior và runtime implementation.
- Nếu chưa xác minh được chi tiết nội bộ, nêu rõ giới hạn.
- Không tạo bảng nếu hai hệ thống không có đối ứng kiến trúc có ý nghĩa.
- Mỗi ví dụ phải hoàn chỉnh, chạy độc lập; hướng dẫn lệnh chạy và expected output.

## 6. Trạng thái
- Lesson 01 đã có phần so sánh Value/Pointer/Slice và editor Playground.
- Lesson 02–24 áp dụng bản đồ 8 giai đoạn và khung A–G tùy mức độ phù hợp.
