// A tiny HTTP server whose speed you control, so you can watch percentiles move.
//
//	go run ./m0-building-blocks/latency/server -work 50ms -slow-pct 1 -slow 1s -workers 0
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	work := flag.Duration("work", 50*time.Millisecond, "normal time to handle one request")
	slowPct := flag.Float64("slow-pct", 0, "percent of requests that hit a slow path (e.g. a cold DB query)")
	slow := flag.Duration("slow", time.Second, "time taken by the slow path")
	workers := flag.Int("workers", 0, "max requests handled at once (0 = unlimited). Small values create a queue")
	flag.Parse()

	var sem chan struct{}
	if *workers > 0 {
		sem = make(chan struct{}, *workers)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if sem != nil {
			sem <- struct{}{} // wait for a free worker: this is where queueing delay happens
			defer func() { <-sem }()
		}
		d := *work
		if rand.Float64()*100 < *slowPct {
			d = *slow
		}
		time.Sleep(d) // stands in for real work: CPU, DB, network
		fmt.Fprintf(w, "ok %v\n", d)
	})

	log.Printf("listening on %s (work=%v slow-pct=%v slow=%v workers=%d)", *addr, *work, *slowPct, *slow, *workers)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
