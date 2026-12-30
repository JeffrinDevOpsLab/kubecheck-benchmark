package collector

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"kubecheck/internal/benchmark"
	"kubecheck/internal/guard"
)

// reviewTransport keeps this test offline, including when credentials are configured.
type reviewTransport func(*http.Request) (*http.Response, error)

func (f reviewTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOfflineCollection(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	old, _ := os.Getwd()
	guard.Check(os.Chdir(t.TempDir()))
	defer os.Chdir(old)
	guard.Check(os.Mkdir("reports", 0755))
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	guard.Save("reports/pins.txt", base+" refs/heads/pilot/base\n"+head+" refs/heads/pilot/01\n")
	guard.Save("reports/runs.csv", benchmark.Template([]string{"Demo", "Other"}))
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = reviewTransport(func(r *http.Request) (*http.Response, error) {
		var payload string
		switch r.URL.Path {
		case "/repos/lab/sample/pulls/1":
			payload = fmt.Sprintf(`{"base":{"sha":"%s"},"head":{"sha":"%s"},"created_at":"2026-01-01T00:00:00Z"}`, base, head)
		case "/repos/lab/sample/pulls/1/reviews":
			payload = fmt.Sprintf(`[{"id":2,"user":{"login":"demo"},"commit_id":"%s","submitted_at":"2026-01-01T00:05:00Z","html_url":"https://github.com/lab/sample/pull/1#review-2"}]`, head)
		case "/repos/lab/sample/pulls/1/reviews/2/comments":
			payload = `[{"body":"example inline comment"}]`
		default:
			t.Fatalf("unexpected request %v", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})
	Collect("Demo", "01", "https://github.com/lab/sample/pull/1", "demo", "test")
	b, err := os.ReadFile("reports/runs.csv")
	guard.Check(err)
	rows, err := csv.NewReader(strings.NewReader(string(b))).ReadAll()
	guard.Check(err)
	if rows[1][2] != "pending" || rows[1][10] != "" || !strings.Contains(benchmark.Audit(string(b)), "0/24") {
		t.Fatal("automatic score assigned")
	}
	raw, err := os.ReadFile(rows[1][9])
	guard.Check(err)
	if !strings.Contains(string(raw), "example inline comment") {
		t.Fatal("missing evidence")
	}
}
