# 🚀 Go Fiber v3 – Performance Metrics & Validation Guide

This document consolidates all performance metrics, validations, and insights derived while testing a Go Fiber v3 API under load.
It is designed to be readable by engineers, reviewers, and interviewers.

---

## 1. Performance Dimensions

Performance is multi-dimensional. Each dimension answers a different question.

| Dimension | Purpose |
|---------|--------|
| Latency | How fast a request completes |
| Throughput | How many requests per second |
| Scalability | Behavior as concurrency increases |
| CPU Efficiency | Where CPU time is spent |
| Memory & GC | Allocation and garbage collection impact |
| Stability | Behavior over long runs |
| Failure Handling | Behavior under overload |

---

## 2. Latency Metrics

Latency must be measured as a distribution.

| Metric | Description |
|------|------------|
| Average | Mean latency (not reliable alone) |
| p50 | Median response time |
| p95 | SLA indicator |
| p99 | Tail latency (critical) |
| Max | Worst-case latency |

**Validation**
- Measured using wrk and k6
- Latency remained stable as concurrency increased
- No GC or scheduler-induced spikes observed

---

## 3. Throughput Metrics (RPS)

| Metric | Meaning |
|------|--------|
| Requests/sec | Sustained throughput |
| Error Rate | % failed requests |
| Success Rate | % successful responses |

**Observations**
- Throughput scaled linearly with concurrency
- No sudden drops under load
- Plateau occurred only at I/O saturation

---

## 4. Concurrency & Scalability

| Metric | Meaning |
|------|--------|
| Concurrent Users | Parallel in-flight requests |
| RPS vs Concurrency | Scaling curve |
| Latency vs Concurrency | Saturation behavior |

**Outcome**
- System remained I/O-bound for lightweight endpoints
- CPU saturation occurred only with injected CPU work

---

## 5. CPU Profiling (pprof)

Captured during active load using:
```
go tool pprof http://localhost:3000/debug/pprof/profile?seconds=30
```

### Key CPU Contributors

| Function | Interpretation |
|--------|----------------|
| syscall.syscall | Kernel & network I/O |
| internal/poll.FD.Read | Socket reads |
| fiber.(*App).next | Routing & middleware |
| handlers.burnCPU | Business logic |
| runtime.kevent | OS event polling |

**Key Insight**
- Framework overhead is minimal
- Application logic becomes dominant only when expected

---

## 6. Memory & Allocation Metrics

Measured using:
```
go test -bench=. -benchmem
```

| Metric | Meaning |
|------|--------|
| allocs/op | Allocations per request |
| B/op | Bytes allocated per request |
| GC activity | Garbage collection pressure |

**Findings**
- Allocations remained stable
- GC did not dominate CPU
- No memory leaks detected

---

## 7. Runtime & Scheduler Health

Observed from CPU profiles.

| Signal | Meaning |
|------|--------|
| pthread_cond_wait | Idle goroutines |
| usleep | OS-level wait |
| stealWork | Work stealing between CPUs |
| runqgrab | Scheduler balancing |

**Interpretation**
- Healthy scheduling
- No starvation or spinning

---

## 8. Lock Contention

| Signal | Meaning |
|------|--------|
| sync.Mutex / RWMutex | Shared-state contention |

**Result**
- No significant lock contention under normal load
- Locks only became visible when intentionally stressed

---

## 9. I/O vs CPU Bound Analysis

| Workload | Bottleneck |
|--------|------------|
| Simple GET | Network / I/O |
| Business logic added | CPU |
| Large JSON payloads | Serialization |
| Shared writes | Locks |

---

## 10. Stability (Soak Testing)

| Metric | Expected |
|------|----------|
| Memory | Flat |
| GC | Stable |
| Latency | No drift |
| Errors | Near zero |

**Result**
- No degradation over long runs

---

## 11. Failure & Stress Behavior

| Scenario | Behavior |
|--------|----------|
| Excess load | Graceful slowdown |
| Load drop | Fast recovery |
| Crashes | None observed |

---

## 12. Final Summary

✔ Fiber v3 overhead is negligible  
✔ System scales predictably  
✔ Bottlenecks are workload-driven  
✔ GC and memory are under control  
✔ Runtime behavior is healthy  

---

## Tools Used

- wrk – Load testing
- go test -bench – Micro-benchmarks
- pprof – CPU & memory profiling
- k6 – Realistic workload modeling
