package scoring

import (
	"testing"
)

func TestMetrics(t *testing.T) {
	if ratio(1, 2) != "50.0%" || ratio(0, 0) == "0.0%" {
		t.Fatal("ratio")
	}
}

func TestExcludeUnsharedCase(t *testing.T) {
	rows := [][]string{nil}
	for _, p := range []string{"A", "B"} {
		r := make([]string, 13)
		r[0], r[1], r[2] = p, "01", "pending"
		if p == "A" {
			r[2], r[6], r[7], r[10] = "done", "2026-01-01T00:00:00Z", "2026-01-01T00:01:00Z", "hit"
		}
		rows = append(rows, r)
	}
	s := Compute(rows, []string{"01"})[0]
	if s.Done != 1 || s.TP != 0 || s.Precision != "—" {
		t.Fatal(s)
	}
}
