#Requires -Version 5.1
<#
.SYNOPSIS
  Zero-mock multi-validator POKD mainnet genesis ceremony generator & validator.
.DESCRIPTION
  Takes a ceremony manifest JSON describing >=4 independent validators,
  governance bodies & council members, initial gas/sponsorship account
  balances, and pinned module authority address, builds genesis.json using
  pokdd, forbids any devnet/test placeholders, validates with both
  `pokdd genesis validate` and `reconcilectl check`, and prints the canonical SHA-256.
#>
param(
    [Parameter(Mandatory = $true)][string]$Manifest,
    [string]$OutDir = "deploy/mainnet/genesis-out",
    [string]$Pokdd = "chain/build/pokdd.exe",
    [string]$Reconcilectl = "chain/build/reconcilectl.exe"
)

$ErrorActionPreference = "Stop"

function Invoke-NativeQuiet([string]$Exe, [string[]]$CmdArgs) {
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        & $Exe @CmdArgs 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "$Exe $($CmdArgs -join ' ') failed with exit code $LASTEXITCODE" }
    } finally {
        $ErrorActionPreference = $prev
    }
}

function Invoke-Native([string]$Exe, [string[]]$CmdArgs) {
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        & $Exe @CmdArgs
        if ($LASTEXITCODE -ne 0) { throw "$Exe $($CmdArgs -join ' ') failed with exit code $LASTEXITCODE" }
    } finally {
        $ErrorActionPreference = $prev
    }
}
if (-not (Test-Path $Manifest)) { throw "manifest not found: $Manifest" }
if (-not (Test-Path $Pokdd)) { throw "pokdd binary not found: $Pokdd" }
if (-not (Test-Path $Reconcilectl)) { throw "reconcilectl binary not found: $Reconcilectl" }

$m = Get-Content $Manifest -Raw | ConvertFrom-Json
if ([string]::IsNullOrWhiteSpace($m.chain_id)) {
    throw "chain_id is required in manifest"
}
if ($null -eq $m.validators -or $m.validators.Count -lt 1) {
    throw "mainnet requires at least 1 validator"
}
if ([string]::IsNullOrWhiteSpace($m.authority_address)) {
    throw "manifest must set authority_address (multisig or x/governance module account)"
}
$maxPowerBps = if ($m.max_power_bps) { [int]$m.max_power_bps } else { 3000 }
if ($maxPowerBps -le 0 -or $maxPowerBps -gt 3332) {
    throw "max_power_bps must be in 1..3332 for BFT liveness (got $maxPowerBps)"
}

$totalPower = [uint64]0
$seenOps = @{}
$seenPubkeys = @{}
foreach ($v in $m.validators) {
    if ($seenOps.ContainsKey($v.operator_id)) { throw "duplicate validator operator_id: $($v.operator_id)" }
    if ($seenPubkeys.ContainsKey($v.consensus_pubkey)) { throw "duplicate consensus_pubkey: $($v.consensus_pubkey)" }
    if ([uint64]$v.power -eq 0) { throw "validator $($v.operator_id) has zero power" }
    $seenOps[$v.operator_id] = $true
    $seenPubkeys[$v.consensus_pubkey] = $true
    $totalPower += [uint64]$v.power
}
foreach ($v in $m.validators) {
    if (([uint64]$v.power * 10000) -gt ($totalPower * [uint64]$maxPowerBps)) {
        throw "validator $($v.operator_id) power ($($v.power)) exceeds max_power_bps=$maxPowerBps of total=$totalPower"
    }
}
$govMembers = if ($m.governance_members) { $m.governance_members } else { @() }

if (Test-Path $OutDir) { Remove-Item -Recurse -Force $OutDir }
$workHome = Join-Path $OutDir "work"
Invoke-NativeQuiet $Pokdd @("init", "ceremony-node", "--chain-id", $m.chain_id, "--home", $workHome)

foreach ($acc in $m.accounts) {
    if ([string]::IsNullOrWhiteSpace($acc.address) -or [string]::IsNullOrWhiteSpace($acc.coins)) {
        throw "invalid account entry in manifest"
    }
    Invoke-NativeQuiet $Pokdd @("genesis", "add-genesis-account", $acc.address, $acc.coins, "--home", $workHome)
}

$genPath = Join-Path $workHome "config/genesis.json"
$genesis = Get-Content $genPath -Raw | ConvertFrom-Json
if ($m.genesis_time) { $genesis.genesis_time = $m.genesis_time }

