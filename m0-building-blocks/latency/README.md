# M0 · Latency vs throughput (POC)

Goal: see with your own numbers why averages lie and where a server's "knee" is.
Topic page: https://ssarangamath.github.io/distsys-lab/topics/m0-latency.html

```
latency/
  stats/     Percentile() is yours to write; tests tell you when it's right
  server/    HTTP server with a knob for slow requests and a worker limit
  loadgen/   open-loop load generator (and a -closed mode to show the wrong way)
```

## Build (Saturday, ~2–3 h)

1. **Make the tests pass.** Implement `Percentile` in `stats/stats.go` (nearest-rank).
   ```
   go test ./m0-building-blocks/latency/...
   ```
2. **Start the server** (terminal 1):
   ```
   go run ./m0-building-blocks/latency/server -work 50ms
   ```
3. **Measure** (terminal 2), raising the rate each run: 50, 100, 200, 400, 800 req/s.
   ```
   go run ./m0-building-blocks/latency/loadgen -rate 100 -duration 10s
   ```
4. **Record** rate offered, throughput achieved, mean, p50, p99 in a table in `notes/m0-latency.md`.

## Break (Sunday, ~2 h)

| Experiment | Command | What to look for |
| --- | --- | --- |
| A slow path 1% of the time | server `-slow-pct 1 -slow 1s` | Mean barely moves; p99 jumps to ~1 s |
| Limited workers (queueing) | server `-workers 4`, loadgen `-rate 100` | Requests wait for a worker: p99 grows far beyond the 50 ms of work (head-of-line blocking) |
| Find the knee | `-workers 4`, rates 20 → 120 | Throughput flattens near 80 req/s (4 workers ÷ 50 ms) while p99 climbs |
| The wrong way to load-test | loadgen `-closed 4` vs `-rate 100` | Closed loop reports a much rosier p99: it waits for responses, so queues never build (DDIA ch 1) |

Write down what surprised you. That paragraph is the seed of your blog post.

## References
- DDIA 1st ed., ch 1, "Describing Performance" (pp. 13–16)
- Dean & Barroso, "The Tail at Scale", CACM 2013
- System Design Primer, "Latency vs throughput" and the latency-numbers appendix
- Alex Xu, System Design Interview, "Back-of-the-envelope Estimation"
