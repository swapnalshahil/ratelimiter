# Distributed Rate Limiter & Traffic Control Plane

**Study plan** · [Weekly work log](WORK_LOG.md) · [Start Day 1](#day-1)

RateForge is the working name for a Go gateway that enforces per-tenant, per-route, and per-API-key quotas across multiple nodes. The aim is to keep the common request path under one millisecond and define how each tenant's traffic behaves when Redis slows down or becomes unavailable.

This is a learning roadmap. The [work log](WORK_LOG.md) tracks implementation, test results, and decisions as they happen.

## Schedule

Budget **18 hours per week** for **6–8 weeks** (108–144 hours). Aim for a distributed MVP by the end of Week 3. Weeks 7 and 8 provide time for hardening and portfolio work. Move ahead when the milestone works and you can explain its trade-offs.

| Week | Focus | Evidence to collect |
| --- | --- | --- |
| [1](WORK_LOG.md#week-1) | In-memory engine | Deterministic tests, race checks, baseline benchmark |
| [2](WORK_LOG.md#week-2) | Algorithms and HTTP | Request traces showing quota enforcement |
| [3](WORK_LOG.md#week-3) | Distributed MVP | Three gateways enforcing one shared quota |
| [4](WORK_LOG.md#week-4) | Resilience | Outage and recovery results by policy |
| [5](WORK_LOG.md#week-5) | Control plane | Live rule update and rollback across nodes |
| [6](WORK_LOG.md#week-6) | Observability and performance | Dashboard, profiles, reproducible latency results |
| [7](WORK_LOG.md#week-7) | Production hardening | Automated checks and sustained load results |
| [8](WORK_LOG.md#week-8) | Portfolio and interviews | Demo, design decisions, measured resume claims |

## How to work through each feature

You write the Go code. Use mentoring sessions for design discussions, hints, reviews, debugging, and interview practice.

1. State the requirement and describe a case that could break it.
2. Sketch the algorithm and compare alternatives. Decide what must always be true.
3. Learn the Go concepts needed for the next small change.
4. Implement the change yourself and explain it during review.
5. Revise the code, test edge cases, and benchmark performance-sensitive paths.
6. Answer an interview question about the trade-offs.
7. Record the steps, evidence, and next task in the work log. Commit a coherent change.

## Target architecture

```text
                     Control plane
               HTTP rule management API
            Versioned configuration snapshots
              /            |             \
             v             v              v
         Gateway A     Gateway B      Gateway C
         local state   local state    local state
         limiter       limiter        limiter
         breaker       breaker        breaker
              \            |             /
               +-----------+------------+
                           |
                         Redis
              Shared state and atomic Lua

   Gateways expose metrics to Prometheus and Grafana.
   Use pprof during controlled profiling runs.
```

The **data plane** identifies the caller and route, reads the current rules, and decides whether to forward each request. The **control plane** validates, versions, and distributes rules. Gateways should keep serving with their last valid snapshot during a control-plane interruption.

Compare three approaches using the same traffic patterns.

| Mode | Where decisions happen | Main trade-off to investigate |
| --- | --- | --- |
| Local | Each gateway owns its counters | Low latency, but independent quotas can multiply across nodes |
| Strict shared | Redis atomically evaluates shared state | Coordination costs a network round trip and depends on store availability |
| Hybrid | Gateways spend tokens reserved from Redis | Fewer round trips, but unused reservations can strand capacity |

Keep an approximate outage fallback distinct from normal token leasing. Document whether each policy can exceed a global limit, by how much, and under which assumptions. Decide how overlapping tenant, route, and key quotas should be charged if one rejects a request.

## Technology choices

| Concern | Starting point |
| --- | --- |
| Data plane and HTTP tests | Go, `net/http`, `httptest` |
| State and atomic operations | Redis, `go-redis`, Lua |
| Control plane | HTTP first, evaluate gRPC and Protocol Buffers if a second transport is useful |
| Configuration reads | Immutable snapshots with `atomic.Pointer[T]` or `atomic.Value` |
| Observability | Prometheus, Grafana, `log/slog`, `pprof` |
| Verification | `testing`, race detector, benchmarks, custom Go load generator |
| Reproducible environment | Docker Compose and GitHub Actions |

Start with the standard library where practical. Introduce dependencies when you can describe the problem they solve.

## Weekly curriculum

### Week 1 — In-memory Token Bucket

**Goal** — Build a reusable, concurrency-safe limiter for multiple clients.

1. Verify the environment, choose the module path, and initialize Git and the Go module.
2. Define bucket capacity, refill rate, initial balance, and request cost. Work through a refill by hand.
3. Implement a single bucket using elapsed time. Make time controllable in tests.
4. Test the initial burst, exhaustion, fractional refill, idle periods, and capacity cap without sleeping.
5. Protect the refill, check, and debit as one operation. Test simultaneous requests.
6. Add a map of client buckets. Separate map safety from synchronization of each bucket.
7. Expire inactive entries and bound the number of entries. Consider what happens if eviction resets a depleted bucket.
8. Run unit tests, race detection, and serial and parallel benchmarks.

**Go practice** — Packages, structs, methods, pointer and value receivers, maps, slices, interfaces, `time.Time`, `time.Duration`, goroutines, `sync.Mutex`, and `testing`.

**Review question** — Why can a synchronized map still permit too many requests?

### Week 2 — Algorithms and HTTP gateway

**Goal** — Enforce quotas on a single running gateway.

1. Implement Sliding Window Log and Sliding Window Counter. Compare memory use and accuracy at window boundaries.
2. Extract a small interface based on how the algorithms are used. Define a decision result with retry information.
3. Build an HTTP server and middleware. Inject the limiter into the handler.
4. Resolve tenant, route, and API-key identities. Define precedence and charging rules for overlapping limits.
5. Return HTTP 429 when limited. Test retry and rate-limit headers, identity isolation, and allowed requests.
6. Propagate cancellation, handle errors, and shut down gracefully on signals.

**Go practice** — Interface composition, dependency injection, handlers, middleware, `context.Context`, explicit errors, signals, and `httptest`.

**Review question** — Which algorithm would you choose for a strict rolling-minute requirement, and what does it cost?

### Week 3 — Distributed MVP

**Goal** — Enforce a shared quota across three gateway instances.

1. Run Redis with Docker and connect through a pooled Go client.
2. Trace a race in separate read, check, and write operations. Define Redis keys, state, and expiry.
3. Implement atomic Lua decisions for Token Bucket, Sliding Window Log, and Sliding Window Counter.
4. Choose a time source and test clock differences between gateways.
5. Exercise multiple gateways concurrently against one shared quota. Verify admitted traffic against the algorithm's expected allowance, including refills.
6. Measure Redis round-trip time and investigate contention on a single busy key.

**Engineering practice** — Atomicity, consistency, Redis data structures, server-side scripting, connection pooling, network latency, clock skew, and hot keys.

**Review question** — What can the gateway infer if Redis executes a script but the response times out?

### Week 4 — Resilience and the local fast path

**Goal** — Bound delays and make failure behavior predictable.

1. Set operation deadlines and test slow Redis calls, pool exhaustion, and unavailable shards.
2. Implement a circuit breaker with closed, open, and half-open states. Limit recovery probes.
3. Define fail-open, fail-closed, and approximate local fallback policies by tenant or tier.
4. Implement local fallback counters or buckets. Measure possible excess admissions across nodes.
5. Add a healthy local fast path using token leasing or batching. Bound cache size and lifetime.
6. Recover with backoff and jitter. Simulate outages and recovery under concurrent traffic.

**Engineering practice** — State machines, fault tolerance, backpressure, cascading timeouts, cache invalidation, consistency versus availability, and thundering herd prevention.

**Review question** — What happens to leased tokens when a gateway crashes or a rule changes?

### Week 5 — Dynamic control plane

**Goal** — Update policies across running gateways without restarting them.

1. Model quotas, bursts, failure policies, and dry-run rules. Validate changes through a rule management API.
2. Build immutable snapshots and publish them atomically. Keep nested maps immutable after publication.
3. Version and distribute snapshots. Test stale, invalid, and out-of-order updates.
4. Add shadow mode that records hypothetical rejections without blocking requests or consuming the enforced quota.
5. Demonstrate rollback and verify node convergence. Decide whether gRPC adds value.

**Go practice** — Atomic pointers and values, synchronization, immutable data, background goroutine lifecycles, and optional Protocol Buffers.

**Review question** — Does an atomic pointer swap guarantee all nodes change policy simultaneously?

### Week 6 — Observability and performance

**Goal** — Explain latency and resource use with reproducible measurements.

1. Count allowed, rejected, shadow, and fallback decisions. Record Redis round-trip histograms, breaker transitions, and active goroutines.
2. Keep metric labels bounded. Avoid raw API keys and per-client labels. Add structured logs and a Grafana dashboard.
3. Build a Go load generator with bounded workers, cancellation, and latency percentiles. Record offered and achieved request rates.
4. Compare local, strict, and hybrid paths under uniform traffic and concentrated hot-key traffic.
5. Capture CPU, heap, and mutex profiles. Optimize one measured bottleneck at a time and repeat the workload.

**Go practice** — Worker pools, cancellation propagation, profiling, mutex contention, allocations, and benchmark interpretation.

**Review question** — How could high throughput hide poor p99 latency?

### Week 7 — Production hardening

**Goal** — Make correctness and failure experiments repeatable.

1. Package the multi-node setup with Docker Compose. Automate unit, race, and integration checks in GitHub Actions.
2. Run sustained traffic, burst traffic, high identity churn, and a single viral tenant or key.
3. Inject Redis delays and failures. Check pool exhaustion, fallback behavior, and recovery load.
4. Compare heap and goroutine counts before, during, and after traffic. Verify shutdown and cancellation.

**Review question** — How would you distinguish a leak from retained capacity after a burst?

### Week 8 — Portfolio and interview preparation

**Goal** — Make the system easy to run, evaluate, and discuss.

1. Write a quick start and a demo covering a shared quota, a live update, and a Redis outage.
2. Update the architecture diagram and write Architecture Decision Records (ADRs) for major trade-offs.
3. Publish benchmark conditions, results, limitations, and failure observations.
4. Draft resume bullets backed by measured results. Practice a mock system design interview and explain one rejected design.

**Review question** — Which guarantee would you change first if the traffic volume increased tenfold?

## Performance targets

These are initial hypotheses. Record actual measurements separately in the work log.

| Metric | Initial target |
| --- | --- |
| Local decision p99 | Under 100 µs |
| Hybrid decision p99 | Under 1 ms |
| Local throughput | At least 100,000 decisions/s |
| Concurrent client identities | 100,000 |
| Hot-path allocations | 0–1 allocations/op |
| Configuration updates | No gateway restart |
| Data races and goroutine leaks | None detected in the tested workloads |
| Memory | Bounded by configured limits |
| Strict-mode overshoot | Zero under documented healthy-store assumptions |

Record hardware, Go and Redis versions, node count, network placement, algorithm, quota, workload, concurrency, duration, and cache hit rate where relevant. Report decision latency separately from end-to-end HTTP latency. Include p50, p95, p99, throughput, errors, and allocations where applicable. For strict-mode tests, define the allowed burst and refill or rolling window before calculating overshoot.

## Go reference for a C++ and JavaScript developer

| Familiar concept | Go starting point |
| --- | --- |
| Classes | Structs with methods |
| Constructors | Ordinary functions, often named `New…` |
| Virtual dispatch | Implicitly satisfied interfaces |
| `std::unordered_map` | `map` |
| `std::vector` | Slices backed by arrays |
| `std::mutex` | `sync.Mutex` |
| `std::thread` | Goroutines scheduled by the Go runtime |
| RAII cleanup | Often `defer` at function scope |
| Exceptions | Explicit error returns for ordinary failures |
| Manual memory management and smart pointers | Garbage collection, with explicit resource cleanup |
| Dependency metadata in `package.json` | Module path and dependency requirements in `go.mod` |

## Day 1

Allow **15–20 minutes** for setup. Run these commands from the project directory and record the results in [Week 1](WORK_LOG.md#week-1).

```sh
go version
go env GOPATH GOROOT
git --version
docker --version
docker compose version
pwd
ls -la
```

Docker can wait until Week 3. Before initializing the project, choose a repository name and GitHub username for a module path such as `github.com/<username>/ratelimiter`.

- A **module** groups Go packages that are versioned together. Its root contains `go.mod`.
- A **package** groups Go source files, usually in one directory, compiled together.
- A **workspace** can coordinate multiple local modules through `go.work`. One module is enough to begin.

### First design exercise

Suppose a map stores a request count for each user. All counts reset at the beginning of each minute. The limit is 100 requests per user per minute.

```text
12:00:59.900    100 requests from one user
12:01:00.100    100 requests from the same user
```

1. How many requests can pass across these 200 milliseconds?
2. What problem does this reveal about fixed windows?
3. How would you improve the design?
4. What could go wrong if 100 requests arrive concurrently for the same user?
5. With three independent servers behind a load balancer, how many requests could one user make in a single aligned minute?

Write your reasoning before looking up solutions. Bring the environment results, answers, and preferred module path to the next mentoring session.
