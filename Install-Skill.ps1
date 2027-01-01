# InstallRoot is the directory containing the promptedit skill directory.
[CmdletBinding()]
param(
    [ValidateNotNullOrEmpty()]
    [string]$InstallRoot = (Join-Path $env:USERPROFILE '.agents\skills'),
    [switch]$SyncOnly
)

$ErrorActionPreference = 'Stop'
$root = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallRoot)
$target = Join-Path $root 'promptedit'
$legacy = Join-Path $root 'prompttree'
$source = Join-Path $PSScriptRoot '.agents\skills\promptedit\SKILL.md'
$sourceBin = Join-Path $PSScriptRoot 'build\bin'
if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
    $source = Join-Path $PSScriptRoot 'skills\promptedit\SKILL.md'
    $sourceBin = $PSScriptRoot
}
$cli = Join-Path $sourceBin 'promptedit-cli.exe'
$files = @(
    @{ Name = 'SKILL.md'; Source = $source; Key = 'sha256' }
    @{ Name = 'bin\PromptEdit.exe'; Legacy = 'bin\PromptTree.exe'; Source = Join-Path $sourceBin 'PromptEdit.exe'; Key = 'appSha256' }
    @{ Name = 'bin\promptedit-cli.exe'; Legacy = 'bin\prompttree-cli.exe'; Source = $cli; Key = 'cliSha256' }
    @{ Name = 'DAWNUI-LICENSE.md'; Source = Join-Path $PSScriptRoot 'DAWNUI-LICENSE.md'; Key = 'licenseSha256' }
)

function Skip-UnsafeInstall([string]$Reason) {
    $message = "PromptEdit skill unchanged: $Reason ($target)"
    if ($SyncOnly) { Write-Warning $message } else { throw $message }
}

# Enumerate the parent so a dangling link is not mistaken for a free path.
function Get-InstallEntry([string]$Path) {
    $parent = [IO.Path]::GetDirectoryName($Path)
    $name = [IO.Path]::GetFileName($Path)
    if ([IO.Directory]::Exists($parent)) {
        Get-ChildItem -LiteralPath $parent -Force -Filter $name | Where-Object { $_.Name -eq $name }
    }
}

function Test-LinkedEntry($Entry) {
    return ($Entry.Attributes -band [IO.FileAttributes]::ReparsePoint) -or ($Entry.LinkType -eq 'HardLink')
}

function Test-SameSource {
    $expectedCli = $cli
    if ($migrating) { $expectedCli = Join-Path $sourceBin 'prompttree-cli.exe' }
    if ($previous.sourceRoot -eq $PSScriptRoot) { return $previous.cliPath -eq $expectedCli }

    # Also accept a renamed checkout, never a second copy or a dangling link.
    if ([IO.Path]::GetFileName($PSScriptRoot) -ne 'PromptEdit') { return $false }
    $oldRoot = Join-Path ([IO.Path]::GetDirectoryName($PSScriptRoot)) 'PromptTree'
    return $previous.sourceRoot -eq $oldRoot -and
        $previous.cliPath -eq ($oldRoot + $expectedCli.Substring($PSScriptRoot.Length)) -and
        -not (Get-InstallEntry $oldRoot)
}

