# Tests of sync.ps1, in a temporary clone and a temporary home.
$ErrorActionPreference = 'Stop'
$src = Split-Path $PSScriptRoot
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('sync-test-' + [guid]::NewGuid().ToString('N'))
$repo = Join-Path $tmp 'repo'
$userHome = Join-Path $tmp 'home'
$claude = [IO.Path]::GetFullPath((Join-Path $userHome '.claude/skills'))
$script = Join-Path $repo 'skills/skills-sync/scripts/sync.ps1'
$review = Join-Path $claude 'session-review'
$sync = Join-Path $claude 'skills-sync'
$linkType = if ($env:OS -eq 'Windows_NT') { 'Junction' } else { 'SymbolicLink' }
$script:failed = $false

function Assert($Label, $Condition) {
    if (-not $Condition) { Write-Host "FAIL $Label"; $script:failed = $true }
}
function Assert-State($Label, $State, $Path) {
    $found = $out | Where-Object { $_ -like "$State *$Path*" }
    if (-not $found) { Write-Host "FAIL ${Label}: expected $State $Path`n$($out -join "`n")"; $script:failed = $true }
}
function Invoke-Sync([hashtable]$Options = @{}) { & $script -UserHome $userHome @Options }
function Save-Commit($Message) {
    git -C $repo -c core.autocrlf=false add -A
    git -C $repo -c user.name=t -c user.email=t@example.test commit -qm $Message
}
function Remove-Link($Path) { (Get-Item -LiteralPath $Path -Force).Delete() }

try {
    New-Item -ItemType Directory -Force $repo, $claude, (Join-Path $tmp 'other') | Out-Null
    Copy-Item -Recurse (Join-Path $src 'skills'), (Join-Path $src 'instructions') $repo
    git -C $repo init -q
    git -C $repo symbolic-ref HEAD refs/heads/main
    Save-Commit init
    Copy-Item -Recurse (Join-Path $repo 'skills/session-review') $review
    Add-Content (Join-Path $review 'SKILL.md') 'edit'

    $out = Invoke-Sync
    Assert-State check copy-differs $review
    Assert-State check missing $sync
    Assert 'check changes nothing' (-not (Test-Path $sync))

    # A New-Item that cannot create links, to test the recovery.
    function global:New-Item {
        if ($args -contains 'Junction' -or $args -contains 'SymbolicLink') { throw 'simulated failure' }
        Microsoft.PowerShell.Management\New-Item @args
    }
    try { $out = Invoke-Sync @{ NoPull = $true; Replace = $review }; Assert 'failed link stops' $false }
    catch { Assert 'failed link reason' ("$_" -like '*simulated failure*') }
    finally { Remove-Item function:New-Item }
    $kept = Join-Path $review 'SKILL.md'
    Assert 'failed link keeps the copy' ((Test-Path $kept) -and (Get-Content $kept) -contains 'edit')

    $out = Invoke-Sync @{ Apply = $true; NoPull = $true }
    Assert-State apply linked $sync
    Assert-State apply copy-differs $review

    $out = Invoke-Sync @{ NoPull = $true; Replace = $review }
    Assert-State replace linked $review
    Assert 'replace makes a link' ((Get-Item $review -Force).LinkType -eq $linkType)
    $backup = Get-ChildItem (Join-Path $userHome '.skills-sync-backup') -Recurse -File -Filter SKILL.md
    Assert 'replace keeps a backup' ((Get-Content $backup.FullName) -contains 'edit')

    $out = & (Join-Path $sync 'scripts/sync.ps1') -UserHome $userHome
    Assert-State 'run through the link' ok $review

    Remove-Link $review
    New-Item -ItemType $linkType -Path $review -Target (Join-Path $tmp 'other') | Out-Null
    $out = Invoke-Sync
    Assert-State 'foreign link' other-link $review
    Remove-Link $review
    New-Item -ItemType $linkType -Path $review -Target (Join-Path $repo 'skills/session-review') | Out-Null

    try { $out = Invoke-Sync @{ Target = (Join-Path $repo 'skills') }; Assert 'the clone is not a target' $false }
    catch { Assert 'clone target reason' ("$_" -like '*the target is the clone*') }

    Set-Content (Join-Path $repo 'untracked') x
    try { $out = Invoke-Sync @{ Apply = $true; NoPull = $true }; Assert 'apply stops on changes' $false }
    catch { Assert 'changes reason' ("$_" -like '*has changes*') }
    Remove-Item (Join-Path $repo 'untracked')

    try { $out = Invoke-Sync @{ NoPull = $true; Replace = (Join-Path $claude 'typo') }; Assert 'unknown replace path stops' $false }
    catch { Assert 'unknown replace reason' ("$_" -like '*not an installed skill*') }

    $upstream = Join-Path $tmp 'upstream'
    git -c core.autocrlf=false clone -q $repo $upstream
    git -C $repo remote add origin $upstream
    git -C $repo fetch -q origin
    git -C $repo branch -q --set-upstream-to=origin/main main
    Add-Content (Join-Path $upstream 'skills/session-review/SKILL.md') 'pulled'
    git -C $upstream -c core.autocrlf=false -c user.name=t -c user.email=t@example.test commit -qam update
    $out = Invoke-Sync @{ Apply = $true }
    Assert 'apply pulls the clone' ((Get-Content (Join-Path $review 'SKILL.md')) -contains 'pulled')

    Remove-Link $review
    git -C $repo remote set-url origin (Join-Path $tmp 'missing')
    try { Invoke-Sync @{ Apply = $true } | Out-Null; Assert 'failed pull is an error' $false }
    catch { Assert 'failed pull reason' ("$_" -like '*git pull failed*') }
    Assert 'failed pull still links' (Test-Path $review)

    git -C $repo rm -rq skills/session-review
    Save-Commit remove
    $out = Invoke-Sync
    Assert-State stale stale $review
    $out = Invoke-Sync @{ NoPull = $true; Replace = $review }
    Assert-State 'remove stale' removed $review

    $global = Join-Path $userHome '.claude/CLAUDE.md'
    Set-Content $global 'mine'
    git -C $repo remote remove origin
    $out = Invoke-Sync @{ Apply = $true; NoPull = $true }
    Assert 'instructions need the option' ((Get-Content $global -Raw).Trim() -eq 'mine')
    $out = Invoke-Sync @{ Instructions = $true }
    Assert-State 'instructions check' missing 'CLAUDE.md'
    Assert 'instructions check changes nothing' ((Get-Content $global -Raw).Trim() -eq 'mine')
    $both = @{ Instructions = $true; Apply = $true; NoPull = $true }
    $out = Invoke-Sync $both
    Assert-State 'instructions write' written 'CLAUDE.md'
    Assert 'instructions keep the user text' ((Get-Content $global) -contains 'mine')
    Assert 'instructions are added' ((Get-Content $global) -contains '## Code comments')
    $out = Invoke-Sync $both
    Assert-State 'instructions twice' ok 'CLAUDE.md'
    Add-Content $global 'after'
    Add-Content (Join-Path $repo 'instructions/global.md') 'new rule'
    Save-Commit rule
    $out = Invoke-Sync @{ Instructions = $true }
    Assert-State 'instructions change' outdated 'CLAUDE.md'
    $out = Invoke-Sync $both
    Assert-State 'instructions update' updated 'CLAUDE.md'
    foreach ($line in 'new rule', 'mine', 'after') { Assert "update has $line" ((Get-Content $global) -contains $line) }
    Assert 'one block' (@(Get-Content $global | Where-Object { $_ -like '*agent-skills:start*' }).Count -eq 1)
    Copy-Item (Join-Path $repo 'instructions/global.md') $global
    $out = Invoke-Sync $both
    Assert 'same unmarked text is not repeated' (@(Get-Content $global | Where-Object { $_ -eq '## Code comments' }).Count -eq 1)
    Set-Content $global '<!-- agent-skills:start -->', 'mine'
    $out = Invoke-Sync $both
    Assert-State 'broken markers' broken 'CLAUDE.md'
    Assert 'broken file is not touched' (@(Get-Content $global).Count -eq 2)
}
finally {
    # Delete the links first, so that nothing follows them.
    Get-ChildItem $claude -Force -ErrorAction SilentlyContinue |
        Where-Object LinkType | ForEach-Object { $_.Delete() }
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
if ($script:failed) { exit 1 }
'ok skills-sync.ps1'
