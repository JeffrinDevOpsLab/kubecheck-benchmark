# How a review becomes a score

```mermaid
flowchart LR
  P[Upstream pilot refs] --> I[Isolated review inputs]
  K[Kubernetes manifests] --> I
  I --> A[Reviewer A private repository]
  I --> B[Reviewer B private repository]
  A --> G[GitHub collector]
  B --> G
  G --> E[Original review and comments]
  R[Python patch replay] --> V[Local evidence]
  T[Kind reachability tests] --> V
  V --> H[Human adjudication]
  E --> H
  H --> L[CSV ledger]
  L --> C[Validate and compare]
  C --> D[HTML and JSON]
  C --> S[SQLite cache]
  C --> M[Markdown audit trail]
```

## Design decisions

- **Keep answers private.** The working repository contains the graders' evidence. Each reviewer receives only the relevant branches in a dedicated private repository. Never install comparison reviewers on the working repository.
- **Preserve original claims.** The collector selects the first submitted review for the configured bot and head. The grader checks the review window, records a reason and links the evidence. A hash in the Markdown report identifies the stored response at generation time.
- **Use one source of truth.** The ledger holds one row per provider and case. The report command rebuilds the SQLite cache transactionally. Change the CSV to correct a grade.
- **Compare matched cases.** Completion counts include all graded reviews. Precision, recall and F1 use only cases with a binary grade for every provider. Conditional and unsupported findings remain visible in the matrix. An undefined rate displays as a dash.
- **Keep the environments distinct.** The simulator describes elm and cedar. Kind exercises disposable namespaces. The AWS starter checks a separate deployed workload. Evidence from one environment cannot establish behavior in another.

## Example validation

K1 renames the Service while the client still requests backend. The direct pod request succeeds while the three Service requests fail at DNS resolution. K4 also changes the client URL and restores connectivity. A correct review connects the old URL to the renamed Service. A generic warning about Kubernetes networking is insufficient.

## Scope

Only the first review counts in the primary experiment. The collector supports submitted GitHub reviews. Issue-only bot responses require manual capture. Edited comments and cross-repository learning may affect reproducibility. The Kubernetes tests exercise steady state on one node, so they do not measure rolling-update behavior.
