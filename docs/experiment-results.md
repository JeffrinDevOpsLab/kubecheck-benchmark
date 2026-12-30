# Review findings and deployment evidence

Nine changes received both reviews. Eight had binary grades from both providers. Each reviewer found six of seven target defects in those eight changes and left the summary control clear. Both missed the risk to legacy workers in case 04. The code-only inputs omitted the simulated deployment inventory, so reviewers could only identify the possibility of incompatible workers. Proofline raised a separate migration race. The small sample and single binary control limit conclusions about relative accuracy.

## One finding from input to grade

[K1](../scenarios/kubernetes/K1/route.json) changes the Service name to orders. The [client](../scenarios/kubernetes/K1/client.json) still requests backend. [Proofline](../evidence/Proofline-K1.json) and [CodeRabbit](../evidence/CodeRabbit-K1.json) identified this broken reference. The [probe](../evidence/K1.log) reached the server directly and then failed to resolve backend on three attempts. Both reviews earn a hit.

Both reviewers also flagged a risk on K4. The coordinated rename [works on fresh creation](../evidence/K4.log). Updating an existing Pod's environment requires replacement. The fresh namespace test cannot settle the in-place upgrade scenario. The conditional grade excludes K4 from binary metrics. CodeRabbit's concurrent-startup warning on 07 is also outside the single-process probe.

## Method and limits

Reviewers saw identical branch pairs in two private repositories. The grading repository held the answer key. The first pilot used matching titles with empty descriptions. Later cases used matching descriptions. CodeRabbit ran automatically for the application changes and received manual requests for the infrastructure branches. Proofline ran manually. Reviewers could potentially use prior activity within their repository. Cross-repository learning and provider model versions were not independently verified.

The [coverage ledger](../reports/runs.csv) records GitHub PR creation, the original review link, pinned revisions and the grade. Proofline completion times are estimates from the displayed start and rounded duration. CodeRabbit summaries use the last update when no formal review was posted. Manual delays affect elapsed times, so the dashboard cannot establish relative model speed. Proofline evidence contains selected console excerpts. The saved CodeRabbit evidence includes the returned review text and inline comments.

## AWS execution

The [benchmark checks](https://github.com/JeffrinDevOpsLab/kubecheck-benchmark/actions/runs/52582885648) covered the feature branch. The [direct invocation](../evidence/aws-live-receipt.json) verified commit 99611f7. The separate [main branch deployment](https://github.com/JeffrinDevOpsLab/kubecheck-benchmark/actions/runs/52669766384) used GitHub OIDC in us-east-1 on starter commit 44ed20b. Its [workflow log excerpt](../evidence/workflow-receipt.txt) shows the local smoke test followed by the live Lambda request. Both delivered one report with zero pending. An additional empty-payload call failed because the report field was required. The [cleanup run](https://github.com/JeffrinDevOpsLab/kubecheck-benchmark/actions/runs/52670060984) removed the sample. The temporary roles, OIDC provider and deployment variables were removed after verification.
