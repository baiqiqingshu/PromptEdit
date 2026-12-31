# InstallRoot is the directory containing the prompttree skill directory.
[CmdletBinding()]
param(
    [ValidateNotNullOrEmpty()]
    [string]$InstallRoot = (Join-Path $env:USERPROFILE '.agents\skills'),
    [switch]$SyncOnly
)

$ErrorActionPreference = 'Stop'
$root = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallRoot)
$target = Join-Path $root 'prompttree'
$record = Join-Path $target 'prompttree-install.json'
$source = Join-Path $PSScriptRoot '.agents\skills\prompttree\SKILL.md'
$sourceBin = Join-Path $PSScriptRoot 'build\bin'
if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
    $source = Join-Path $PSScriptRoot 'skills\prompttree\SKILL.md'
    $sourceBin = $PSScriptRoot
}
$cli = Join-Path $sourceBin 'prompttree-cli.exe'
$files = @(
    @{ Name = 'SKILL.md'; Source = $source; Key = 'sha256' }
    @{ Name = 'bin\PromptTree.exe'; Source = Join-Path $sourceBin 'PromptTree.exe'; Key = 'appSha256' }
    @{ Name = 'bin\prompttree-cli.exe'; Source = $cli; Key = 'cliSha256' }
    @{ Name = 'DAWNUI-LICENSE.md'; Source = Join-Path $PSScriptRoot 'DAWNUI-LICENSE.md'; Key = 'licenseSha256' }
)

function Skip-UnsafeInstall([string]$Reason) {
    $message = "PromptTree skill unchanged: $Reason ($target)"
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

$directory = Get-InstallEntry $target
$installed = $null -ne $directory
if ($installed) {
    if (-not $directory.PSIsContainer -or (Test-LinkedEntry $directory)) {
        Skip-UnsafeInstall 'invalid or linked installation directory'
        return
    }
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
    if ($previous.format -cne 'PromptTree.Skill/1' -or
        $previous.sourceRoot -isnot [string] -or $previous.cliPath -isnot [string] -or
        $previous.sha256 -isnot [string]) {
        Skip-UnsafeInstall 'invalid installation record'
        return
    }
    if ($SyncOnly -and ($previous.sourceRoot -ne $PSScriptRoot -or $previous.cliPath -ne $cli)) {
        Write-Output 'PromptTree skill skipped: installed from another location.'
        return
    }
    $bin = Get-InstallEntry (Join-Path $target 'bin')
    if ($bin -and (-not $bin.PSIsContainer -or (Test-LinkedEntry $bin))) {
        Skip-UnsafeInstall 'invalid or linked bin directory'
        return
    }
    # Legacy records own only SKILL.md. Never adopt an untracked file.
    foreach ($file in $files) {
        $entry = Get-InstallEntry (Join-Path $target $file.Name)
        $key = $file.Key
        if (-not $entry -and -not $previous.PSObject.Properties[$key]) { continue }
        if (-not $entry -or $entry.PSIsContainer -or (Test-LinkedEntry $entry) -or
            $previous.$key -isnot [string]) {
            Skip-UnsafeInstall "missing, unmanaged or linked $($file.Name)"
            return
        }
        $file.Current = (Get-FileHash -LiteralPath $entry.FullName -Algorithm SHA256).Hash
        if ($file.Current -ne $previous.$key) {
            Skip-UnsafeInstall "local changes to $($file.Name); back up and move the directory before reinstalling"
            return
        }
    }
} elseif ($SyncOnly) {
    Write-Output 'PromptTree skill skipped: not installed.'
    return
}

# Keep the original CLI as the preferred path for portable storage.
$metadata = [ordered]@{
    format = 'PromptTree.Skill/1'
    sourceRoot = $PSScriptRoot
    cliPath = $cli
}
$pending = foreach ($file in $files) {
    $path = $file.Source
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing: $path" }
    $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash
    $metadata[$file.Key] = $hash
    if ($file.Current -ne $hash) { $file }
}
if ($installed -and -not $pending -and
    $previous.sourceRoot -eq $PSScriptRoot -and $previous.cliPath -eq $cli) {
    Write-Output "PromptTree skill already current: $target"
    return
}

[void][IO.Directory]::CreateDirectory((Join-Path $target 'bin'))
foreach ($file in $pending) {
    [IO.File]::Copy($file.Source, (Join-Path $target $file.Name), ($null -ne $file.Current))
}
[IO.File]::WriteAllText($record, ($metadata | ConvertTo-Json), [Text.Encoding]::UTF8)
Write-Output "PromptTree skill installed: $target"
Write-Output "CLI: $cli"