$rootInfo = [IO.DirectoryInfo]::new($root)
if ($rootInfo.Exists -and (Test-LinkedEntry $rootInfo)) {
    Skip-UnsafeInstall 'linked installation root'
    return
}
$directory = Get-InstallEntry $target
$oldDirectory = Get-InstallEntry $legacy
$migrating = $null -ne $oldDirectory
$current = $target
$format = 'PromptEdit.Skill/1'
$manifest = @{ Name = 'promptedit-install.json'; Key = 'record' }
if ($migrating) {
    if ($directory) {
        Skip-UnsafeInstall 'both prompttree and promptedit exist'
        return
    }
    $current = $legacy
    $directory = $oldDirectory
    $format = 'PromptTree.Skill/1'
    $manifest.Legacy = 'prompttree-install.json'
}
$installed = $null -ne $directory
if ($installed) {
    if (-not $directory.PSIsContainer -or (Test-LinkedEntry $directory)) {
        Skip-UnsafeInstall 'invalid or linked installation directory'
        return
    }
    $bin = Get-InstallEntry (Join-Path $current 'bin')
    if ($bin -and (-not $bin.PSIsContainer -or (Test-LinkedEntry $bin))) {
        Skip-UnsafeInstall 'invalid or linked bin directory'
        return
    }
    foreach ($file in ($files + $manifest)) {
        $file.Original = $file.Name
        if ($migrating -and $file.Legacy) {
            if (Get-InstallEntry (Join-Path $current $file.Name)) {
                Skip-UnsafeInstall "conflicting $($file.Name)"
                return
            }
            $file.Original = $file.Legacy
        }
    }
    $record = Join-Path $current $manifest.Original
    $entry = Get-InstallEntry $record
    if (-not $entry -or $entry.PSIsContainer -or (Test-LinkedEntry $entry)) {
        Skip-UnsafeInstall 'unmanaged, incomplete or linked installation'
        return
    }
    try {
        $previous = Get-Content -LiteralPath $record -Raw -Encoding UTF8 | ConvertFrom-Json
    } catch {
        Skip-UnsafeInstall 'unreadable installation record'
        return
    }
    if ($previous.format -isnot [string] -or $previous.format -cne $format -or
        $previous.sourceRoot -isnot [string] -or $previous.cliPath -isnot [string] -or
        [string]::IsNullOrWhiteSpace($previous.sourceRoot) -or [string]::IsNullOrWhiteSpace($previous.cliPath) -or
        $previous.sha256 -isnot [string]) {
        Skip-UnsafeInstall 'invalid installation record'
        return
    }
    if ($SyncOnly -and -not (Test-SameSource)) {
        Write-Output 'PromptEdit skill skipped: installed from another location.'
        return
    }
    # Legacy records own only SKILL.md. Never adopt an untracked file.
    foreach ($file in $files) {
        $entry = Get-InstallEntry (Join-Path $current $file.Original)
        $key = $file.Key
        if (-not $entry -and -not $previous.PSObject.Properties[$key]) { continue }
        if (-not $entry -or $entry.PSIsContainer -or (Test-LinkedEntry $entry) -or
            $previous.$key -isnot [string]) {
            Skip-UnsafeInstall "missing, unmanaged or linked $($file.Original)"
            return
        }
        $file.Current = (Get-FileHash -LiteralPath $entry.FullName -Algorithm SHA256).Hash
        if ($file.Current -ne $previous.$key) {
            Skip-UnsafeInstall "local changes to $($file.Original); back up and move the directory before reinstalling"
            return
        }
    }
} elseif ($SyncOnly) {
    Write-Output 'PromptEdit skill skipped: not installed.'
    return
}

# Keep the original CLI as the preferred path for portable storage.
$metadata = [ordered]@{
    format = 'PromptEdit.Skill/1'
    sourceRoot = $PSScriptRoot
    cliPath = $cli
}
$pending = @(foreach ($file in $files) {
    $path = $file.Source
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing: $path" }
    $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash
    $metadata[$file.Key] = $hash
    if ($file.Current -ne $hash -or $file.Original -ne $file.Name) { $file }
})
if ($installed -and -not $migrating -and -not $pending -and
    $previous.sourceRoot -eq $PSScriptRoot -and $previous.cliPath -eq $cli) {
    Write-Output "PromptEdit skill already current: $target"
    return
}

# Stage on the same volume so each move refuses to overwrite an unexpected file.
$stage = Join-Path $root ([IO.Path]::GetRandomFileName())
[void][IO.Directory]::CreateDirectory($root)
[void](New-Item -ItemType Directory -Path $stage)
$manifest.Current = $installed
$pending += $manifest
$undo = [Collections.Stack]::new()
function Move-InstallFile($from, $to) {
    [IO.File]::Move($from, $to)
    $undo.Push(@{ From = $to; To = $from })
}
try {
    foreach ($file in $pending) {
        $file.Staged = Join-Path $stage $file.Key
        $file.Backup = $file.Staged + '.old'
        if ($file.Source) {
            [IO.File]::Copy($file.Source, $file.Staged)
        } else {
            [IO.File]::WriteAllText($file.Staged, ($metadata | ConvertTo-Json), [Text.Encoding]::UTF8)
        }
    }
    [void][IO.Directory]::CreateDirectory((Join-Path $current 'bin'))
    foreach ($file in $pending) {
        if ($file.Current) {
            Move-InstallFile (Join-Path $current $file.Original) $file.Backup
        }
        Move-InstallFile $file.Staged (Join-Path $current $file.Name)
    }
    # Move the directory intact, including portable data and unrelated files.
    if ($migrating) { [IO.Directory]::Move($current, $target) }
    $undo.Clear()
} catch {
    while ($undo.Count) {
        $move = $undo.Peek()
        [IO.File]::Move($move.From, $move.To)
        [void]$undo.Pop()
    }
    throw
} finally {
    if ($undo.Count) {
        Write-Warning "Rollback incomplete; recover files from $stage"
    } else {
        foreach ($file in $pending) {
            if ($file.Staged) {
                [IO.File]::Delete($file.Staged)
                [IO.File]::Delete($file.Backup)
            }
        }
        [IO.Directory]::Delete($stage)
    }
}
Write-Output "PromptEdit skill installed: $target"
Write-Output "CLI: $cli"
