package scoring

import (
	"fmt"
	"kubecheck/internal/guard"
	"time"
)

type Score struct {
	Name                           string
	Cells                          []string
	Done, TP, FP, FN, TN           int
	Precision, Recall, F1, Latency string
}

func ratio(a, b int) string {
	if b == 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(a)/float64(b))
}

func Compute(rows [][]string, ids []string) []Score {
	groups := map[string]map[string][]string{}
	names := []string{}
	completed := map[string]int{}
	for _, r := range rows[1:] {
		if groups[r[0]] == nil {
			groups[r[0]] = map[string][]string{}
			names = append(names, r[0])
		}
		groups[r[0]][r[1]] = r
		if r[2] == "done" {
			if r[10] != "conditional" && r[10] != "unsupported" {
				completed[r[1]]++
			}
		}
	}
	scores := []Score{}
	for _, p := range names {
		s := Score{Name: p, Latency: "—"}
		var elapsed time.Duration
		for _, id := range ids {
			r := groups[p][id]
			g := r[2]
			if g == "done" {
				g = r[10]
				s.Done++
				start, e := time.Parse(time.RFC3339, r[6])
				guard.Check(e)
				end, e := time.Parse(time.RFC3339, r[7])
				guard.Check(e)
				guard.Require(!end.Before(start), "negative latency")
				elapsed += end.Sub(start)
				if completed[id] == len(names) {
					switch g {
					case "hit":
						s.TP++
					case "miss":
						s.FN++
					case "false-alarm":
						s.FP++
					case "clear":
						s.TN++
					}
				}
			} else if r[9] != "" {
				g = "grading"
			}
			s.Cells = append(s.Cells, g)
		}
		s.Precision = ratio(s.TP, s.TP+s.FP)
		s.Recall = ratio(s.TP, s.TP+s.FN)
		s.F1 = ratio(2*s.TP, 2*s.TP+s.FP+s.FN)
		if s.Done > 0 {
			s.Latency = (elapsed / time.Duration(s.Done)).Round(time.Second).String()
		}
		scores = append(scores, s)
	}
	return scores
}
