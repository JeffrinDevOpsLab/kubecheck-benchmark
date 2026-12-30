package main

import (
	"fmt"
	"kubecheck/internal/benchmark"
	"kubecheck/internal/collector"
	"kubecheck/internal/guard"
	"kubecheck/internal/kubernetes"
	"kubecheck/internal/reporting"
	"os"
)

const usage = "kubecheck cases | fixtures | init PROVIDER PROVIDER... | collect PROVIDER CASE PR_URL BOT SETTINGS | report"

func main() {
	defer func() {
		if v := recover(); v != nil {
			if failure, ok := v.(guard.Failure); ok {
				fmt.Fprintln(os.Stderr, "kubecheck:", failure.Err)
				os.Exit(1)
			}
			panic(v)
		}
	}()
	a := os.Args
	if len(a) == 1 || a[1] == "--help" {
		fmt.Println(usage)
		return
	}
	if len(a) == 7 && a[1] == "collect" {
		collector.Collect(a[2], a[3], a[4], a[5], a[6])
		return
	}
	if len(a) == 2 && a[1] == "cases" {
		fmt.Println(benchmark.IDs)
		return
	}
	if len(a) == 2 && a[1] == "fixtures" {
		kubernetes.Generate()
		return
	}
	if len(a) >= 4 && a[1] == "init" {
		data := benchmark.Template(a[2:])
		benchmark.Audit(data)
		f, e := os.OpenFile("reports/runs.csv", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		guard.Check(e)
		_, e = f.WriteString(data)
		guard.Check(e)
		guard.Check(f.Close())
		return
	}
	if len(a) == 2 && a[1] == "report" {
		b, e := os.ReadFile("reports/runs.csv")
		guard.Check(e)
		reporting.Generate(string(b))
		fmt.Println("Generated reports/dashboard.html")
		return
	}
	guard.Require(false, usage)
}
