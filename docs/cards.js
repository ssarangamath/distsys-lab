// Concept Atlas card data. One block per module; add new modules at the end.
// Every "seen" example is either kind:"everyday" (a pattern anyone has seen, no company claim)
// or kind:"documented" with a link to the company's own engineering post or paper.
window.MODULES = [
  { id: "M0", name: "Scale basics", phase: "0 · Scale basics" },
  { id: "M1", name: "Storage engines", phase: "1 · One machine" },
  { id: "M2", name: "Transactions", phase: "1 · One machine" },
  { id: "M3", name: "Replication", phase: "2 · Many copies" },
  { id: "M4", name: "Partitioning", phase: "2 · Many copies" },
  { id: "M5", name: "Leaderless KV", phase: "2 · Many copies" },
  { id: "M6", name: "Time + order", phase: "3 · When things fail" },
  { id: "M7", name: "Raft", phase: "3 · When things fail" },
  { id: "M8", name: "Coordination + 2PC", phase: "3 · When things fail" },
  { id: "M9", name: "Logs + events", phase: "4 · Data in motion" },
  { id: "M10", name: "Stream + batch", phase: "4 · Data in motion" },
  { id: "M11", name: "Caches at scale", phase: "4 · Data in motion" },
  { id: "M12", name: "Orchestration", phase: "5 · Production" },
  { id: "M13", name: "Observability", phase: "5 · Production" },
  { id: "M14", name: "Edge + security", phase: "5 · Production" }
];

window.CARDS = [
  {
    "id": "m0-latency",
    "mod": "M0",
    "title": "Latency vs throughput",
    "what": "Latency is how long one request takes. Throughput is how many requests you finish per second. Improving one can hurt the other.",
    "seen": {
      "kind": "everyday",
      "text": "An app feels fast for you, yet support hears it is \"slow for some users\". The average is fine; the slowest 1% (p99) is not."
    },
    "flow": [
      "1,000 requests",
      "990 take 50 ms",
      "10 take 2 s",
      "Average looks fine",
      "p99 shows the pain"
    ],
    "runs": "Every API's SLO: p50, p95, p99 latency plus requests per second",
    "build": "Load-test a tiny Go server with k6 or hey; plot p50 vs p99 as you raise concurrency",
    "watch": "Averages hide the tail. Always ask for percentiles, and measure under realistic load.",
    "deeper": "System Design Primer: Latency vs throughput · DDIA ch 1 (percentiles)",
    "source": {
      "label": "DDIA ch 1, \"Describing performance\""
    }
  },
  {
    "id": "m0-cache",
    "mod": "M0",
    "title": "Cache-aside with TTL",
    "what": "Check a fast in-memory store first; on a miss, read the database and keep a copy for a set time (TTL).",
    "seen": {
      "kind": "documented",
      "who": "Swiggy",
      "text": "Swiggy's segmentation service cached reads in front of DynamoDB. A long TTL kept the hit rate near 99%, but caused heavy evictions; they had to retune TTL and cluster size.",
      "url": "https://bytes.swiggy.com/segmentation-at-swiggy-part-3-final-part-b740f7a3697d"
    },
    "flow": [
      "Request",
      "Cache hit? return",
      "Miss: read DB",
      "Store with TTL",
      "Return"
    ],
    "runs": "Redis, Memcached, DynamoDB DAX",
    "build": "Add Redis cache-aside to your M0 app; graph hit rate as you change TTL",
    "watch": "TTL is a trade-off: longer means faster but staler data and more memory pressure.",
    "deeper": "System Design Primer: Cache · your RedisCustom repo",
    "source": {
      "label": "Swiggy Bytes, Segmentation at Swiggy part 3",
      "url": "https://bytes.swiggy.com/segmentation-at-swiggy-part-3-final-part-b740f7a3697d"
    }
  }
];
