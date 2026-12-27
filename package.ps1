$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem

Push-Location -LiteralPath $PSScriptRoot
try {
    $bin = Join-Path $PSScriptRoot 'build\bin'
    $config = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'wails.json') -Raw -Encoding UTF8 | ConvertFrom-Json
    $version = $config.info.productVersion
    if ([string]::IsNullOrWhiteSpace($version)) { throw 'Missing info.productVersion in wails.json.' }
    $package = Join-Path $bin "PromptTree-v${version}-windows-amd64.zip"
    $files = [ordered]@{
        'PromptTree.exe'             = Join-Path $bin 'PromptTree.exe'
        'prompttree-cli.exe'         = Join-Path $bin 'prompttree-cli.exe'
        'README.md'                  = Join-Path $PSScriptRoot 'README.md'
        'DAWNUI-LICENSE.md'          = Join-Path $PSScriptRoot 'DAWNUI-LICENSE.md'
        'Install-Skill.ps1'          = Join-Path $PSScriptRoot 'Install-Skill.ps1'
        'skills/prompttree/SKILL.md' = Join-Path $PSScriptRoot '.agents\skills\prompttree\SKILL.md'
    }

    if (((go env GOOS GOARCH) -join '/') -ne 'windows/amd64') {
        throw 'Set GOOS=windows and GOARCH=amd64 before packaging.'
    }
    # Do not use -clean: build/bin may contain unrelated files.
    wails build -platform windows/amd64 -o PromptTree.exe
    if ($LASTEXITCODE -ne 0) { throw 'Wails build failed.' }
    go build -o ($files['prompttree-cli.exe']) ./cmd/prompttree-cli
    if ($LASTEXITCODE -ne 0) { throw 'CLI build failed.' }

    foreach ($path in $files.Values) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing: $path" }
    }
    $stream = [IO.File]::Create($package)
    try {
        $zip = [IO.Compression.ZipArchive]::new($stream, [IO.Compression.ZipArchiveMode]::Create)
        try {
            foreach ($entry in $files.GetEnumerator()) {
                [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $entry.Value, $entry.Key)
            }
        } finally { $zip.Dispose() }
    } finally { $stream.Dispose() }

    Get-FileHash -LiteralPath $package -Algorithm SHA256 | Format-List Algorithm, Hash, Path
    try {
        & ($files['Install-Skill.ps1']) -SyncOnly
    } catch {
        Write-Warning "Package created, but skill sync failed: $_"
    }
} finally {
    Pop-Location
}
