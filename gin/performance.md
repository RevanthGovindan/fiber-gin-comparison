# 🚀 Gin – Performance Metrics & Profiling Results

This document records the performance characteristics of the **Gin** framework
under the same workload, environment, and test methodology used for Fiber v3.

Test Endpoint:
```
GET /users/:id
```

Load Command:
```
wrk -t8 -c500 -d30s http://localhost:3000/users/1
```

Profiling:
```
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
```

---

## 1️⃣ CPU Profile Summary (pprof)

### Top CPU Consumers

| Function | Flat % | Interpretation |
|--------|--------|----------------|
| syscall.syscall | 72.01% | Kernel-level I/O (network syscalls) |
| runtime.kevent | 17.98% | macOS event polling (kqueue) |
| runtime.pthread_cond_wait | 2.79% | Goroutine waiting (idle threads) |
| runtime.usleep | 2.40% | OS-level sleep |
| runtime.pthread_cond_signal | 1.41% | Goroutine wakeups |
| runtime.mallocgc | 0.20% | Heap allocation / GC |
| internal/poll.(*FD).Write | 38.09% (cum) | Socket write operations |
| net/http.(*conn).readRequest | 0.74% (cum) | HTTP request parsing |

---

## 2️⃣ Key Observations

### 🔹 I/O Bound Behavior
- ~72% of CPU time is spent in `syscall.syscall`
- Indicates the service is **network / I/O bound**
- Application logic does not dominate CPU usage

### 🔹 Runtime & Scheduler Health
- `kevent`, `cond_wait`, and `usleep` indicate healthy idle behavior
- No busy spinning or scheduler contention
- Goroutines are efficiently parked and resumed

### 🔹 Memory & GC
- `runtime.mallocgc` accounts for **< 0.3%**
- No GC pressure observed
- Allocation rate is stable and non-problematic

---

## 3️⃣ What Is NOT a Bottleneck

The following do **not** dominate CPU time:

- Gin routing logic
- Handler business logic
- JSON serialization
- Garbage collection
- Mutex / lock contention

This confirms that Gin framework overhead is **not a limiting factor** for this workload.

---

## 4️⃣ Comparison Context (vs Fiber v3)

Under identical conditions:

- Both Gin and Fiber exhibit **I/O-bound behavior**
- Both frameworks show minimal GC impact
- No framework-specific CPU hotspot dominates execution

Differences are primarily in:
- Internal HTTP stack (`net/http` for Gin)
- Event polling and socket write paths

---

## 5️⃣ Performance Conclusion

✔ Gin handles high concurrency efficiently  
✔ CPU is not saturated by framework overhead  
✔ Runtime and scheduler behavior is healthy  
✔ Bottleneck lies outside application code  

For lightweight endpoints, Gin performance is limited by **network I/O**, not by the framework itself.

---

## 6️⃣ When Gin Would Become CPU-Bound

Gin would show application-level CPU dominance when:
- Heavy business logic is introduced
- Large JSON payloads are serialized
- Cryptographic or auth logic is added
- Downstream dependencies add latency

---

## 🏁 Final Summary

This profiling confirms that **Gin is production-ready and performant** for high-concurrency HTTP workloads.
Performance tuning efforts should focus on **business logic and I/O patterns**, not the framework.

---

## Tools Used
- wrk – load testing
- pprof – CPU profiling
- Go runtime scheduler & net/http stack
