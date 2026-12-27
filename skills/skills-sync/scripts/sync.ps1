# Link the skills of this repository into the skill folders of the assistants.
# Without -Apply or -Replace it only reports.
param(
    [switch]$Apply,
    [switch]$NoPull,
    [string]$Repo,
    [string[]]$Target,
    [string[]]$Replace = @(),
    [string]$UserHome = $HOME
)
$ErrorActionPreference = 'Stop'
# With -File, several paths arrive as one comma-separated string.
if ($Target) { $Target = @($Target -split ',') }
$Replace = @($Replace -split ',' | Where-Object { $_ })

# Follow links in every part of a path.
function Resolve-RealPath([string]$Path) {
    $full = [IO.Path]::GetFullPath($Path)
    $real = [IO.Path]::GetPathRoot($full)
    foreach ($part in $full.Substring($real.Length).Split([char[]]'\/', [StringSplitOptions]::RemoveEmptyEntries)) {
        $real = Join-Path $real $part
        $item = Get-Item -LiteralPath $real -Force -ErrorAction SilentlyContinue
        if ($item.LinkType -in 'Junction', 'SymbolicLink') {
            $to = [string]@($item.Target)[0]
            if (-not [IO.Path]::IsPathRooted($to)) { $to = Join-Path (Split-Path $real) $to }
            $real = Resolve-RealPath $to
        }
    }
    $real.TrimEnd('\', '/')
}

function Test-Wanted([string]$Path) {
    foreach ($wanted in $Replace) {
        if ([IO.Path]::GetFullPath($wanted).TrimEnd('\', '/') -eq $Path) { return $true }
    }
    $false
}

function Get-Content-Map([string]$Root) {
    (Get-ChildItem -LiteralPath $Root -Recurse -File -Force | ForEach-Object {
        $_.FullName.Substring($Root.Length) + '=' + (Get-FileHash -LiteralPath $_.FullName).Hash
    } | Sort-Object) -join "`n"
}

function New-SkillLink([string]$Source, [string]$Dest) {
    New-Item -ItemType Directory -Force (Split-Path $Dest) | Out-Null
    $type = if ($env:OS -eq 'Windows_NT') { 'Junction' } else { 'SymbolicLink' }
    New-Item -ItemType $type -Path $Dest -Target $Source | Out-Null
    "linked        $Dest"
}

# Delete the link only, never what it points to.
function Remove-SkillLink([string]$Dest) { (Get-Item -LiteralPath $Dest -Force).Delete() }

if (-not $Repo) { $Repo = Join-Path (Resolve-RealPath $PSScriptRoot) '../../..' }
$Repo = Resolve-RealPath $Repo
$skillsRoot = Join-Path $Repo 'skills'
if (-not ((Test-Path $skillsRoot) -and (Test-Path (Join-Path $Repo '.git')))) {
    throw "not a clone of the skills repository: $Repo (use -Repo)"
}

if ($Apply -or $Replace) {
    $branch = git -C $Repo branch --show-current
    if ($branch -ne 'main') { throw "the clone is on '$branch', not main" }
    if (git -C $Repo status --porcelain) { throw 'the clone has changes' }
    if (-not $NoPull) {
        git -C $Repo pull --ff-only --quiet
        if ($LASTEXITCODE) { throw 'git pull failed' }
    }
}

if (-not $Target) {
    $Target = @(
        if (Test-Path "$UserHome/.claude") { "$UserHome/.claude/skills" }
        if (Test-Path "$UserHome/.copilot") { "$UserHome/.copilot/skills" }
        elseif (Test-Path "$UserHome/.agents") { "$UserHome/.agents/skills" }
        if (Test-Path "$UserHome/.gemini") { "$UserHome/.gemini/config/skills" }
    )
    if (-not $Target) { throw 'no assistant found (use -Target)' }
}

"clone: $Repo"
foreach ($folder in $Target) {
    $folder = [IO.Path]::GetFullPath($folder)
    if ((Resolve-RealPath $folder) -eq $skillsRoot) { throw "the target is the clone itself: $folder" }
    foreach ($skill in Get-ChildItem -LiteralPath $skillsRoot -Directory) {
        if (-not (Test-Path (Join-Path $skill.FullName 'SKILL.md'))) { continue }
        $source = $skill.FullName
        $dest = Join-Path $folder $skill.Name
        $item = Get-Item -LiteralPath $dest -Force -ErrorAction SilentlyContinue
        if (-not $item) {
            if ($Apply) { New-SkillLink $source $dest } else { "missing       $dest" }
        } elseif ($item.LinkType -in 'Junction', 'SymbolicLink') {
            if ((Resolve-RealPath $dest) -eq $source) { "ok            $dest" }
            elseif (Test-Wanted $dest) {
                $old = [string]@($item.Target)[0]
                Remove-SkillLink $dest
                try { New-SkillLink $source $dest }
                catch { New-Item -ItemType $item.LinkType -Path $dest -Target $old | Out-Null; throw }
            }
            else { "other-link    $dest -> $(@($item.Target)[0])" }
        } elseif (Test-Wanted $dest) {
            $name = (Get-Date -Format 'yyyyMMdd-HHmmss-fff') + '-' + (Split-Path (Split-Path $folder) -Leaf)
            $backup = Join-Path $UserHome ".skills-sync-backup/$name"
            New-Item -ItemType Directory -Force $backup | Out-Null
            Move-Item -LiteralPath $dest -Destination $backup
            try { New-SkillLink $source $dest }
            catch { Move-Item -LiteralPath (Join-Path $backup $skill.Name) -Destination $dest; throw }
            "moved         $dest -> $backup"
        } elseif ($item.PSIsContainer -and (Get-Content-Map $source) -eq (Get-Content-Map $item.FullName)) {
            "copy-same     $dest"
        } else {
            "copy-differs  $dest"
        }
    }
    foreach ($entry in Get-ChildItem -LiteralPath $folder -Force -ErrorAction SilentlyContinue) {
        if ($entry.LinkType -notin 'Junction', 'SymbolicLink') { continue }
        $to = [string]@($entry.Target)[0]
        if (-not $to.StartsWith($skillsRoot + [IO.Path]::DirectorySeparatorChar) -or (Test-Path -LiteralPath $to)) { continue }
        if (Test-Wanted $entry.FullName) { Remove-SkillLink $entry.FullName; "removed       $($entry.FullName)" }
        else { "stale         $($entry.FullName)" }
    }
}
