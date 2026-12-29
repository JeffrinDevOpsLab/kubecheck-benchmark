package benchmark

import (
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"kubecheck/internal/guard"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var IDs = strings.Fields("01 02 03 04 05 06 07 08 K1 K2 K3 K4")
var header = "provider,case,status,base,head,pr,startedUTC,endedUTC,settings,raw,grade,reason,evidence"

func Template(providers []string) string {
	s := header + "\n"
	for _, p := range providers {
		for _, id := range IDs {
			s += p + "," + id + ",pending" + strings.Repeat(",", 10) + "\n"
		}
	}
	return s
}

func Audit(data string) string {
	rows, e := csv.NewReader(strings.NewReader(data)).ReadAll()
	guard.Check(e)
	guard.Require(len(rows) > 1 && strings.Join(rows[0], ",") == header, "invalid ledger")
	table := map[string]map[string]string{}
	pins := map[string]string{}
	names := []string{}
	notes := ""
	sha := regexp.MustCompile("^[0-9a-f]{40}$")
	for _, r := range rows[1:] {
		p, c, status := r[0], r[1], r[2]
		guard.Require(regexp.MustCompile("^[A-Za-z0-9_.-]+$").MatchString(p), "provider slug")
		if table[p] == nil {
			names = append(names, p)
			table[p] = map[string]string{}
		}
		guard.Require(table[p][c] == "", "duplicate pair "+p+c)
		switch status {
		case "pending", "quota", "error", "blocked":
			if status == "pending" && r[9] != "" {
				status = "grading"
				notes += fmt.Sprintf("- %s %s awaiting manual grading\n", p, c)
			}
			if status != "pending" && status != "grading" {
				guard.Require(r[11] != "", "explain "+status)
				notes += fmt.Sprintf("- %s %s %s: %s\n", p, c, status, r[11])
			}
		case "done":
			for _, v := range r {
				guard.Require(strings.TrimSpace(v) != "", "missing field "+p+c)
			}
			guard.Require(sha.MatchString(r[3]) && sha.MatchString(r[4]) && r[3] != r[4], "invalid commits")
			CheckReview(c, r[3], r[4], r[6], r[7])
			pin := r[3] + r[4]
			guard.Require(pins[c] == "" || pins[c] == pin, "different commits "+c)
			pins[c] = pin
			guard.Require(filepath.IsLocal(r[9]), "expected local review path")
			raw, e := os.ReadFile(r[9])
			guard.Check(e)
			guard.Require(len(raw) > 0, "empty review")
			status = r[10]
			guard.Require(strings.Contains(" hit miss clear false-alarm conditional unsupported ", " "+status+" ") && !strings.Contains(status, " "), "bad grade")
			notes += fmt.Sprintf("- %s %s [%s](%s) @ %s · %s · [%s](%s) SHA256 %x · %s · %s · %s to %s · %s\n", p, c, status, r[5], r[3], r[4], r[9], "../"+r[9], sha256.Sum256(raw), r[11], r[12], r[6], r[7], r[8])
		default:
			guard.Require(false, "invalid status for "+p+"/"+c)
		}
		table[p][c] = status
	}
	out := "# First reviews · code only\n\n|Reviewer|" + strings.Join(IDs, "|") + "|Completed|Shared hits|Shared false alarms|\n|" + strings.Repeat("---|", len(IDs)+4) + "\n"
	shared := []string{}
	total, active := 0, 0
	complete := func(s string) bool {
		return s != "" && !strings.Contains(" pending quota blocked error grading ", " "+s+" ")
	}
	for _, id := range IDs {
		all := true
		for _, p := range names {
			if !complete(table[p][id]) || table[p][id] == "conditional" || table[p][id] == "unsupported" {
				all = false
			}
		}
		if all {
			shared = append(shared, id)
		}
	}
	for _, p := range names {
		n, h, f := 0, 0, 0
		out += "|" + p + "|"
		for _, id := range IDs {
			s := table[p][id]
			guard.Require(s != "", "missing "+p+id)
			if complete(s) {
				n++
			}
			out += s + "|"
		}
		guard.Require(len(table[p]) == len(IDs), "unknown case")
		for _, id := range shared {
			switch table[p][id] {
			case "hit":
				h++
			case "false-alarm":
				f++
			}
		}
		if n > 0 {
			active++
		}
		total += n
		out += fmt.Sprintf("%d|%d|%d|\n", n, h, f)
	}
	return out + fmt.Sprintf("\n%d active reviewers · %d/%d completed pairs · %d distinct cases completed · shared binary cases (%d): %v\n\n## Audit trail\n\n%s", active, total, len(names)*len(IDs), len(pins), len(shared), shared, notes)
}
