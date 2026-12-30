package collector

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"kubecheck/internal/benchmark"
	"kubecheck/internal/guard"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type message struct {
	ID        int64
	Body      string
	URL       string `json:"html_url"`
	User      struct{ Login string }
	Submitted string `json:"submitted_at"`
	Created   string `json:"created_at"`
	Commit    string `json:"commit_id"`
	Review    int64  `json:"pull_request_review_id"`
	Path      string
	Line      int
}

func api(path string, v any) []byte {
	req, e := http.NewRequest("GET", "https://api.github.com/repos/"+path, nil)
	guard.Check(e)
	if token := os.Getenv("GH_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	guard.Check(e)
	defer res.Body.Close()
	guard.Require(res.StatusCode == 200, "GitHub "+res.Status+" "+path)
	b, e := io.ReadAll(res.Body)
	guard.Check(e)
	guard.Check(json.Unmarshal(b, v))
	return b
}

func first(items []message, bot, head string) message {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Submitted < items[j].Submitted })
	for _, m := range items {
		if strings.EqualFold(m.User.Login, bot) && m.Commit == head && m.Submitted != "" {
			return m
		}
	}
	return message{}
}

func Collect(provider, id, url, bot, settings string) {
	m := regexp.MustCompile("^https://github.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([0-9]+)$").FindStringSubmatch(url)
	guard.Require(m != nil, "expected GitHub PR URL")
	b, e := os.ReadFile("reports/runs.csv")
	guard.Check(e)
	benchmark.Audit(string(b))
	rows, e := csv.NewReader(bytes.NewReader(b)).ReadAll()
	guard.Check(e)
	var row []string
	for _, r := range rows[1:] {
		if r[0] == provider && r[1] == id {
			row = r
		}
	}
	guard.Require(row != nil && row[2] == "pending" && row[9] == "", "unknown or previously collected pair")
	path := m[1] + "/pulls/" + m[2]
	var pr struct {
		Base, Head struct{ SHA string }
		Created    string `json:"created_at"`
	}
	api(path, &pr)
	for _, r := range rows[1:] {
		if r[1] == id && r[3] != "" {
			guard.Require(r[3] == pr.Base.SHA && r[4] == pr.Head.SHA, "different revisions")
		}
	}
	var items []message
	raw := map[string]json.RawMessage{}
	for page := 1; ; page++ {
		var batch []message
		k := fmt.Sprintf("reviews?per_page=100&page=%d", page)
		raw[k] = api(path+"/"+k, &batch)
		items = append(items, batch...)
		if len(batch) < 100 {
			break
		}
	}
	review := first(items, bot, pr.Head.SHA)
	guard.Require(review.ID != 0, "no matching submitted GitHub review for this head; use manual import for issue-only bots")
	benchmark.CheckReview(id, pr.Base.SHA, pr.Head.SHA, pr.Created, review.Submitted)
	for page := 1; ; page++ {
		var batch []message
		k := fmt.Sprintf("reviews/%d/comments?per_page=100&page=%d", review.ID, page)
		raw[k] = api(path+"/"+k, &batch)
		if len(batch) < 100 {
			break
		}
	}
	data, e := json.MarshalIndent(map[string]any{"selected": review, "pages": raw, "captured": time.Now().UTC()}, "", "  ")
	guard.Check(e)
	guard.Check(os.MkdirAll("evidence", 0700))
	file := "evidence/" + provider + "-" + id + ".json"
	f, e := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	guard.Check(e)
	_, e = f.Write(data)
	guard.Check(e)
	guard.Check(f.Close())
	copy(row[2:], []string{"pending", pr.Base.SHA, pr.Head.SHA, url, pr.Created, review.Submitted, settings, file, "", "awaiting manual adjudication", review.URL})
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	guard.Check(w.WriteAll(rows))
	guard.Check(os.WriteFile("reports/runs.csv.tmp", out.Bytes(), 0600))
	guard.Check(os.Rename("reports/runs.csv.tmp", "reports/runs.csv"))
	fmt.Println("Captured", review.URL, "Grade in reports/runs.csv, then mark done.")
}
