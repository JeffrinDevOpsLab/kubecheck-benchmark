package benchmark

import (
	"strings"
	"testing"
)

func TestCoverage(t *testing.T) {
	s := Template([]string{"A", "B"})
	if !strings.Contains(Audit(s), "0/24") {
		t.Fatal("coverage")
	}
}

func TestDuplicate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate accepted")
		}
	}()
	Audit(Template([]string{"A", "A"}))
}
