package reporting

import (
	"kubecheck/internal/benchmark"
	"kubecheck/internal/guard"
	"os"
	"strings"
	"testing"
)

func TestGraded(t *testing.T) {
	d := t.TempDir()
	old, _ := os.Getwd()
	guard.Check(os.Chdir(d))
	defer os.Chdir(old)
	guard.Check(os.Mkdir("reports", 0755))
	guard.Save("reports/pins.txt", strings.Repeat("a", 40)+" refs/heads/pilot/base\n"+strings.Repeat("b", 40)+" refs/heads/pilot/01\n")
	guard.Save("review.json", "synthetic test")
	s := benchmark.Template([]string{"A", "B"})
	for _, p := range []string{"A", "B"} {
		s = strings.Replace(s, p+",01,pending"+strings.Repeat(",", 10), p+",01,done,"+strings.Repeat("a", 40)+","+strings.Repeat("b", 40)+",pr,2026-01-01T00:00:00Z,2026-01-01T00:01:00Z,test,review.json,hit,test,source", 1)
	}
	if !strings.Contains(benchmark.Audit(s), "2/24") {
		t.Fatal("graded coverage")
	}
	Generate(s)
	b, e := os.ReadFile("reports/scores.json")
	if e != nil || !strings.Contains(string(b), "100.0%") {
		t.Fatal("score")
	}
}
