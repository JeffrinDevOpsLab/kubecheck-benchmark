# KubeCheck | Review benchmark

Open [the comparison dashboard](../reports/dashboard.html) or [the local results](LOCAL.md). The Go program measures external reviews. Python runs the unchanged Proofline sample and its independent replay tests. Local test outcomes are ground truth, never reviewer scores.

## Reproduce locally in PowerShell 7

Use Go 1.22+, Python 3.10+ with SQLite 3.35+, Git, Docker Desktop, Kind and kubectl. Run commands from the repository root.

~~~powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -o bin\kubecheck.exe ./cmd/kubecheck
go test ./...
go vet ./...
python -B -m unittest discover -s tests
python -B tests/replay.py
.\bin\kubecheck.exe cases
.\bin\kubecheck.exe fixtures
.\bin\kubecheck.exe report
~~~

For live routing checks, open a fresh shell here. Use a new dedicated cluster. The verifier creates and deletes only temporary namespaces and checks direct pod access before three service requests. An unavailable server invalidates the test. Close this shell afterwards.

~~~powershell
$env:KUBECONFIG="$PWD\lab.kubeconfig"
kind create cluster --name kc-lab --image kindest/node:v1.36.1 --wait 120s
try { .\scripts\verify.ps1 -Cluster kc-lab } finally { kind delete cluster --name kc-lab }
~~~

## Freeze the experiment before collecting results

The primary batch is 01–08 and K1–K4, code only. The first submitted GitHub review on the pinned head within 24 hours of opening each PR is eligible. The collector and graded-row validator enforce the 24-hour window and the exact base and head in reports/pins.txt. Record late reviews as blocked with an explanation. Capture the initial text promptly. GitHub can expose edited text. Record edits, indexing, manual triggers, model, tier, learning settings and unknowns in settings. Disable learning and cross-repo access where possible. Never share this working tree or case keys with review bots for the comparison. Keep the submission review separate and run it after the experiment.

The local .review-inputs Git repository contains application-only pilot branches and infra-only Kubernetes branches. Compare reports/pins.txt before publishing. On a new checkout run ./scripts/prepare.ps1 once. It regenerates infra commits with new timestamps, so retain the original refs for exact retries. Use one copy for all providers. Keep the same prompts and base/head per case. Existing reports/runs.csv covers Proofline and CodeRabbit. For a new experiment in a separate checkout, archive reports/runs.csv first and run `go run ./cmd/kubecheck init Proofline CodeRabbit ThirdName`. Never overwrite collected records. Add another provider to an ongoing batch by copying 12 blank rows with its unique slug.

## Run a reviewer

Use an empty, private GitHub repository for each provider. Install only that reviewer in its repository. Confirm allowances before publishing. Authenticate Git pushes with Git Credential Manager. For API calls set GH_TOKEN privately in the shell using a fine-grained token for the review repository with PR read/write and contents read. Do not put secrets in files. Substitute the actual bot login and organization. This command previews only.

~~~powershell
.\scripts\batch.ps1 -Provider Proofline -Repository ORG/reviewer-a -Bot 'actual-login[bot]' -Cases '01'
~~~

Append -Publish to push the two isolated branches and open a PR. Check the bot ran, then replace -Publish with -Collect to retrieve its first submitted review and inline comments. Repeat for CodeRabbit in another repo. Omit -Cases for the full batch only if quotas permit. Running again skips captured pairs. No force push. For one existing PR run:

~~~powershell
.\bin\kubecheck.exe collect Proofline 01 https://github.com/ORG/REPO/pull/1 'actual-login[bot]' 'default code-only'
~~~

If a reviewer posts issue comments only, save its unedited response and permalink manually. Fill in reports/runs.csv using the header, 40-character commit IDs, UTC RFC3339 times and a relative raw file path. Check pins before grading. Review raw pages privately for unrelated comments, secrets and personal data before sharing evidence. Store failures as quota, blocked or error with a reason. Keep unattempted rows pending. Archive separate repeat ledgers rather than counting retries as new pairs.

## Adjudicate and report

Use [the evidence key](LOCAL.md). Hide reviewer names during scoring where possible. Grade the primary causal claim once per case. A hit locates the defect and explains the observable effect. A miss omits it. Clear means no incorrect blocker on a working control. False-alarm means a demonstrably incorrect blocker on a control. For 04–06 use conditional for a correctly qualified risk, unsupported for unwarranted certainty and miss for silence. Record other findings and duplicate claims in reason, verify surprises independently, and link the original comment and local evidence. Set status to done only after adjudication. Run `go run ./cmd/kubecheck report` again. The CSV is authoritative. The dashboard reads Kubernetes logs on each report run. After repeating a Kind run, regenerate the report. SQLite is a derived cache. Comparison counts use the intersection of completed cases. Read conditional judgments separately from binary rates. A small batch cannot establish general reviewer quality.

## Submission

Use a private working copy of the template, with the feature branch based on the same starter commit. Do not push to the public starter. Follow [AWS setup](github-aws.md) and [deployment](aws.md) for the official workload. Record the PR, tested SHA, CI run, deployment run, invocation receipt and teardown. Synthetic evidence for 04–06 is separate from AWS. Run Proofline on the implementation PR. Document a finding, original comment, observed behavior, score, change or disagreement and limitation. Give hiring reviewers private read access. Record a narrated demo under two minutes showing one PR, one observed failure and the score. Follow [the application page](https://proofline.sh/careers/software-engineering-intern/).
