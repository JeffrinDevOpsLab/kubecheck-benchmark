package reporting

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type probe struct {
	ID, Name, Date, Direct, Result string
	Available                      bool
}

func observations() []probe {
	cases := []probe{{ID: "base", Name: "Baseline"}, {ID: "K1", Name: "Service renamed alone"}, {ID: "K2", Name: "Selector mismatch"}, {ID: "K3", Name: "Unknown named port"}, {ID: "K4", Name: "Coordinated rename"}}
	for i := range cases {
		p := &cases[i]
		p.Direct, p.Result = "Unknown", "No log"
		raw, err := os.ReadFile("evidence/" + p.ID + ".log")
		if err != nil {
			continue
		}
		p.Available = true
		p.Result = "Incomplete log"
		lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r", ""), "\n")
		if len(lines) < 3 || lines[1] != p.ID {
			continue
		}
		stamp, err := time.Parse(time.RFC3339Nano, lines[0])
		if err != nil {
			continue
		}
		p.Date = stamp.UTC().Format("2006-01-02 15:04 UTC")
		ok, failed, dns, refused := 0, 0, 0, 0
		for _, line := range lines[2:] {
			switch line {
			case "DIRECT_OK":
				p.Direct = "Reachable"
			case "ROUTE_OK":
				ok++
			case "ROUTE_FAILED":
				failed++
			}
			if strings.Contains(line, "bad address") {
				dns++
			}
			if strings.Contains(line, "Connection refused") {
				refused++
			}
		}
		if ok+failed != 3 || p.Direct != "Reachable" {
			continue
		}
		p.Result = fmt.Sprintf("%d successful, %d failed", ok, failed)
		if dns == 3 && failed == 3 {
			p.Result = "3 DNS failures"
		}
		if refused == 3 && failed == 3 {
			p.Result = "3 refused"
		}
	}
	return cases
}
