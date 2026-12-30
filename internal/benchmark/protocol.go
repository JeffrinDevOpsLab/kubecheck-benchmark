package benchmark

import (
	"kubecheck/internal/guard"
	"os"
	"strings"
	"time"
)

// CheckReview verifies the code-only experiment's timing and exact input revisions.
func CheckReview(id, base, head, opened, submitted string) {
	start, err := time.Parse(time.RFC3339, opened)
	guard.Check(err)
	end, err := time.Parse(time.RFC3339, submitted)
	guard.Check(err)
	guard.Require(!end.Before(start) && end.Sub(start) <= 24*time.Hour, "outside the 24-hour review window for "+id)
	raw, err := os.ReadFile("reports/pins.txt")
	guard.Check(err)
	refs := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		guard.Require(len(fields) == 2 && refs[fields[1]] == "", "invalid or duplicate revision pin")
		refs[fields[1]] = fields[0]
	}
	prefix := "refs/heads/pilot/"
	if strings.HasPrefix(id, "K") {
		prefix = "refs/heads/infra/"
	}
	guard.Require(base != "" && head != "" && base == refs[prefix+"base"] && head == refs[prefix+id], "revision differs from reports/pins.txt for "+id)
}
