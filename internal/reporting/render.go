package reporting

import (
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"html/template"
	"kubecheck/internal/benchmark"
	"kubecheck/internal/database"
	"kubecheck/internal/guard"
	"kubecheck/internal/scoring"
	"strings"
)

//go:embed dashboard.html
var layout string

func Generate(data string) {
	audit := benchmark.Audit(data)
	ids := benchmark.IDs
	rows, e := csv.NewReader(strings.NewReader(data)).ReadAll()
	guard.Check(e)
	scores := scoring.Compute(rows, ids)
	database.Refresh(rows)
	guard.Save("reports/RESULTS.md", audit)
	b, e := json.MarshalIndent(scores, "", "  ")
	guard.Check(e)
	guard.Save("reports/scores.json", string(b))
	var page strings.Builder
	guard.Check(template.Must(template.New("board").Parse(layout)).Execute(&page, struct {
		IDs    []string
		Scores []scoring.Score
		Probes []probe
	}{ids, scores, observations()}))
	guard.Save("reports/dashboard.html", page.String())
}
