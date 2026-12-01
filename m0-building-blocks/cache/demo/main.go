// Runs a read-heavy workload against the slow DB, with or without the cache,
// and prints hit rate, DB load and response-time percentiles.
//
//	go run ./m0-building-blocks/cache/demo -ttl 30s
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"time"

	"github.com/ssarangamath/distsys-lab/m0-building-blocks/cache/cacheaside"
	"github.com/ssarangamath/distsys-lab/m0-building-blocks/latency/stats"
)

func main() {
	reads := flag.Int("reads", 5000, "number of reads")
	keys := flag.Uint64("keys", 1000, "number of distinct keys that exist")
	skew := flag.Float64("zipf", 1.2, "popularity skew (>1; higher = a few keys get most reads)")
	missing := flag.Float64("missing", 0, "fraction of reads for keys that don't exist (0-1)")
	ghosts := flag.Int("ghosts", 1_000_000, "how many distinct non-existent keys those reads spread over")
	ttl := flag.Duration("ttl", 30*time.Second, "cache TTL for found values (0 = no cache)")
	neg := flag.Duration("neg", 0, "TTL for cached 'not found' results (0 = off)")
	dbDelay := flag.Duration("db", 5*time.Millisecond, "DB read latency")
	writeEvery := flag.Int("write-every", 0, "every N reads, write a new value directly to the DB (no invalidation)")
	flag.Parse()

	db := cacheaside.NewSlowDB(*dbDelay)
	for i := uint64(0); i < *keys; i++ {
		db.Set(fmt.Sprint("k", i), "v0")
	}
	a := cacheaside.New(db, *ttl, *neg)
	r := rand.New(rand.NewSource(1))
	z := rand.NewZipf(r, *skew, 1, *keys-1)

	var lat []time.Duration
	stale := 0
	version := map[string]int{}
	for i := 0; i < *reads; i++ {
		key := fmt.Sprint("k", z.Uint64())
		if r.Float64() < *missing {
			key = fmt.Sprint("ghost", r.Intn(*ghosts))
		}
		if *writeEvery > 0 && i%*writeEvery == 0 {
			version[key]++
			db.Set(key, fmt.Sprint("v", version[key]))
		}
		start := time.Now()
		var v string
		var ok bool
		if *ttl == 0 {
			v, ok = db.Get(key)
		} else {
			v, ok = a.Get(key)
		}
		lat = append(lat, time.Since(start))
		if ok && v != fmt.Sprint("v", version[key]) {
			stale++
		}
	}

	s := stats.Summarise(lat)
	h, m := a.Hits.Load(), a.Misses.Load()
	rate := 0.0
	if h+m > 0 {
		rate = float64(h) / float64(h+m) * 100
	}
	fmt.Printf("reads %d · DB reads %d · cache hit rate %.1f%% · cached entries %d\n", *reads, db.Reads.Load(), rate, a.Size())
	fmt.Printf("p50 %v · p99 %v · mean %v · stale reads %d\n", s.P50, s.P99, s.Mean.Round(time.Microsecond), stale)
}
