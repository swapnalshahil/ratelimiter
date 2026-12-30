# Weekly work log

[Study plan](README.md) · [Day 1 instructions](README.md#day-1) · [Session template](#session-template)

**Current step** — Week 1, Step 6. Test concurrent access and synchronize bucket updates.

**Time budget** — 18 hours per week. Add actual time after each session.

Tick a step when you can show what you did. Append dated entries under the relevant week, keeping earlier entries intact. Include failed attempts and what you learned. Update the current step when you finish a session.

## Week 1

**In-memory Token Bucket** · Planned 18 h · Actual time pending

- [x] 1. Run the seven [environment checks](README.md#day-1) and record the results below.
- [ ] 2. Answer the [five design questions](README.md#first-design-exercise) in your own words.
- [x] 3a. Initialize Git and connect the local branch to GitHub over SSH.
- [x] 3b. Choose the module path, initialize the Go module, and inspect `go.mod`.
- [x] 4. Trace a bucket by hand and decide how to represent capacity, refill rate, balance, and elapsed time.
- [x] 5a. Define the bucket and validate its initial state in `NewTokenBucket`.
- [x] 5b. Implement `Allow` and a time-controlled helper for lazy refill.
- [x] 5c. Test successful initialization and invalid constructor inputs.
- [x] 5d. Test burst, exhaustion, fractional refill, backward timestamps, and the capacity cap.
- [ ] 6. Synchronize concurrent access and test simultaneous requests.
- [ ] 7. Support multiple client identities and test isolation.
- [ ] 8. Bound memory with idle expiry and an entry limit. Test eviction.
- [ ] 9. Run tests, race detection, and serial and parallel benchmarks. Record the baseline and review the code.

### Setup record

| Check | Result |
| --- | --- |
| Go version | 1.26.2 (darwin/amd64) |
| GOPATH and GOROOT | `~/go` and `/usr/local/Cellar/go/1.26.2/libexec` |
| Git version | 2.50.1 |
| Docker and Compose versions | 29.4.3 and v5.1.3 |
| Project directory and contents | `ratelimiter/` contains `.git/`, `.gitignore`, both Markdown files, and `go.mod` |
| Chosen module path | `github.com/swapnalshahil/ratelimiter` |

### Design notes

| Question | My reasoning |
| --- | --- |
| Requests admitted across the 200 ms boundary | |
| Fixed-window limitation | |
| Proposed improvement | |
| Concurrent map and counter access | |
| Maximum across three independent servers | |

### Week 1 entries

**2026-12-28 — Planning**

- Selected a distributed rate limiter and traffic control plane as the Go portfolio project.
- Set a weekly budget of 18 hours and chose guided, hands-on implementation.
- Added the study plan and weekly log. The initial folder contained an empty README and had no Git repository.
- Next step is to run the environment checks. No implementation or benchmarks yet.

**2026-12-28 — Git setup**

- Initialized Git on `main` and added `git@github.com:swapnalshahil/ratelimiter.git` as `origin`.
- Verified SSH access with `git ls-remote` and fetched GitHub's initial commit (`3977ff4`), which contained only `.gitignore`.
- Set local `main` to track `origin/main`. Both Markdown files remain local until committed and pushed.

**2026-12-28 — Go module initialization**

- Verified the environment and confirmed the module path using `go env GOMOD` and `go list -m`.
- Reviewed how a package import path combines the exact module path with the package directory relative to the module root.

**2026-12-29 — Gateway entry point and Token Bucket constructor**

- Verified the gateway startup message and reviewed the bucket trace. Refill must stop at capacity, and fractional tokens carry over.
- Replaced the zero timestamp with `time.Now()` and split configuration validation by field.
- Build and vet passed. Temporary constructor checks passed for 11 invalid and 2 valid inputs. Repository tests are still pending.
- Review follow-up: make validation errors specific to each field and leave gateway context to the caller.

**2026-12-30 — Lazy refill and admission**

- Fixed the method call to use the receiver and documented the single-threaded limitation.
- Build, vet, and formatting checks passed. Temporary tests exercised `Allow` and nine timed requests, including fractional credit, idle refill, and backward timestamps.
- Next, add permanent tests in `internal/limiter/tokenbucket_test.go`.

**2026-12-30 — Constructor tests**

- Constructor tests passed, including nine named invalid-input cases. Package statement coverage was 37.5%.
- The new balance assertion caught an intentionally empty initial bucket in a temporary copy.

**2026-12-31 — Token Bucket admission tests**

- Limiter tests passed 100 consecutive runs with 100% statement coverage in the package coverage run. Formatting and vet checks passed.
- The public API test caught a deliberately broken copy of `Allow` that returned true without spending a token.
- Concurrent access remains untested and unsynchronized.

## Week 2

**Algorithms and HTTP gateway** · Planned 18 h · Actual time pending

- [ ] 1. Implement and test Sliding Window Log and Sliding Window Counter.
- [ ] 2. Compare accuracy and memory costs, then define a common decision interface.
- [ ] 3. Build the HTTP server and middleware.
- [ ] 4. Apply tenant, route, and API-key rules and test overlapping quotas.
- [ ] 5. Verify allowed responses, HTTP 429, and retry headers.
- [ ] 6. Test cancellation and graceful shutdown.

**Evidence to save** — A short HTTP trace and a comparison of all three algorithms.

### Week 2 entries

## Week 3

**Distributed MVP** · Planned 18 h · Actual time pending

- [ ] 1. Start Redis in Docker and configure the Go client pool.
- [ ] 2. Document the read/write race, key layout, expiry, and time source.
- [ ] 3. Implement and test atomic Lua decisions for each algorithm.
- [ ] 4. Run three gateways against one Redis instance and verify shared quotas.
- [ ] 5. Test clock differences and hot keys. Measure Redis round-trip latency.

**Evidence to save** — Expected and observed admissions for the same workload across three nodes.

### Week 3 entries

## Week 4

**Resilience and local fast path** · Planned 18 h · Actual time pending

- [ ] 1. Add deadlines and simulate slow Redis, unavailable shards, and pool exhaustion.
- [ ] 2. Implement and test circuit breaker transitions and limited recovery probes.
- [ ] 3. Define per-tier failure policies and test local fallback.
- [ ] 4. Implement bounded local leases or batching and measure Redis calls avoided.
- [ ] 5. Add backoff and jitter. Measure recovery and quota overshoot.

**Evidence to save** — For each policy, record traffic admitted, rejected, or timed out during failure and recovery.

### Week 4 entries

## Week 5

**Dynamic control plane** · Planned 18 h · Actual time pending

- [ ] 1. Define and validate rules through the management API.
- [ ] 2. Publish immutable snapshots atomically under concurrent reads.
- [ ] 3. Distribute versions and test stale, invalid, and out-of-order updates.
- [ ] 4. Verify shadow decisions leave enforcement unchanged.
- [ ] 5. Roll back a live change and confirm all gateways converge.

**Evidence to save** — Rule versions and observed decisions on each node before, during, and after rollback.

### Week 5 entries

## Week 6

**Observability and performance** · Planned 18 h · Actual time pending

- [ ] 1. Add Prometheus metrics, structured logs, and a Grafana dashboard.
- [ ] 2. Build the bounded Go load generator and verify cancellation.
- [ ] 3. Compare local, Redis, and hybrid paths under uniform and hot-key traffic.
- [ ] 4. Collect CPU, heap, and mutex profiles.
- [ ] 5. Optimize a measured bottleneck and rerun the same workload.

**Evidence to save** — Link the workload configuration, dashboard, and profiles. Use one row per measured run and include [test conditions](README.md#performance-targets).

| Run / mode | Offered req/s | Achieved req/s | p50 / p95 / p99 (µs) | Errors | Allocations/op |
| --- | ---: | ---: | --- | ---: | ---: |

### Week 6 entries

## Week 7

**Production hardening** · Planned 18 h · Actual time pending

- [ ] 1. Make the multi-node setup reproducible with Docker Compose.
- [ ] 2. Automate unit, race, and integration checks in CI.
- [ ] 3. Run sustained, burst, high-cardinality, and hot-key workloads.
- [ ] 4. Repeat Redis failure and recovery experiments under load.
- [ ] 5. Compare heap and goroutine counts before and after shutdown.

**Evidence to save** — CI results, load duration, resource trends, failures found, and regression tests.

### Week 7 entries

## Week 8

**Portfolio and interview preparation** · Planned 18 h · Actual time pending

- [ ] 1. Verify the quick start and demo from a clean checkout.
- [ ] 2. Document the final architecture, design decisions, and limitations.
- [ ] 3. Publish reproducible performance and failure reports.
- [ ] 4. Write resume bullets supported by the reports.
- [ ] 5. Complete a mock interview and record topics to revisit.

**Evidence to save** — Demo steps, technical write-up, benchmark links, and final resume claims.

### Week 8 entries

## Session template

Copy this block under the current week's entries. Use repository-relative paths and redact secrets or personal details before publishing.

```markdown
#### YYYY-MM-DD — Session topic (time spent)

- **Goal** — What did I set out to do?
- **Steps** — Which commands did I run and which files did I change?
- **Result** — What happened? Include a test result, measurement, or commit link.
- **Decision** — Which alternative did I consider and why did I choose this approach?
- **Learning** — What Go concept, bug, or review comment changed my understanding?
- **Next step** — Where should I resume?
```

At the end of each week, total your hours, summarize what you can demonstrate, answer the study plan's review question, and carry unfinished steps forward.
