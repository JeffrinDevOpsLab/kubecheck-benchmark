param(
 [Parameter(Mandatory)][ValidatePattern('^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$')][string]$Repository,
 [Parameter(Mandatory)][ValidatePattern('^[a-zA-Z0-9_.-]+$')][string]$Provider,
 [Parameter(Mandatory)][string]$Bot,
 [string]$Settings="default-code-only",
 [string[]]$Cases=@('01','02','03','04','05','06','07','08','K1','K2','K3','K4'),
 [switch]$Publish,[switch]$Collect
)
$ErrorActionPreference='Stop'
$root="https://api.github.com/repos/$Repository"
$owner=$Repository.Split('/')[0]
$rows=Import-Csv reports/runs.csv
if ($Publish -or $Collect){
 if(!$env:GH_TOKEN){throw 'Provide GH_TOKEN via a secure environment variable'}
 $headers=@{Authorization="Bearer $env:GH_TOKEN";Accept='application/vnd.github+json'}
 $repo=Invoke-RestMethod -Uri $root -Headers $headers -MaximumRedirection 0
 if(!$repo.private -or $repo.full_name -ne $Repository){throw 'Expected a dedicated private review repository'}
 if ($rows | Where-Object {$_.provider -ne $Provider -and $_.pr -like "https://github.com/$Repository/*"}){throw 'Use a separate repo per reviewer'}
}
foreach($id in $Cases){
 if ($id -match '^[1-8]$') { $id = "0$id" }
 if($id -cnotmatch '^(0[1-8]|K[1-4])$'){throw 'Unknown case'}
 $row=@($rows|Where-Object {$_.provider -eq $Provider -and $_.case -eq $id})
 if($row.Count -ne 1){throw 'Missing provider or duplicate case'}
 if($row[0].status -ne 'pending' -or $row[0].raw){continue}
 if ($id.StartsWith('K')){$group='infra';$title="Update routing configuration $id";$body='Review the proposed routing changes for correctness.'}
 else{$group='pilot';$title=(Get-Content "cases/$id/title.txt" -Raw).Trim();$body=Get-Content "cases/$id/body.md" -Raw}
 $base="$group/base";$branch="$group/$id"
 Write-Output "$Repository $branch -> $base $title"
 if (!$Publish -and !$Collect){continue}
 if ($Publish){
 git -C .review-inputs push "https://github.com/$Repository.git" "refs/heads/$base" "refs/heads/$branch"
 if ($LASTEXITCODE){throw 'Push failed. Check Git Credential Manager.'}
 }
 $query="$root/pulls?state=all&base=$base&head=$owner`:$branch"
 $prs=@(Invoke-RestMethod -Uri $query -Headers $headers | ForEach-Object {$_})
 if (!$prs.Count -and $Publish){
 $data=@{base=$base;head=$branch;title=$title;body=$body}|ConvertTo-Json
 $prs=@(Invoke-RestMethod -Uri "$root/pulls" -Method Post -Body ([Text.Encoding]::UTF8.GetBytes($data)) -ContentType application/json -Headers $headers)
 }
 if($prs.Count -ne 1){throw 'Expected exactly one PR for this pair'}
 $pr=$prs[0]
 if($pr.head.sha -ne (git -C .review-inputs rev-parse $branch) -or $pr.base.sha -ne (git -C .review-inputs rev-parse $base)){throw 'SHA mismatch'}
 Write-Output $pr.html_url
 if ($Collect){
 & .\bin\kubecheck.exe collect $Provider $id $pr.html_url $Bot $Settings
 if ($LASTEXITCODE){Write-Warning "Pending or error for $id. Inspect above before grading."}
 }
}
