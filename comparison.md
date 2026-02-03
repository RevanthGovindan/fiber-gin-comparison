# ⚖️ Go Web Framework Performance Comparison
## Fiber v3 vs Gin (Apple Silicon – Controlled Benchmark)

This document provides a **side-by-side performance comparison** between
**Fiber v3** and **Gin**, based on identical workloads, tools, and environments.

The goal is **not** to declare a universal winner, but to clearly explain
**where differences come from and when they matter**.

---

## 1️⃣ Test Environment

| Parameter | Value |
|---------|-------|
| OS | macOS (Darwin) |
| Architecture | arm64 |
| CPU | Apple M4 |
| Go Version | Same for both |
| Load Tool | wrk |
| Profiler | pprof |
| Duration | 30s |
| Concurrency | 500 |
| Threads | 8 |

---

## 2️⃣ Workload Definition

### Endpoints Tested
```
GET  /users/:id
POST /orders
POST /login
```

### Characteristics
- JSON parsing & serialization
- In-memory store (no external DB)
- Deterministic responses
- No artificial delays unless explicitly added

---

## 3️⃣ High-Level Results Summary

| Aspect | Fiber v3 | Gin |
|------|----------|-----|
| Primary Bottleneck | Network / I/O | Network / I/O |
| CPU Saturation | No (until CPU work added) | No (until CPU work added) |
| GC Pressure | Minimal | Minimal |
| Lock Contention | None observed | None observed |
| Scheduler Health | Healthy | Healthy |

---

## 4️⃣ CPU Profiling Comparison (pprof)

### Common Patterns Observed

Both frameworks show dominance of:

- `syscall.syscall`
- `internal/poll.(*FD).Read/Write`
- OS event polling (`kevent` on macOS)

This indicates both systems are **I/O-bound**, not CPU-bound, for lightweight endpoints.

---

### Fiber v3 – CPU Profile Characteristics

- Application logic (`handlers.burnCPU`) becomes visible when CPU work is added
- Framework routing (`fiber.(*App).next`) appears but does not dominate
- Very low GC and allocation overhead
- Designed on `fasthttp`, avoiding `net/http`

---

### Gin – CPU Profile Characteristics

- Heavy presence of `internal/poll.(*FD).Write` and `net/http` stack
- Application logic not dominant for lightweight endpoints
- Slightly higher visibility of HTTP parsing paths
- Uses standard `net/http` server

---

## 5️⃣ Memory & Allocation Behavior

| Metric | Fiber v3 | Gin |
|------|----------|-----|
| Allocations per request | Lower | Slightly higher |
| GC visibility in pprof | Negligible | Negligible |
| Memory stability | Stable | Stable |

Neither framework showed GC-induced latency or memory leaks.

---

## 6️⃣ Scalability Behavior

Both frameworks:

- Scale linearly with concurrency
- Plateau only at I/O saturation
- Recover immediately when load drops
- Show no pathological scheduler behavior

No early latency explosion or throughput collapse was observed.

---

## 7️⃣ What These Benchmarks PROVE

✔ Both Fiber v3 and Gin are production-grade  
✔ Framework overhead is negligible for simple endpoints  
✔ Bottlenecks are workload-driven, not framework-driven  
✔ Optimization effort should focus on business logic and I/O  

---

## 8️⃣ What These Benchmarks DO NOT PROVE

❌ That one framework is always faster  
❌ Performance under DB-heavy or crypto-heavy workloads  
❌ Real-world latency across networks  
❌ Behavior under failure of downstream dependencies  

---

## 9️⃣ When to Choose Which

### Choose Fiber v3 if:
- You want lower-level control
- You prefer `fasthttp`
- You aim for maximum raw throughput
- You are comfortable outside `net/http`

### Choose Gin if:
- You want ecosystem familiarity
- You rely heavily on `net/http` middleware
- You prefer readability and convention
- You want easier compatibility with standard tools

---

## 🏁 Final Conclusion

Under identical conditions, **both Fiber v3 and Gin perform extremely well**.
For lightweight HTTP workloads, performance differences are **marginal and I/O-bound**.

The deciding factors should be:
- Team familiarity
- Middleware ecosystem
- Long-term maintainability
- Architectural fit

Not microbenchmarks alone.

---

## 📁 Repository References

```
fiber/PERFORMANCE.md   → Fiber v3 detailed metrics
gin/PERFORMANCE.md     → Gin detailed metrics
results/               → Raw pprof profiles
```

---

## 🔧 Tools Used

- wrk – Load & concurrency testing
- pprof – CPU & memory profiling
- Go runtime scheduler analysis
