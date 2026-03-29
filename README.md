# Auction Simulator

- **Go** program that runs many **concurrent auctions** against a **shared pool of bidders**, similar to a real-world bidding environments.
- Optional **CPU and memory caps** so you can standardize runs across machines.
- Each auction uses a **randomly generated item**; with simulated bidders racing to make the highest offer.
- Picks a **winner per auction**, records timing and outcomes, and writes **per-auction JSON** plus a **summary** under `results/`.

## Running process

1. **Configure the run** using CLI flags: number of vCPUs, memory cap (MB), number of bidders, number of auctions, and per-auction timeout. See [CLI flags](#cli-flags) below.
2. **Defaults** if you do not pass flags: **40** auctions run **concurrently**, **100** bidders in the pool, **500 ms** timeout per auction.
3. **Bidding and winner:** each bidder may or may not submit a bid on a given auction (simulated behavior), and slow bids can miss the deadline. The **highest bid received before the auction timeout** wins.
4. **Outputs:** when the run finishes, the program writes a **report per auction** (JSON) and a **simulation-wide summary** (JSON and a text report) under `results/`.
5. **Implementation:** concurrency is handled with **goroutines**, **channels**, and **`sync.WaitGroup`** (and related sync primitives) so many auctions and bidder tasks run safely in parallel.

## How to run

**Prerequisites:** Go **1.21+**

1. **Run the simulator**:

   ```bash
   go run .
   ```

   This uses the [defaults](#running-process) unless you pass [flags](#cli-flags). Output is written under **`./results/`** (see [What gets produced](#what-gets-produced)).

2. **Run with flags**:

   ```bash
   go run . -auctions=20 -bidders=50 -timeout=1000 -vcpus=4 -memory=512
   ```

3. **Other useful commands** (run from the project root):

   | Goal | Command |
   |------|---------|
   | Cap CPU/memory (example) | `go run . -vcpus=2 -memory=256` |
   | Tests | `go test ./...` |
   | Tests + race detector | `go test ./... -v -race` |
   | Build binary | `go build -o auction-simulator .` (Windows may write `auction-simulator.exe`) |
   | Remove `results/` and binary | Unix/macOS: `rm -rf results/ auction-simulator`; PowerShell: `Remove-Item -Recurse -Force results, auction-simulator, auction-simulator.exe -ErrorAction SilentlyContinue` |

4. **To stop before completion:** press **`Ctrl+C`** or send **`SIGTERM`**; the run cancels cleanly.


When the process exits successfully, check the terminal summary (see [Example terminal output](#example-terminal-output)) and the files in `results/`.

## What gets produced

| Location | Contents |
|----------|----------|
| `results/auction-AUC-*.json` | One file per auction: item, bids, winner, whether it timed out, etc. |
| `results/simulation-summary.json` | Totals: how many auctions finished, duration span, resource settings, etc. |
| `results/simulation-report.txt` | Human-readable header + tab-separated table (`AuctionID`, prices, winner, bid count, duration, timed out) |


## CLI flags

| Flag | Default | Meaning |
|------|---------|---------|
| `-vcpus` | `0` | Max logical CPUs (`0` = no limit) |
| `-memory` | `0` | memory limit in MB (`0` = no limit) |
| `-auctions` | `40` | How many auctions run concurrently |
| `-bidders` | `100` | Size of the shared bidder pool |
| `-timeout` | `500` | Per-auction timeout in **milliseconds** |


## Example terminal output

Values depend on your machine and flags; each run uses a new random seed.

```
=== SIMULATION COMPLETE ===
First auction started : 2026-03-28T12:00:00Z
Last auction ended    : 2026-03-28T12:00:02Z
Total wall-clock time : 123ms
Auctions completed    : 40/40
Auctions with no bids : 2
Output written to     : .../results/
vCPUs used            : 8
Memory limit          : off
```

---

*Packages: `auction/`, `bidder/`, `output/`, `config/`, `models/`, `constants/`.*
