#Requires -Version 5.1
<#
.SYNOPSIS
  POKD authority key-ceremony REHEARSAL (local simulation only).

.DESCRIPTION
  Generates three independent holder keys and derives a 2-of-3 multisig
  authority address, printing a ceremony transcript. Purpose: prove the
  mechanics (key generation, multisig address derivation, threshold signing
  readiness) work before a real ceremony.

  HONESTY BOUNDARY: this is a local rehearsal with test-keyring keys on one
  machine. It does NOT close gate C1 (multi-party authority keys). A real
  ceremony requires independent human holders, air-gapped signing, verified
  backups, and a governance-executed authority rotation on a public network.
  Nothing generated here may be used for real authority.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts/key-ceremony-rehearsal.ps1
#>
$ErrorActionPreference = "Continue"
$root = Split-Path -Parent $PSScriptRoot
$pokdd = Join-Path $root "chain\build\pokdd.exe"
$dir = Join-Path $root "chain\build\ceremony-rehearsal"
$env:Path = [System.Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [System.Environment]::GetEnvironmentVariable('Path','User')

if (-not (Test-Path $pokdd)) {
    Push-Location (Join-Path $root "chain")
    try { go build -o build/pokdd.exe ./cmd/pokdd } finally { Pop-Location }
}
if (Test-Path $dir) { Remove-Item -Recurse -Force $dir }
New-Item -ItemType Directory -Force -Path $dir | Out-Null

Write-Host "=== POKD authority key ceremony REHEARSAL (local simulation) ==="
Write-Host "date: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"
Write-Host "threshold: 2-of-3 multisig"

$holders = @("holder1", "holder2", "holder3")
$addrs = @()
foreach ($h in $holders) {
    & $pokdd keys add $h --keyring-backend test --home $dir *>$null
    $addr = (& $pokdd keys show $h -a --keyring-backend test --home $dir).Trim()
    $addrs += $addr
    Write-Host "holder $h address: $addr"
}

$multi = (& $pokdd keys add authority-multisig --multisig ($holders -join ",") --multisig-threshold 2 --keyring-backend test --home $dir 2>$null | Out-String).Trim()
$multiAddr = (& $pokdd keys show authority-multisig -a --keyring-backend test --home $dir).Trim()
Write-Host "multisig authority address (2-of-3): $multiAddr"

# Deterministic re-derivation check: same members + threshold => same address.
$multi2 = (& $pokdd keys add authority-multisig-check --multisig ($holders -join ",") --multisig-threshold 2 --keyring-backend test --home $dir 2>$null | Out-String).Trim()
$multiAddr2 = (& $pokdd keys show authority-multisig-check -a --keyring-backend test --home $dir).Trim()
if ($multiAddr -ne $multiAddr2) { throw "multisig re-derivation mismatch: $multiAddr vs $multiAddr2" }
Write-Host "re-derivation check: OK (deterministic)"

Write-Host ""
Write-Host "Real-ceremony checklist (NOT executed here):"
Write-Host " [ ] Independent holders generate keys on their own air-gapped machines"
Write-Host " [ ] Addresses exchanged out-of-band and verified against fingerprint channel"
Write-Host " [ ] Each holder verifies multisig address independently"
Write-Host " [ ] Backup verification (restore from seed in isolated env) by each holder"
Write-Host " [ ] Public transcript published (addresses, threshold, date, witnesses)"
Write-Host " [ ] Governance proposal rotates x/authority authority to the multisig address"
Write-Host " [ ] Old single authority revoked/stepped down; devnet key destroyed"
Write-Host ""
Write-Host "KEY_CEREMONY_REHEARSAL_PASS (simulation only; gate C1 remains BLOCKED until a real multi-party ceremony)"