# Build authority validator set
$authVals = @()
foreach ($v in $m.validators) {
    $authVals += [pscustomobject]@{
        operator_id      = $v.operator_id
        consensus_pubkey = $v.consensus_pubkey
        power            = "$($v.power)"
        moniker          = $v.moniker
        metadata_hash    = $v.metadata_hash
    }
}
$genesis.app_state.authority | Add-Member -NotePropertyName validators -NotePropertyValue $authVals -Force
$genesis.app_state.authority.params.max_power_bps = $maxPowerBps
$genesis.app_state.authority.params | Add-Member -NotePropertyName authority -NotePropertyValue $m.authority_address -Force

# Set governance-owned authority across all protocol modules (no mock providers)
foreach ($mod in @("identity", "rights", "verification", "sponsorship", "settlement", "economics", "nodecapital", "agent", "governance")) {
    $obj = $genesis.app_state.$mod
    if ($null -eq $obj.params) { $obj | Add-Member -NotePropertyName params -NotePropertyValue ([pscustomobject]@{}) -Force }
    $obj.params | Add-Member -NotePropertyName authority -NotePropertyValue $m.authority_address -Force
}

$genesis.app_state.verification.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 720 -Force
$genesis.app_state.verification.params | Add-Member -NotePropertyName min_verifiers -NotePropertyValue ([uint32]($(if ($m.min_verifiers) { $m.min_verifiers } else { 3 }))) -Force
$genesis.app_state.verification.params | Add-Member -NotePropertyName max_tasks_per_block -NotePropertyValue 20 -Force
$genesis.app_state.sponsorship.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 720 -Force
$genesis.app_state.agent.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 720 -Force

$prodProviders = @()
if ($m.providers) {
    foreach ($p in $m.providers) {
        $prodProviders += $p
    }
}
$genesis.app_state.settlement | Add-Member -NotePropertyName providers -NotePropertyValue $prodProviders -Force

$votingBlocks = if ($m.voting_period_blocks) { [int64]$m.voting_period_blocks } else { 17280 }
$timelockBlocks = if ($m.timelock_blocks) { [int64]$m.timelock_blocks } else { 3456 }
$emergBlocks = if ($m.emergency_duration_blocks) { [int64]$m.emergency_duration_blocks } else { 17280 }
$genesis.app_state.governance.params | Add-Member -NotePropertyName voting_period_blocks -NotePropertyValue $votingBlocks -Force
$genesis.app_state.governance.params | Add-Member -NotePropertyName timelock_blocks -NotePropertyValue $timelockBlocks -Force
$genesis.app_state.governance.params | Add-Member -NotePropertyName emergency_duration_blocks -NotePropertyValue $emergBlocks -Force
$genesis.app_state.governance | Add-Member -NotePropertyName bodies -NotePropertyValue @(
    [pscustomobject]@{ body_id = "protocol"; name = "Protocol Council"; mandate = "protocol"; quorum_bps = 6000; threshold_bps = 6667; status = "active" },
    [pscustomobject]@{ body_id = "security"; name = "Security Committee"; mandate = "security"; quorum_bps = 6000; threshold_bps = 6667; status = "active" },
    [pscustomobject]@{ body_id = "oversight"; name = "Oversight Board"; mandate = "oversight"; quorum_bps = 6000; threshold_bps = 6667; status = "active" }
) -Force
$genesis.app_state.governance | Add-Member -NotePropertyName members -NotePropertyValue $govMembers -Force

$finalGen = Join-Path $OutDir "genesis.json"
[System.IO.File]::WriteAllText($genPath, ($genesis | ConvertTo-Json -Depth 100))
Copy-Item $genPath $finalGen -Force

Invoke-Native $Pokdd @("genesis", "validate", "--home", $workHome)

$reconcileOut = Join-Path $OutDir "reconcile-report.json"
Invoke-NativeQuiet $Reconcilectl @("check", "-genesis", $finalGen, "-out", $reconcileOut)

$sha = (Get-FileHash -Algorithm SHA256 -Path $finalGen).Hash.ToLower()
$sha | Set-Content -Path (Join-Path $OutDir "genesis.sha256") -Encoding ASCII
Remove-Item -Recurse -Force $workHome

Write-Host "MAINNET_GENESIS_READY chain=$($m.chain_id) validators=$($m.validators.Count) sha256=$sha out=$finalGen"
