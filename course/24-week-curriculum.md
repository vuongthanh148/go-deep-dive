# Lộ trình Go Deep Dive — 24 tuần

Go là nội dung học chính. Node.js/V8/libuv là hệ quy chiếu để làm rõ thiết kế khi có ích; không biến chương trình thành khóa học Node.js.

## Phân bổ
- 70–80%: Go language, compiler, runtime, memory, concurrency, networking, performance và architecture.
- 20–30%: đối chiếu cơ chế Node.js/V8/libuv.
- Nhịp học tham khảo: 1–2 giờ mỗi ngày.
- Mỗi tuần có bài đọc, ví dụ chạy được, thí nghiệm, bài tập và phần tự kiểm tra.

## Lịch 24 tuần

| Tuần | Giai đoạn | Trọng tâm Go | Đối chiếu Node.js khi phù hợp |
|---:|---|---|---|
| 01 | 1 · Internals & Memory | Value semantics, pointer, slice, backing array, append | JavaScript reference, Array, object aliasing |
| 02 | 1 · Internals & Memory | Map, interface, empty interface, typed nil | Map/Object, dynamic object model |
| 03 | 1 · Internals & Memory | Method set, interface satisfaction, struct layout, alignment | Prototype dispatch, V8 object representation |
| 04 | 1 · Internals & Memory | Stack, heap, escape analysis, ownership, allocation | V8 heap spaces và runtime allocation optimization |
| 05 | 2 · Memory & GC | Allocator, size classes, spans, pages, tiny allocator | V8 allocator và heap spaces |
| 06 | 2 · Memory & GC | Concurrent mark-and-sweep, tri-color marking, write barrier | Tracing GC của V8, khác biệt implementation |
| 07 | 2 · Memory & GC | GC pacing, GOGC, GOMEMLIMIT, memory pressure | Node/V8 heap limits và GC options |
| 08 | 3 · Concurrency | Goroutine, channel, buffer, select, synchronization | Async function, Promise, message passing |
| 09 | 3 · Concurrency | Mutex, RWMutex, atomic, WaitGroup, Once, Cond | Worker Threads, SharedArrayBuffer, Atomics |
| 10 | 3 · Concurrency | Context, cancellation, race, deadlock, structured concurrency | AbortController, shared-memory race |
| 11 | 3 · Concurrency | Worker pool, pipeline, fan-in/fan-out, backpressure | Worker pool và event-driven flow |
| 12 | 4 · Runtime & Scheduler | GMP: G, M, P; queues; goroutine lifecycle | Event Loop và libuv ở đúng tầng kiến trúc |
| 13 | 4 · Runtime & Scheduler | Work stealing, syscall, netpoller, preemption | libuv thread pool, I/O polling, JS task execution |
| 14 | 4 · Runtime & Scheduler | Stack growth, GOMAXPROCS, runtime metrics, tracing | Worker Threads/cluster và event-loop lag |
| 15 | 5 · Compiler | Compiler pipeline, parsing, type checking, SSA | V8 interpreter và JIT pipeline |
| 16 | 5 · Compiler | Inlining, devirtualization, bounds-check elimination, escape | V8 speculative optimization và deoptimization |
| 17 | 5 · Compiler | Generics, constraints, reflection, method dispatch | Dynamic typing và generic programming patterns |
| 18 | 5 · Compiler | Linker, binary, assembly, build/debug toolchain | Node runtime deployment và startup/runtime compilation |
| 19 | 6 · Networking & Backend | TCP/UDP, HTTP, TLS, net/http internals | Node http, libuv, connection lifecycle |
| 20 | 6 · Networking & Backend | Keep-alive, pooling, middleware, REST, gRPC, JSON | Express/Fastify middleware và DB pool |
| 21 | 6 · Networking & Backend | Streaming, WebSocket, backpressure, graceful shutdown | Streams, WebSocket, AbortSignal |
| 22 | 7 · Performance | Benchmark, pprof, CPU/heap/allocation profile, trace | Node profiler, heap snapshot, performance tracing |
| 23 | 7–8 · Performance & Distributed | Latency, throughput, p99, contention, cache locality | Event-loop lag và runtime/GC impact |
| 24 | 8 · Distributed Systems | Reliability, retries, idempotency, observability, architecture capstone | So sánh lựa chọn Go/Node theo workload và trade-off |

## Chuẩn hoàn thành mỗi tuần
1. Giải thích được vấn đề kỹ thuật và lý do cơ chế tồn tại.
2. Mô tả được luồng thực thi và phân biệt specification với implementation detail.
3. Chạy được ví dụ Go hoàn chỉnh; có ví dụ Node.js khi phép đối chiếu hữu ích.
4. Đo đạc có kiểm soát khi nói về hiệu năng; không suy diễn từ một lần chạy.
5. Hoàn thành bài tập và trả lời câu hỏi tư duy cuối tuần.
