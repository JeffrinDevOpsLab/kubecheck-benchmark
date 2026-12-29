package benchmark

import (
	"kubecheck/internal/guard"
	"os"
	"strings"
	"testing"
)

func TestProtocol(t *testing.T) {
	old, _ := os.Getwd()
	guard.Check(os.Chdir(t.TempDir()))
	defer os.Chdir(old)
	guard.Check(os.Mkdir("reports", 0755))
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	guard.Save("reports/pins.txt", base+" refs/heads/infra/base\n"+head+" refs/heads/infra/K1\n")
	for _, tc := range []struct {
		name, sha, end string
		valid          bool
	}{
		{"boundary", head, "2026-01-02T00:00:00Z", true},
		{"late", head, "2026-01-02T00:00:01Z", false},
		{"before-open", head, "2025-12-31T23:59:59Z", false},
		{"wrong-revision", base, "2026-01-01T01:00:00Z", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				v := recover()
				if v != nil {
					if _, ok := v.(guard.Failure); !ok {
						panic(v)
					}
				}
				if (v == nil) != tc.valid {
					t.Fatalf("unexpected result %v", v)
				}
			}()
			CheckReview("K1", base, tc.sha, "2026-01-01T00:00:00Z", tc.end)
		})
	}
}
