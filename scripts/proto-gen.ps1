#Requires -Version 5.1
# Regenerates protobuf Go code for every pokd proto package.
# Requires buf and protoc-gen-gocosmos on PATH:
#   go install github.com/bufbuild/buf/cmd/buf@latest
#   go install github.com/cosmos/gogoproto/protoc-gen-gocosmos@v1.7.2
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$chain = Join-Path $root "chain"
$env:Path = "$env:USERPROFILE\go\bin;$env:Path"

Push-Location $chain
try {
    if (Test-Path "build/proto") { Remove-Item -Recurse -Force "build/proto" }
    buf generate
    if ($LASTEXITCODE -ne 0) { throw "buf generate failed" }
    Get-ChildItem "build/proto/pokd" -Directory | ForEach-Object {
        $moduleName = $_.Name
        $src = Join-Path $_.FullName "v1"
        $dst = Join-Path "x" "$moduleName/types"
        if (-not (Test-Path $dst)) { New-Item -ItemType Directory -Force -Path $dst | Out-Null }
        Get-ChildItem "$src/*.pb.go" | ForEach-Object {
            Copy-Item $_.FullName (Join-Path $dst $_.Name) -Force
            Write-Host "Generated $dst/$($_.Name)"
        }
    }
} finally {
    Pop-Location
}
