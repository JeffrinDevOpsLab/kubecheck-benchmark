$ErrorActionPreference='Stop'
function Invoke-BenchGit {
  $result=& git @args
  if ($LASTEXITCODE) {throw "git failed $args"}
  return $result
}
if (Import-Csv reports/runs.csv | Where-Object { $_.status -ne "pending" -or $_.raw -or $_.pr }) { throw "Existing run data. Preserve the pinned refs for this experiment." }
$repo=Join-Path $PWD '.review-inputs'
if(Test-Path $repo){throw 'Existing .review-inputs. Reuse it or choose a fresh working copy.'}
Invoke-BenchGit init -b infra/base $repo
function Invoke-InputGit { Invoke-BenchGit -C $repo @args }
Invoke-InputGit config user.name KubeCheck
Invoke-InputGit config user.email 'kubecheck@example.invalid'
Invoke-InputGit config core.autocrlf false
foreach($id in 'base','K1','K2','K3','K4'){
 if($id -ne 'base'){Invoke-InputGit switch -c "infra/$id" infra/base}
 Copy-Item "scenarios/kubernetes/$id/*.json" $repo
 Invoke-InputGit add '*.json'
 Invoke-InputGit commit -m "Update routing configuration $id"
}
Invoke-InputGit fetch --no-tags https://github.com/prooflinedev/ai-review-benchmarks.git 'refs/heads/pilot/*:refs/heads/pilot/*'
Invoke-InputGit switch pilot/base
Invoke-InputGit branch -v
Invoke-InputGit show-ref --heads | Out-File reports/pins.txt -Encoding ascii
