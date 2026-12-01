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
    "what": "Throughput is how many requests you finish per second. Response time is how long one request takes, as the client sees it. Push throughput near a server's limit and the slowest responses shoot up.",
    "topic": "topics/m0-latency.html",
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
    "build": "Write Percentile() in Go, load-test a 50 ms server with your open-loop generator, and find its knee",
    "watch": "Averages hide the tail. Always ask for percentiles, and measure under realistic load.",
    "deeper": "System Design Primer: Latency vs throughput · DDIA ch 1 (percentiles)",
    "source": {
      "label": "DDIA ch 1, \"Describing Performance\" (pp. 13–16)"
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
      "text": "Swiggy cached DynamoDB reads in DAX. Most customer-plus-restaurant lookups found nothing, and caching those empty answers filled the cache and pushed its CPU to about 80%. Fixing the access pattern halved p99.",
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
    "build": "Write Get() and Update() in Go, then measure hit rate, DB load and p99 with and without the cache",
    "watch": "Pick TTLs per access pattern, delete (don't set) on writes, and be careful caching \"not found\": it can flood the cache.",
    "deeper": "System Design Primer: Cache · DDIA ch 1 · Memcache at Facebook (M11) · your RedisCustom repo",
    "source": {
      "label": "Swiggy Bytes, Segmentation at Swiggy part 3",
      "url": "https://bytes.swiggy.com/segmentation-at-swiggy-part-3-final-part-b740f7a3697d"
    },
    "topic": "topics/m0-cache.html"
  }
];
