#Requires -Version 5.1
<#
.SYNOPSIS
  POKD reproducible release build (gate E9): builds all binaries with
  deterministic flags and emits SHA256SUMS + a manifest.

.DESCRIPTION
  Builds pokdd, mobilegw, movclient, perctl, pokd-home with
  CGO_ENABLED=0, -trimpath, -buildvcs=false, ldflags "-s -w" and no embedded
  build timestamps, so the same source + toolchain produces identical hashes.
  Writes SHA256SUMS.txt (coreutils format) and manifest.json into the output
  directory. Use -Verify to recompute hashes against an existing output dir.

  Honest scope: reproducibility holds for the same OS/arch/Go version. Binaries
  are NOT committed (chain/build is git-ignored); CI uploads them as artifacts.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts/build-release.ps1 -Version 0.1.0
  powershell -ExecutionPolicy Bypass -File scripts/build-release.ps1 -Version 0.1.0 -Verify
#>
param(
    [string]$Version = "0.1.0",
    [switch]$Verify
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$outDir = Join-Path $root "chain\build\release\v$Version"

$goos = (& go env GOOS).Trim()
$goarch = (& go env GOARCH).Trim()
$goVersion = (& go version).Trim()
$suffix = if ($goos -eq "windows") { ".exe" } else { "" }

function Get-ReleaseFiles {
    return @(
        @{ Name = "pokdd"; Dir = "chain"; Pkg = "./cmd/pokdd" },
        @{ Name = "mobilegw"; Dir = "chain"; Pkg = "./cmd/mobilegw" },
        @{ Name = "movclient"; Dir = "chain"; Pkg = "./cmd/movclient" },
        @{ Name = "perctl"; Dir = "chain"; Pkg = "./cmd/perctl" },
        @{ Name = "reconcilectl"; Dir = "chain"; Pkg = "./cmd/reconcilectl" },
        @{ Name = "pokd-home"; Dir = "node\home"; Pkg = "./cmd/pokd-home" }
    )
}
function Get-BinaryName([string]$Name) { return "$Name-$goos-$goarch$suffix" }

if ($Verify) {
    $sumsPath = Join-Path $outDir "SHA256SUMS.txt"
    if (-not (Test-Path $sumsPath)) { throw "no SHA256SUMS.txt in $outDir" }
    $failures = 0
    foreach ($line in (Get-Content $sumsPath)) {
        if ($line -notmatch '^([0-9a-f]{64})\s+(.+)$') { continue }
        $expected = $Matches[1]; $file = $Matches[2]
        $path = Join-Path $outDir $file
        if (-not (Test-Path $path)) { Write-Host "MISSING $file"; $failures++; continue }
        $actual = (Get-FileHash -Algorithm SHA256 -Path $path).Hash.ToLower()
        if ($actual -ne $expected) { Write-Host "MISMATCH $file expected=$expected actual=$actual"; $failures++ }
        else { Write-Host "OK $file" }
    }
    if ($failures -gt 0) { throw "verification failed with $failures problem(s)" }
    Write-Host "RELEASE_VERIFY_PASS ($outDir)"
    return
}

New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$env:CGO_ENABLED = "0"
$env:GOFLAGS = "-buildvcs=false"

$files = @()
foreach ($f in (Get-ReleaseFiles)) {
    $binName = Get-BinaryName $f.Name
    $outPath = Join-Path $outDir $binName
    Push-Location (Join-Path $root $f.Dir)
    try {
        go build -trimpath -ldflags "-s -w" -o $outPath $f.Pkg
        if ($LASTEXITCODE -ne 0) { throw "build failed for $($f.Name)" }
    } finally {
        Pop-Location
    }
    $hash = (Get-FileHash -Algorithm SHA256 -Path $outPath).Hash.ToLower()
    $size = (Get-Item $outPath).Length
    $files += @{ name = $binName; sha256 = $hash; size = $size }
    Write-Host "built $binName sha256=$hash size=$size"
}

$files | ForEach-Object { "$($_.sha256)  $($_.name)" } | Set-Content -Path (Join-Path $outDir "SHA256SUMS.txt") -Encoding ASCII

$commit = ""
try { $commit = (& git -C $root rev-parse HEAD).Trim() } catch { }
$manifest = [ordered]@{
    version   = $Version
    gitCommit = $commit
    goVersion = $goVersion
    goos      = $goos
    goarch    = $goarch
    builtAt   = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
    flags     = "CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags=-s,-w"
    files     = $files
}
$manifest | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $outDir "manifest.json") -Encoding UTF8
Write-Host "RELEASE_BUILD_OK version=$Version commit=$commit out=$outDir"
Write-Host "Verify with: scripts/build-release.ps1 -Version $Version -Verify"
