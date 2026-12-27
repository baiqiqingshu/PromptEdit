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
$skill = Join-Path $target 'SKILL.md'
$record = Join-Path $target 'prompttree-install.json'
$source = Join-Path $PSScriptRoot '.agents\skills\prompttree\SKILL.md'
$cli = Join-Path $PSScriptRoot 'build\bin\prompttree-cli.exe'
if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
    $source = Join-Path $PSScriptRoot 'skills\prompttree\SKILL.md'
    $cli = Join-Path $PSScriptRoot 'prompttree-cli.exe'
}

function Skip-UnsafeInstall([string]$Reason) {
    $message = "PromptTree skill unchanged: $Reason ($target)"
    if ($SyncOnly) { Write-Warning $message } else { throw $message }
}

$installed = Test-Path -LiteralPath $target
if ($installed) {
    foreach ($path in @($target, $skill, $record)) {
        if (-not (Test-Path -LiteralPath $path) -or
            ((Get-Item -LiteralPath $path -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            Skip-UnsafeInstall 'unmanaged, incomplete or linked installation'
            return
        }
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
    $currentHash = (Get-FileHash -LiteralPath $skill -Algorithm SHA256).Hash
    if ($currentHash -ne $previous.sha256) {
        Skip-UnsafeInstall 'local changes to SKILL.md; back up and move the directory before reinstalling'
        return
    }
} elseif ($SyncOnly) {
    Write-Output 'PromptTree skill skipped: not installed.'
    return
}

foreach ($path in @($source, $cli)) {
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing: $path" }
}
$hash = (Get-FileHash -LiteralPath $source -Algorithm SHA256).Hash
if ($installed -and $currentHash -eq $hash -and
    $previous.sourceRoot -eq $PSScriptRoot -and $previous.cliPath -eq $cli) {
    Write-Output "PromptTree skill already current: $target"
    return
}

# Keep the executable beside the desktop app for portable storage.
$metadata = [ordered]@{
    format = 'PromptTree.Skill/1'
    sourceRoot = $PSScriptRoot
    cliPath = $cli
    sha256 = $hash
} | ConvertTo-Json
[void][IO.Directory]::CreateDirectory($target)
if (-not $installed -or $currentHash -ne $hash) {
    [IO.File]::Copy($source, $skill, $installed)
}
[IO.File]::WriteAllText($record, $metadata, [Text.Encoding]::UTF8)
Write-Output "PromptTree skill installed: $target"
Write-Output "CLI: $cli"
