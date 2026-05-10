# kite-mcp-clockport

[![Go Reference](https://pkg.go.dev/badge/github.com/algo2go/kite-mcp-clockport.svg)](https://pkg.go.dev/github.com/algo2go/kite-mcp-clockport)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Clock + Ticker port interfaces for the algo2go ecosystem. Pure stdlib
leaf hosting the time-source abstraction with `RealClock` zero-value
default. Production code that needs to be testable without wall-clock
waits imports this module; in-memory test fakes (`FakeClock`,
`fakeTicker`, `NewFakeClock`) live in
[`Sundeepg98/kite-mcp-server`'s testutil package](https://github.com/Sundeepg98/kite-mcp-server/tree/master/testutil)
because they are genuinely test-only.

## Why a separate module?

The original port + RealClock + FakeClock all lived in
`testutil/clock.go` — but production reverse-deps (e.g.,
kc/fill_watcher.go) had to import `testutil` just to reach the port,
inverting the typical "test helpers, never imported by production"
naming. This module separates the production-clean port from the
test-only fakes:

- **Centralizes** the Clock + Ticker contract for any algo2go consumer
  needing a testable time abstraction
- **Eliminates** the "production imports testutil" misnomer in
  consumer codebases
- **Keeps** the test fakes adjacent to consumer tests (testutil) where
  Go conventions expect them

## Stability promise

**v0.x — unstable.** Pin `v0.1.0` deliberately.

## Install

```bash
go get github.com/algo2go/kite-mcp-clockport@v0.1.0
```

## Public API

```go
type Clock interface {
    Now() time.Time
    NewTicker(d time.Duration) Ticker
}

type Ticker interface {
    C() <-chan time.Time
    Stop()
}

type RealClock struct{}    // zero-value default; production
```

`RealClock{}` returns `time.Now()` and wraps `time.NewTicker`. In tests,
swap it for any structurally-compatible fake — e.g.,
`testutil.NewFakeClock(t)` from
[Sundeepg98/kite-mcp-server's testutil package](https://github.com/Sundeepg98/kite-mcp-server/tree/master/testutil).

## What this port does NOT help with

- Sleeps waiting for external I/O (TCP bind, HTTP server readiness,
  SQLite worker drain). A fake clock cannot speed up the OS bind;
  those sleeps belong to integration-test scope.
- Time-based business rules in the domain layer (order expiry,
  market-hours gates). Those should wrap their own domain-level
  abstractions if they need fake-clock coverage.

## Dependencies

- **NONE** at runtime (pure stdlib `sync` + `time`)
- `github.com/stretchr/testify` v1.10.0 (test-only)

Joins `kite-mcp-sectors` and `kite-mcp-isttz` as the third zero-deps
algo2go module.

## Reference consumer

[`Sundeepg98/kite-mcp-server`](https://github.com/Sundeepg98/kite-mcp-server)
— consumed in `kc/fill_watcher.go` (production: real-flow bridge for
`domain.OrderFilledEvent` polling) and `app/ratelimit_cleanup_test.go`
(test adapter for rate-limiter cleanup goroutine driving). The matching
`testutil.FakeClock` lives at
`Sundeepg98/kite-mcp-server/testutil/clock.go` and structurally
satisfies `clockport.Clock` via Go duck typing.

## License

MIT — see [LICENSE](LICENSE).

## Authors

Original port design: [Sundeepg98](https://github.com/Sundeepg98)
(Zerodha Tech), originally located in `testutil/clock.go`. Multi-module
promotion (2026-05-10): algo2go contributors.

## Path A inauguration arc

This is the **28th algo2go module**. The Path A.1-A.26 arc closed at
27 modules with kc/sectors A.26 (the final extractable kc/* module).
Path A.27 extends the arc by 1 to address the testutil-misnaming
problem properly: the production port is now external, separate from
the test fakes.

The matching halt findings (which led to this module) are documented
in `.research/testutil-clock-port-split-design.md` in the reference
consumer's repo (commit fa6c70a in Sundeepg98/kite-mcp-server).
