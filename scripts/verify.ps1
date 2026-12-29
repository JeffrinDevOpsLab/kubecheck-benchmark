param([string]$Cluster="kc-jeff-721")
$ErrorActionPreference="Stop"
if ($Cluster -notmatch '^kc-[a-z0-9-]+$') {throw "Use a dedicated kc- Kind cluster"}
function Invoke-ProbeCommand {
 $result = & kubectl --context "kind-$Cluster" --request-timeout=130s @args
 if ($LASTEXITCODE) { throw "kubectl failed $args" }
 return $result
}
New-Item -ItemType Directory -Force evidence | Out-Null
foreach ($id in "base","K1","K2","K3","K4"){
 $ns="bench-"+$id.ToLower()+"-"+[guid]::NewGuid().ToString("N").Substring(0,7)
 Invoke-ProbeCommand create namespace $ns
 try {
 Invoke-ProbeCommand -n $ns apply -f "scenarios/kubernetes/$id"
 Invoke-ProbeCommand -n $ns wait --for=condition=Ready pod --all --timeout=110s
 Start-Sleep -Seconds 4
 $ip=Invoke-ProbeCommand -n $ns get pod server -o jsonpath='{.status.podIP}'
 $check='wget -T 4 -qO /dev/null http://'+$ip+':80 || exit 8; echo DIRECT_OK; for i in 1 2 3; do if wget -T 3 -O /dev/null $ENDPOINT 2>&1; then echo ROUTE_OK; else echo ROUTE_FAILED; fi; sleep 1; done'
 $log=Invoke-ProbeCommand -n $ns exec client '--' sh -c $check
 $state=Invoke-ProbeCommand -n $ns get 'pods,svc,endpointslices' -o wide
 $log
 @([datetime]::UtcNow.ToString("o"),$id,$state,$log) | Out-File "evidence/$id.log" -Encoding utf8
 $expect=if($id -in "base","K4"){"ROUTE_OK"}else{"ROUTE_FAILED"}
 if(@($log | Where-Object {$_ -eq $expect}).Count -ne 3){throw "Unexpected result for $id"}
 } finally {Invoke-ProbeCommand delete namespace $ns --wait=false}
}
