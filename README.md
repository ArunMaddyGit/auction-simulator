# auction-simulator

This project simulates programmatic ad auctions in Go: each run generates impressions with realistic Prebid-style fields (ad unit, media type, geo, floor CPM, etc.), fans them out to many simulated bidders concurrently, applies a per-auction timeout, picks the highest valid bid, and writes per-auction JSON plus aggregate summary and a text report. On-disk writers live in the `output` package (`output/output.go`); generated files are **never** written next to that source tree—they go only under **`results/`**.

## Prerequisites

- Go 1.21 or newer

## How to run

```bash
go run .
```

Or:

```bash
make run
```

Limited CPU and memory example:

```bash
make run-limited
```

## CLI flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-vcpus` | int | `0` | Max logical CPUs (`0` = use all available via `GOMAXPROCS`) |
| `-memory` | int | `512` | Soft heap limit in MB (`debug.SetMemoryLimit`) |
| `-auctions` | int | `40` | Number of concurrent auctions |
| `-bidders` | int | `100` | Simulated bidders in the pool |
| `-timeout` | int | `500` | Per-auction timeout in milliseconds |
| `-output` | string | `.` | Parent directory; all artifacts are written under **`<parent>/results/`** (default: `./results/` from the current working directory) |
| `-seed` | int64 | current time (ns) | RNG seed for items and bidders |
| `-pretty` | bool | `true` | Pretty-print JSON files |

## Resource standardization

Before the simulation, a `ResourceManager` applies limits: it sets `runtime.GOMAXPROCS` to the requested cap (or to `runtime.NumCPU()` when `0` means “all”), and optionally sets a soft memory cap with `debug.SetMemoryLimit` in bytes. That makes runs more comparable across machines. `Restore()` resets `GOMAXPROCS` and clears the memory limit on exit.

## Output layout

All generated files are under **`<output-root>/results/`** (flat inside `results/`). The Go package directory `output/` holds only `output.go` / tests—**not** simulation JSON.

| File | Description |
|------|-------------|
| `results/auction-AUC-XXXX.json` | One JSON file per auction (with default `-output=.` and cwd = repo root) |
| `results/simulation-summary.json` | Aggregated `SimulationSummary` |
| `results/simulation-report.txt` | Human-readable TSV report |

Use `-output /path/to/parent` to write to `/path/to/parent/results/` instead.

## Sample final report (stdout)

```
=== SIMULATION COMPLETE ===
First auction started : 2026-03-28T12:00:00Z
Last auction ended    : 2026-03-28T12:00:02Z
Total wall-clock time : 1234ms
Auctions completed    : 40/40
Total bids placed     : 850
Auctions with no bids : 2
Output written to     : .../results/
vCPUs used            : 8
Memory limit          : 512MB
```

(Exact values depend on your machine, flags, and seed.)

## Test

```bash
go test ./...
```

With the race detector (requires CGO on some platforms):

```bash
make test
```

## Build

```bash
make build
```

## Clean

```bash
make clean
```

Removes the **`results/`** data directory (simulation outputs only), not the `output/` Go package. Also removes the `auction-simulator` binary (`rm`; on Windows use Git Bash or delete manually).
