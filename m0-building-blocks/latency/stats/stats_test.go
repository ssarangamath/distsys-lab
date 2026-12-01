package stats

import (
	"testing"
	"time"
)

func ms(vals ...int) []time.Duration {
	out := make([]time.Duration, len(vals))
	for i, v := range vals {
		out[i] = time.Duration(v) * time.Millisecond
	}
	return out
}

func TestPercentileNearestRank(t *testing.T) {
	s := ms(100, 10, 90, 20, 80, 30, 70, 40, 60, 50) // unsorted on purpose
	cases := []struct {
		p    float64
		want time.Duration
	}{
		{50, 50 * time.Millisecond},
		{90, 90 * time.Millisecond},
		{99, 100 * time.Millisecond},
		{10, 10 * time.Millisecond},
		{100, 100 * time.Millisecond},
	}
	for _, c := range cases {
		if got := Percentile(s, c.p); got != c.want {
			t.Errorf("Percentile(p%v) = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestPercentileDoesNotMutateInput(t *testing.T) {
	s := ms(3, 1, 2)
	Percentile(s, 50)
	if s[0] != 3*time.Millisecond || s[1] != 1*time.Millisecond {
		t.Fatalf("input slice was modified: %v", s)
	}
}

func TestPercentileEmpty(t *testing.T) {
	if got := Percentile(nil, 99); got != 0 {
		t.Fatalf("empty input: got %v, want 0", got)
	}
}

// The lesson of the module, as a test: one slow request in a hundred
// barely moves the mean but owns the p99.
func TestTailHidesInTheMean(t *testing.T) {
	var s []time.Duration
	for i := 0; i < 99; i++ {
		s = append(s, 50*time.Millisecond)
	}
	s = append(s, 2*time.Second)
	if m := Mean(s); m > 80*time.Millisecond {
		t.Fatalf("mean should look healthy, got %v", m)
	}
	if p := Percentile(s, 99.5); p != 2*time.Second {
		t.Fatalf("p99.5 should expose the slow request, got %v", p)
	}
}
