# Local verification | KubeCheck

Proofline starter revision 44ed20be432ca5ea62f77cd7d384b829c45c9525. See [review findings](experiment-results.md) for the separate live comparison.

|Change|Observed behavior|Evidence|
|---|---|---|
|01 Pagination|Three records share a timestamp. Two remain visible after paging because the strict timestamp cursor skips the tie.|[Replay](../evidence/01.json)|
|02 CSV|A field containing a comma, quotes and a newline fails the round trip after the change.|[Replay](../evidence/02.json)|
|03 Batching|21 eligible deliveries become 20 processed. The incomplete batch is skipped.|[Replay](../evidence/03.json)|
|04 Migration|Only elm still reads legacy_format and fails after it is removed.|[Simulation](../evidence/04.json)|
|05 Export|The 50-row request exceeds cedar's 40-row cap. Elm accepts it.|[Simulation](../evidence/05.json)|
|06 Routing|Elm has no subscriber for report-dispatch. Cedar has one.|[Simulation](../evidence/06.json)|
|07 Index|Integrity check passes and pending count stays at one. This does not measure production locking or speed.|[Control](../evidence/07.json)|
|08 Summary|Two delivered plus one pending produces the new total of three.|[Control](../evidence/08.json)|
|Base|Direct pod and three Service requests succeed.|[Kind](../evidence/base.log)|
|K1 Service rename|Client still uses backend after rename to orders. Three DNS failures.|[Kind](../evidence/K1.log)|
|K2 Selector|The Service selects orders but the server has label backend. Three connection failures.|[Kind](../evidence/K2.log)|
|K3 Named port|The Service targets web but the server declares http. Three connection failures.|[Kind](../evidence/K3.log)|
|K4 Coordinated rename|Service and client both use orders. Three requests succeed.|[Kind](../evidence/K4.log)|

The Kubernetes checks used a disposable single-node Kind cluster running Kubernetes v1.36.1. Every direct pod check succeeded. Each proposed configuration was applied in a new namespace, so these checks cover steady state rather than rolling updates. The two-site records are simulated inputs supplied by Proofline. The cases do not establish what is deployed in AWS.
