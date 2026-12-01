package cacheaside

import (
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func setup(ttl, neg time.Duration) (*Aside, *SlowDB, *clock) {
	db := NewSlowDB(0)
	db.Set("dosa", "masala")
	a := New(db, ttl, neg)
	c := &clock{t: time.Unix(0, 0)}
	a.Now = c.now
	return a, db, c
}

func TestSecondReadIsAHit(t *testing.T) {
	a, db, _ := setup(time.Minute, 0)
	a.Get("dosa")
	v, ok := a.Get("dosa")
	if !ok || v != "masala" {
		t.Fatalf("got %q,%v", v, ok)
	}
	if db.Reads.Load() != 1 {
		t.Fatalf("DB read %d times, want 1 (second read should come from cache)", db.Reads.Load())
	}
	if a.Hits.Load() != 1 || a.Misses.Load() != 1 {
		t.Fatalf("hits=%d misses=%d, want 1 and 1", a.Hits.Load(), a.Misses.Load())
	}
}

func TestEntryExpiresAfterTTL(t *testing.T) {
	a, db, c := setup(time.Minute, 0)
	a.Get("dosa")
	c.add(61 * time.Second)
	a.Get("dosa")
	if db.Reads.Load() != 2 {
		t.Fatalf("DB read %d times, want 2 (entry should have expired)", db.Reads.Load())
	}
}

func TestStaleUntilTTLWithoutInvalidation(t *testing.T) {
	a, db, _ := setup(time.Minute, 0)
	a.Get("dosa")
	db.Set("dosa", "rava") // someone writes behind the cache's back
	if v, _ := a.Get("dosa"); v != "masala" {
		t.Fatalf("got %q; cache-aside should still serve the stale value until TTL", v)
	}
}

func TestUpdateInvalidates(t *testing.T) {
	a, _, _ := setup(time.Minute, 0)
	a.Get("dosa")
	a.Update("dosa", "rava")
	if v, _ := a.Get("dosa"); v != "rava" {
		t.Fatalf("got %q after Update, want fresh value", v)
	}
}

func TestMissingKeysWithoutNegativeCacheHitTheDB(t *testing.T) {
	a, db, _ := setup(time.Minute, 0)
	for i := 0; i < 5; i++ {
		a.Get("idli")
	}
	if db.Reads.Load() != 5 {
		t.Fatalf("DB read %d times, want 5 (misses are not cached when NegTTL=0)", db.Reads.Load())
	}
}

func TestNegativeCaching(t *testing.T) {
	a, db, c := setup(time.Minute, 10*time.Second)
	for i := 0; i < 5; i++ {
		if _, ok := a.Get("idli"); ok {
			t.Fatal("idli should not exist")
		}
	}
	if db.Reads.Load() != 1 {
		t.Fatalf("DB read %d times, want 1 (the 'not found' should be cached)", db.Reads.Load())
	}
	c.add(11 * time.Second)
	a.Get("idli")
	if db.Reads.Load() != 2 {
		t.Fatalf("negative entry should expire after NegTTL")
	}
}
