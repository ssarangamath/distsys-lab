// An open-loop load generator: it sends requests at a fixed rate whether or not
// earlier ones have finished, as DDIA ch 1 advises. Use -closed to see the wrong way.
//
//	go run ./m0-building-blocks/latency/loadgen -rate 200 -duration 10s
package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/ssarangamath/distsys-lab/m0-building-blocks/latency/stats"
)

func main() {
	url := flag.String("url", "http://localhost:8080/", "target URL")
	rate := flag.Int("rate", 100, "requests per second (open loop)")
	dur := flag.Duration("duration", 10*time.Second, "how long to send load")
	closed := flag.Int("closed", 0, "if > 0, use this many sequential clients instead (closed loop)")
	flag.Parse()

	client := &http.Client{Timeout: 30 * time.Second}
	var mu sync.Mutex
	var samples []time.Duration
	var errs int
	record := func(d time.Duration, err error) {
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs++
			return
		}
		samples = append(samples, d)
	}
	hit := func() {
		start := time.Now()
		resp, err := client.Get(*url)
		if err == nil {
			resp.Body.Close()
		}
		record(time.Since(start), err)
	}

	var wg sync.WaitGroup
	start := time.Now()
	if *closed > 0 {
		// Closed loop: each client waits for its previous response.
		// Queues stay artificially short, so this under-reports the tail.
		for i := 0; i < *closed; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for time.Since(start) < *dur {
					hit()
				}
			}()
		}
	} else {
		tick := time.NewTicker(time.Second / time.Duration(*rate))
		defer tick.Stop()
		for time.Since(start) < *dur {
			<-tick.C
			wg.Add(1)
			go func() { defer wg.Done(); hit() }()
		}
	}
	wg.Wait()
	elapsed := time.Since(start)

	s := stats.Summarise(samples)
	mode := fmt.Sprintf("open loop, %d req/s offered", *rate)
	if *closed > 0 {
		mode = fmt.Sprintf("closed loop, %d clients", *closed)
	}
	fmt.Printf("mode       %s\n", mode)
	fmt.Printf("completed  %d (errors %d) in %v -> throughput %.0f req/s\n", s.Count, errs, elapsed.Round(time.Millisecond), float64(s.Count)/elapsed.Seconds())
	fmt.Printf("mean       %v\n", s.Mean.Round(time.Millisecond))
	fmt.Printf("p50        %v\n", s.P50.Round(time.Millisecond))
	fmt.Printf("p95        %v\n", s.P95.Round(time.Millisecond))
	fmt.Printf("p99        %v\n", s.P99.Round(time.Millisecond))
	fmt.Printf("p99.9      %v\n", s.P999.Round(time.Millisecond))
}
