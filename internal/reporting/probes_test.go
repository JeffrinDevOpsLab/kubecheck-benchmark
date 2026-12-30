package reporting

import (
	"kubecheck/internal/guard"
	"os"
	"strings"
	"testing"
)

func TestProbeEvidence(t *testing.T) {
	old, _ := os.Getwd()
	guard.Check(os.Chdir(t.TempDir()))
	defer os.Chdir(old)
	guard.Check(os.Mkdir("evidence", 0755))
	guard.Save("evidence/K1.log", "2026-01-01T00:00:00Z\nK1\nDIRECT_OK\n"+strings.Repeat("wget: bad address\nROUTE_FAILED\n", 3))
	guard.Save("evidence/K2.log", "2026-01-01T00:00:00Z\nK2\nDIRECT_OK\nROUTE_OK\n")
	got := observations()
	if got[0].Available || got[1].Result != "3 DNS failures" || got[2].Result != "Incomplete log" {
		t.Fatal(got)
	}
}
