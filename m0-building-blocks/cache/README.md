# M0 · Cache-aside with TTL (POC)

Topic page: https://ssarangamath.github.io/distsys-lab/topics/m0-cache.html

```
cache/
  cacheaside/   Get() and Update() are yours to write; tests tell you when they're right
  demo/         read-heavy workload with knobs for TTL, missing keys, negative caching, writes
```

## Build
```
go test ./m0-building-blocks/cache/...
go run ./m0-building-blocks/cache/demo -ttl 0      # no cache: baseline
go run ./m0-building-blocks/cache/demo -ttl 30s    # with cache
```
Record DB reads, hit rate, p50 and p99 in `notes/m0-cache.md`. Percentiles use your `latency/stats` package.

## Break
| Experiment | Flags | Look for |
| --- | --- | --- |
| TTL sweep | `-ttl 50ms`, `1s`, `30s` | Hit rate falls as hot keys expire more often |
| Writes behind the cache | `-write-every 20` | Stale reads until TTL; fix by writing through `Update` |
| Unique missing keys | `-missing 0.3`, then `-neg 10s` | Negative caching doesn't help and bloats the cache (Swiggy's problem) |
| Repeating missing keys | `-missing 0.3 -ghosts 50 -neg 10s` | Negative caching now cuts DB reads sharply |
| p99 vs hit rate | compare runs | p50 drops to µs; p99 stays at a DB read until misses < 1% |
| Stretch: stampede | 500 goroutines on one hot key after expiry | Count DB reads, fix with `singleflight` |

## References
- System Design Primer, "Cache"
- Swiggy Bytes, "Segmentation at Swiggy, part 3"
- DDIA 1st ed., ch 1 (pp. 4, 11–13)
- Preview for M11: Nishtala et al., "Scaling Memcache at Facebook" (NSDI 2013)
