// Package cacheaside is a tiny cache-aside (lazy-loading) layer in front of a slow store,
// with a TTL, optional negative caching, and invalidate-on-write.
package cacheaside

import (
	"sync"
	"sync/atomic"
	"time"
)

// SlowDB stands in for a real database: every read costs Delay and is counted.
type SlowDB struct {
	mu    sync.Mutex
	data  map[string]string
	Delay time.Duration
	Reads atomic.Int64
}

func NewSlowDB(delay time.Duration) *SlowDB {
	return &SlowDB{data: map[string]string{}, Delay: delay}
}

// Get returns the value and whether the key exists.
func (d *SlowDB) Get(key string) (string, bool) {
	d.Reads.Add(1)
	time.Sleep(d.Delay)
	d.mu.Lock()
	defer d.mu.Unlock()
	v, ok := d.data[key]
	return v, ok
}

// Set writes straight to the database (no cache involved).
func (d *SlowDB) Set(key, val string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.data[key] = val
}

type entry struct {
	val     string
	found   bool // false = a cached "not in DB" answer (negative cache)
	expires time.Time
}

// Aside is the cache-aside layer. The application talks to Aside; Aside talks to the DB.
type Aside struct {
	DB     *SlowDB
	TTL    time.Duration // how long a found value stays cached
	NegTTL time.Duration // how long a "not found" stays cached; 0 = don't cache misses
	Now    func() time.Time

	mu    sync.Mutex
	cache map[string]entry

	Hits, Misses atomic.Int64
}

func New(db *SlowDB, ttl, negTTL time.Duration) *Aside {
	return &Aside{DB: db, TTL: ttl, NegTTL: negTTL, Now: time.Now, cache: map[string]entry{}}
}

// Get implements cache-aside:
//
//  1. Look in the cache. If there is an entry that has not expired, count a hit and return it
//     (a negative entry returns "", false).
//  2. Otherwise count a miss and read the DB.
//  3. Store the result: found values for TTL; not-found results for NegTTL, but only if NegTTL > 0.
//  4. Return what the DB said.
func (a *Aside) Get(key string) (string, bool) {
	// TODO(you): implement steps 1-4. Hold a.mu only around map access,
	// never while calling a.DB.Get (that would serialise every request behind one slow read).
	return a.DB.Get(key)
}

// Update writes to the DB and then invalidates the cached copy, so the next read reloads it.
func (a *Aside) Update(key, val string) {
	// TODO(you): write to a.DB, then delete key from a.cache.
	// Think: why delete instead of writing the new value into the cache?
	a.DB.Set(key, val)
}

// Size is the number of cached entries, including expired ones not yet overwritten.
func (a *Aside) Size() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.cache)
}
