# KubeCheck

KubeCheck compares AI pull request reviewers on eight changes to Proofline's report service and four Kubernetes routing changes. It pairs each grade with the original review, the code revision and a reproducible check.

**Live results** · 21 of 24 reviews completed across 12 pull request changes. CodeRabbit completed 12 and Proofline completed nine. The hosted trial provides ten reviews. One slot is reserved for the implementation PR. Cases 05–07 are unattempted for Proofline.

[Review analysis](docs/experiment-results.md) · [AWS workflow receipt](evidence/workflow-receipt.txt)

[Run the benchmark](docs/START-HERE.md) · [Architecture](docs/architecture.md) · [Local evidence](docs/LOCAL.md) · [Review results](reports/RESULTS.md) · [Original challenge](docs/challenge.md)

## What does the reviewer need to catch?

In K1 the Service changes from `backend` to `orders`, while the client still calls `backend`. The server responds directly, but DNS lookup fails three times. In K4 both sides change together and all three requests succeed. This pair tests whether a reviewer follows a reference across files and recognizes a safe rename.

[Compare the broken route](scenarios/kubernetes/K1/route.json) with [the corrected client](scenarios/kubernetes/K4/client.json).

## Run locally

On Windows, run `pwsh -File scripts/check.ps1` from the repository root. It runs the Go and Python checks, replays the eight changes, builds the CLI, refreshes the reports, previews reviewer batches and validates local links. It reads existing Kind logs. Follow the [live verification guide](docs/START-HERE.md) to generate new logs.

From the repository root with Go 1.22+, Python 3.10+ and Git installed, run the following commands. These checks require no cloud credentials.

```sh
go test ./...
go vet ./...
python -B -m unittest discover -s tests
python -B tests/replay.py
go run ./cmd/kubecheck report
```

Open [the HTML dashboard](reports/dashboard.html) locally. The [CSV ledger](reports/runs.csv) holds the review records. Pending cells stay out of the metrics.

## Project map

| Path | Purpose |
| --- | --- |
| `cmd/kubecheck` | CLI entry point |
| `internal/benchmark` | Ledger validation, coverage and evidence checksums |
| `internal/collector` | GitHub review selection and capture |
| `internal/kubernetes`, `scenarios/kubernetes` | Manifest generator and five reproducible configurations |
| `internal/scoring`, `internal/database`, `internal/reporting` | Matched-case metrics, SQLite cache and dashboard |
| `scripts` | Prepare isolated branches, run reviewer batches and verify Kind routing |
| `tests`, `evidence`, `reports` | Replays, observations and comparison outputs |
| `cases`, `aws`, `migrations` | Proofline starter assets |

The original Python service remains at the repository root for compatibility with the supplied AWS and CI workflows. Keep the working repository private because it contains the scoring key.

## Build options

Use `make build`, `make verify` and `make report` for the local workflow. The container packages only the Go CLI. It excludes evidence, credentials and the Git repository.

```sh
docker build -t kubecheck:submission .
docker run --rm kubecheck:submission cases
```

See the [experiment protocol](docs/START-HERE.md) for the review window, manual grading rules, provider configuration and deployment instructions.
