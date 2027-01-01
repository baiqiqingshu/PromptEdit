param([switch]$SkipSkillSync)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem

function Write-Package($path, $entries) {
    $stream = [IO.File]::Create($path)
    try {
        $zip = [IO.Compression.ZipArchive]::new($stream, [IO.Compression.ZipArchiveMode]::Create)
        try {
            foreach ($entry in $entries.GetEnumerator()) {
                [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $entry.Value, $entry.Key)
            }
        } finally { $zip.Dispose() }
    } finally { $stream.Dispose() }
    Get-FileHash -LiteralPath $path -Algorithm SHA256 | Format-List Algorithm, Hash, Path
}

Push-Location -LiteralPath $PSScriptRoot
try {
    $bin = Join-Path $PSScriptRoot 'build\bin'
    $config = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'wails.json') -Raw -Encoding UTF8 | ConvertFrom-Json
    $version = $config.info.productVersion
    if ([string]::IsNullOrWhiteSpace($version)) { throw 'Missing info.productVersion in wails.json.' }
    $package = Join-Path $bin "PromptEdit-v${version}-windows-amd64.zip"
    $skillPackage = Join-Path $bin "PromptEdit-Skill-v${version}-windows-amd64.zip"
    $skills = Join-Path $PSScriptRoot '.agents\skills'
    $files = [ordered]@{
        'PromptEdit.exe'             = Join-Path $bin 'PromptEdit.exe'
        'promptedit-cli.exe'         = Join-Path $bin 'promptedit-cli.exe'
        'README.md'                  = Join-Path $PSScriptRoot 'README.md'
        'DAWNUI-LICENSE.md'          = Join-Path $PSScriptRoot 'DAWNUI-LICENSE.md'
        'Install-Skill.ps1'          = Join-Path $PSScriptRoot 'Install-Skill.ps1'
    }
    # Only ship listed files, never local data or settings from either bin directory.
    $skillFiles = [ordered]@{
        'promptedit/SKILL.md'               = Join-Path $skills 'promptedit\SKILL.md'
        'promptedit/bin/PromptEdit.exe'     = $files['PromptEdit.exe']
        'promptedit/bin/promptedit-cli.exe' = $files['promptedit-cli.exe']
        'promptedit/DAWNUI-LICENSE.md'      = $files['DAWNUI-LICENSE.md']
    }
    foreach ($entry in $skillFiles.GetEnumerator()) {
        $files['skills/' + $entry.Key] = $entry.Value
    }

    if (((go env GOOS GOARCH) -join '/') -ne 'windows/amd64') {
        throw 'Set GOOS=windows and GOARCH=amd64 before packaging.'
    }
    # Do not use -clean: build/bin may contain unrelated files.
    wails build -trimpath -platform windows/amd64 -o PromptEdit.exe
    if ($LASTEXITCODE -ne 0) { throw 'Wails build failed.' }
    go build -trimpath -ldflags '-s -w' -o ($files['promptedit-cli.exe']) ./cmd/promptedit-cli
    if ($LASTEXITCODE -ne 0) { throw 'CLI build failed.' }

    foreach ($path in $files.Values) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing: $path" }
    }
    Write-Package $package $files
    Write-Package $skillPackage $skillFiles

    [void][IO.Directory]::CreateDirectory((Join-Path $skills 'promptedit\bin'))
    foreach ($entry in $skillFiles.GetEnumerator()) {
        if ($entry.Key -ne 'promptedit/SKILL.md') {
            [IO.File]::Copy($entry.Value, (Join-Path $skills $entry.Key), $true)
        }
    }

    if ($SkipSkillSync) { return }
    try {
        & ($files['Install-Skill.ps1']) -SyncOnly
    } catch {
        Write-Warning "Package created, but skill sync failed: $_"
    }
} finally {
    Pop-Location
}
