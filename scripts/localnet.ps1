#Requires -Version 5.1
<#
.SYNOPSIS
  POKD local devnet manager (tokenless, no staking).

.DESCRIPTION
  Initializes a multi-validator CometBFT network with a static validator set
  defined in genesis. There is no gentx, no bond, and no native asset purchase.

.PARAMETER Action
  init    wipe and recreate node homes + shared genesis
  start   start the nodes from existing homes
  stop    stop nodes recorded in node.pid files
  test    init, start, assert block production + validator set, stop
  restart stop then start

.EXAMPLE
  pwsh scripts/localnet.ps1 -Action test
#>
param(
    [int]$Nodes = 4,
    [string]$ChainId = "pokd-localnet-1",
    [ValidateSet("init", "start", "stop", "test", "authority-test", "per-test", "gov-test", "home-test", "webhook-test", "e2e-test", "export-test", "load-test", "restart")]
    [string]$Action = "test"
)

$ErrorActionPreference = "Stop"

$script:Root = Split-Path -Parent $PSScriptRoot
$script:ChainDir = Join-Path $script:Root "chain"
$script:NetDir = Join-Path $script:ChainDir "build/localnet"
$script:Binary = Join-Path $script:ChainDir "build/pokdd.exe"
$script:Perctl = Join-Path $script:ChainDir "build/perctl.exe"
$script:Denom = "upokd"
$script:GenesisAmount = "1000000000$($script:Denom)"

function Invoke-Pokdd {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$CmdArgs)
    # Use .NET Process directly: PowerShell 5.1 turns native stderr into a
    # terminating error under ErrorActionPreference=Stop.
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $script:Binary
    $psi.Arguments = ($CmdArgs | ForEach-Object { '"' + ($_ -replace '"', '\"') + '"' }) -join ' '
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $proc = [System.Diagnostics.Process]::Start($psi)
    $out = $proc.StandardOutput.ReadToEnd()
    $err = $proc.StandardError.ReadToEnd()
    $proc.WaitForExit()
    if ($err) {
        $kept = @($err -split "`r?`n" | Where-Object { $_ -and $_ -notmatch 'WARNING: sonic/ast' })
        if ($kept.Count -gt 0) { Write-Host ($kept -join "`n") }
    }
    if ($proc.ExitCode -ne 0) { throw "pokdd $($CmdArgs -join ' ') failed with exit code $($proc.ExitCode)" }
    return $out
}

function Get-NodeHome([int]$Index) { Join-Path $script:NetDir "node$Index" }

function Get-Port([int]$Index, [int]$Base) { $Base + ($Index * 100) }

function Replace-Literal {
    param([string]$Path, [string]$Old, [string]$New)
    $text = [System.IO.File]::ReadAllText($Path)
    if (-not $text.Contains($Old)) { throw "expected '$Old' in $Path" }
    [System.IO.File]::WriteAllText($Path, $text.Replace($Old, $New))
}

function Initialize-Network {
    if (-not (Test-Path $script:Binary)) {
        Push-Location $script:ChainDir
        try { go build -o build/pokdd.exe ./cmd/pokdd } finally { Pop-Location }
    }

    if (Test-Path $script:NetDir) { Remove-Item -Recurse -Force $script:NetDir }
    New-Item -ItemType Directory -Force -Path $script:NetDir | Out-Null

    $accounts = @()
    $nodeIds = @()

    for ($i = 0; $i -lt $Nodes; $i++) {
        $nodeHome = Get-NodeHome $i
        Invoke-Pokdd init "node$i" --chain-id $ChainId --home $nodeHome | Out-Null
        Invoke-Pokdd keys add validator --keyring-backend test --home $nodeHome | Out-Null
        $accounts += (Invoke-Pokdd keys show validator -a --keyring-backend test --home $nodeHome).Trim()
        $nodeIds += (Invoke-Pokdd comet show-node-id --home $nodeHome).Trim()

        $rpc = Get-Port $i 26657
        $p2p = Get-Port $i 26656
        $proxy = Get-Port $i 26658
        $grpc = Get-Port $i 9090

        $cfg = Join-Path $nodeHome "config/config.toml"
        Replace-Literal $cfg 'proxy_app = "tcp://127.0.0.1:26658"' "proxy_app = `"tcp://127.0.0.1:$proxy`""
        Replace-Literal $cfg 'laddr = "tcp://127.0.0.1:26657"' "laddr = `"tcp://127.0.0.1:$rpc`""
        Replace-Literal $cfg 'laddr = "tcp://0.0.0.0:26656"' "laddr = `"tcp://0.0.0.0:$p2p`""
        # pprof binds a fixed port and failure is fatal; disable it on a devnet.
        Replace-Literal $cfg 'pprof_laddr = "localhost:6060"' 'pprof_laddr = ""'
        # All devnet nodes share 127.0.0.1; allow multiple connections from it.
        Replace-Literal $cfg 'allow_duplicate_ip = false' 'allow_duplicate_ip = true'
        Replace-Literal $cfg 'addr_book_strict = true' 'addr_book_strict = false'
        $appCfg = Join-Path $nodeHome "config/app.toml"
        Replace-Literal $appCfg 'address = "localhost:9090"' "address = `"localhost:$grpc`""
        # IAVL fast-node migration corrupts versioned roots for entirely empty stores
        # (e.g. feegrant before its first write), breaking historical queries.
        Replace-Literal $appCfg 'iavl-disable-fastnode = false' 'iavl-disable-fastnode = true'
    }

    # Persistent peers (full mesh, localhost).
    for ($i = 0; $i -lt $Nodes; $i++) {
        $peers = @()
        for ($j = 0; $j -lt $Nodes; $j++) {
            if ($i -ne $j) { $peers += "$($nodeIds[$j])@127.0.0.1:$(Get-Port $j 26656)" }
        }
        $cfg = Join-Path (Get-NodeHome $i) "config/config.toml"
        Replace-Literal $cfg 'persistent_peers = ""' "persistent_peers = `"$($peers -join ',')`""
    }

    # Genesis accounts on node0.
    $node0 = Get-NodeHome 0
    foreach ($account in $accounts) {
        Invoke-Pokdd genesis add-genesis-account $account $script:GenesisAmount --home $node0 | Out-Null
    }

    # The validator set lives in x/authority genesis, not in CometBFT genesis.
    # InitChain returns it as validator updates. No gentx and no staking exist.
    $genPath = Join-Path $node0 "config/genesis.json"
    $genesis = Get-Content $genPath -Raw | ConvertFrom-Json
    $authorityValidators = @()
    for ($i = 0; $i -lt $Nodes; $i++) {
        $pv = Get-Content (Join-Path (Get-NodeHome $i) "config/priv_validator_key.json") -Raw | ConvertFrom-Json
        $authorityValidators += [pscustomobject]@{
            operator_id      = "did:pokd:local-op$i"
            consensus_pubkey = $pv.pub_key.value
            power            = "1"
            moniker          = "node$i"
            metadata_hash    = ""
        }
    }
    $genesis.app_state.authority | Add-Member -NotePropertyName validators -NotePropertyValue $authorityValidators -Force
    $genesis.app_state.authority.params.max_power_bps = 3000
    # Bootstrap authority: node0's account. Later replaced by governance.
    $genesis.app_state.authority.params | Add-Member -NotePropertyName authority -NotePropertyValue $accounts[0] -Force

    # Identity: one local issuer and one holder, both controlled by node0.
    $genesis.app_state.identity.params | Add-Member -NotePropertyName authority -NotePropertyValue $accounts[0] -Force
    $genesis.app_state.identity | Add-Member -NotePropertyName issuers -NotePropertyValue @([pscustomobject]@{
            did                  = "did:pokd:local-issuer"
            name                 = "Local Issuer"
            jurisdiction         = "CH"
            profiles             = @("core", "contract")
            controller_addresses = @($accounts[0])
            status               = "active"
            legal_doc_hash       = ""
        }) -Force
    $genesis.app_state.identity | Add-Member -NotePropertyName parties -NotePropertyValue @([pscustomobject]@{
            did                  = "did:pokd:local-holder"
            controller_addresses = @($accounts[0])
        }) -Force

    # Rights authority (governance/bootstrap).
    $genesis.app_state.rights.params | Add-Member -NotePropertyName authority -NotePropertyValue $accounts[0] -Force

    # Verification network parameters.
    $genesis.app_state.verification.params | Add-Member -NotePropertyName authority -NotePropertyValue $accounts[0] -Force
    $genesis.app_state.verification.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 100 -Force
    $genesis.app_state.verification.params | Add-Member -NotePropertyName min_verifiers -NotePropertyValue 1 -Force
    $genesis.app_state.verification.params | Add-Member -NotePropertyName max_tasks_per_block -NotePropertyValue 10 -Force

    # Helper: set module params only when the module exists in genesis.
    $setParams = {
        param([string]$Mod, [hashtable]$Vals)
        $m = $genesis.app_state.$Mod
        if ($null -ne $m) {
            if ($null -eq $m.params) { $m | Add-Member -NotePropertyName params -NotePropertyValue ([pscustomobject]@{}) -Force }
            foreach ($k in $Vals.Keys) { $m.params | Add-Member -NotePropertyName $k -NotePropertyValue $Vals[$k] -Force }
        }
    }

    # Sponsorship parameters.
    & $setParams 'sponsorship' @{ authority = $accounts[0]; epoch_length = 100 }

    # Settlement parameters and one mock provider (devnet only).
    & $setParams 'settlement' @{ authority = $accounts[0] }
    if ($null -ne $genesis.app_state.settlement) {
        $genesis.app_state.settlement | Add-Member -NotePropertyName providers -NotePropertyValue @([pscustomobject]@{
                provider_id    = "mock-bank"
                name           = "Mock Bank (devnet)"
                signer_address = $accounts[0]
                status         = "active"
                adapter_kind   = "mock"
            }) -Force
    }

    # Economics and agent parameters.
    & $setParams 'economics' @{ authority = $accounts[0] }
    & $setParams 'agent' @{ authority = $accounts[0]; epoch_length = 100 }

    # Governance: bootstrap authority is node0 on devnet; bodies and members are
    # seeded so proposals can be exercised end-to-end.
    & $setParams 'governance' @{ authority = $accounts[0]; voting_period_blocks = 20; timelock_blocks = 5; emergency_duration_blocks = 50 }
    $gov = $genesis.app_state.governance
    if ($null -ne $gov) {
        $gov | Add-Member -NotePropertyName bodies -NotePropertyValue @(
            [pscustomobject]@{ body_id = "protocol"; name = "Protocol Council"; mandate = "protocol"; quorum_bps = 5000; threshold_bps = 6667; status = "active" },
            [pscustomobject]@{ body_id = "security"; name = "Security Committee"; mandate = "security"; quorum_bps = 5000; threshold_bps = 6667; status = "active" },
            [pscustomobject]@{ body_id = "oversight"; name = "Oversight Board"; mandate = "oversight"; quorum_bps = 5000; threshold_bps = 6667; status = "active" }
        ) -Force
        $gov | Add-Member -NotePropertyName members -NotePropertyValue @(
            [pscustomobject]@{ did = "did:pokd:gov-protocol"; body_id = "protocol"; controller_address = $accounts[0]; status = "active"; conflict_disclosure_hash = "" },
            [pscustomobject]@{ did = "did:pokd:gov-security"; body_id = "security"; controller_address = $accounts[0]; status = "active"; conflict_disclosure_hash = "" },
            [pscustomobject]@{ did = "did:pokd:gov-oversight"; body_id = "oversight"; controller_address = $accounts[0]; status = "active"; conflict_disclosure_hash = "" }
        ) -Force
    }

    # Node capital parameters.
    & $setParams 'nodecapital' @{ authority = $accounts[0] }
    $json = $genesis | ConvertTo-Json -Depth 100
    [System.IO.File]::WriteAllText($genPath, $json)

    for ($i = 1; $i -lt $Nodes; $i++) {
        Copy-Item $genPath (Join-Path (Get-NodeHome $i) "config/genesis.json") -Force
    }

    Write-Host "Initialized $Nodes-node devnet at $script:NetDir"
    Write-Host "Chain ID: $ChainId  Validators: $Nodes  Power: 1 each"
}

function Start-Network {
    $started = @()
    for ($i = 0; $i -lt $Nodes; $i++) {
        $nodeHome = Get-NodeHome $i
        if (-not (Test-Path (Join-Path $nodeHome "config/genesis.json"))) {
            throw "node$i is not initialized; run -Action init first"
        }
        $stdout = Join-Path $nodeHome "node.log"
        $stderr = Join-Path $nodeHome "node.err.log"
        $proc = Start-Process -FilePath $script:Binary -ArgumentList @("start", "--home", $nodeHome, "--minimum-gas-prices", "0upokd") `
            -PassThru -NoNewWindow -RedirectStandardOutput $stdout -RedirectStandardError $stderr
        Set-Content (Join-Path $nodeHome "node.pid") $proc.Id
        $started += $proc.Id
        Write-Host "node$i started (pid $($proc.Id), rpc $(Get-Port $i 26657))"
        # Stagger startups so later nodes dial listeners that already exist.
        # CometBFT backs off aggressively after a failed dial.
        if ($i -lt ($Nodes - 1)) { Start-Sleep -Seconds 3 }
    }
    return $started
}

function Stop-Network {
    for ($i = 0; $i -lt $Nodes; $i++) {
        $pidFile = Join-Path (Get-NodeHome $i) "node.pid"
        if (Test-Path $pidFile) {
            $nodePid = [int](Get-Content $pidFile -Raw).Trim()
            Stop-Process -Id $nodePid -Force -ErrorAction SilentlyContinue
            Remove-Item $pidFile -Force -ErrorAction SilentlyContinue
        }
    }
    Start-Sleep -Seconds 2
    Write-Host "Stopped devnet nodes"
}

function Test-Network {
    $started = Start-Network
    try {
        $rpc = Get-Port 0 26657
        $height = 0
        for ($attempt = 0; $attempt -lt 90; $attempt++) {
            Start-Sleep -Seconds 2
            try {
                $status = Invoke-RestMethod "http://127.0.0.1:$rpc/status" -TimeoutSec 2
                $height = [int64]$status.result.sync_info.latest_block_height
                if ($height -ge 5) { break }
            } catch { }
        }
        if ($height -lt 5) {
            throw "network did not reach height 5 (last height: $height)"
        }

        $validators = @((Invoke-RestMethod "http://127.0.0.1:$rpc/validators" -TimeoutSec 5).result.validators)
        if ($validators.Count -ne $Nodes) {
            throw "expected $Nodes validators, got $($validators.Count)"
        }
        foreach ($validator in $validators) {
            if ([int64]$validator.voting_power -ne 1) {
                throw "expected voting power 1, got $($validator.voting_power)"
            }
        }

        $status = Invoke-RestMethod "http://127.0.0.1:$rpc/status" -TimeoutSec 5
        if ($status.result.sync_info.catching_up) { throw "node0 is still catching up" }

        Write-Host "PASS: height=$height validators=$($validators.Count) power=1 each chain_id=$($status.result.node_info.network)"
    } finally {
        Stop-Network
    }
}

function Get-NodePubkey([int]$Index) {
    return (Get-Content (Join-Path (Get-NodeHome $Index) "config/priv_validator_key.json") -Raw | ConvertFrom-Json).pub_key.value
}

function Wait-Rpc([string]$Url, [scriptblock]$Check, [int]$Attempts = 60) {
    for ($attempt = 0; $attempt -lt $Attempts; $attempt++) {
        Start-Sleep -Seconds 2
        try {
            $value = & $Check
            if ($null -ne $value) { return $value }
        } catch { }
    }
    throw "condition not met at $Url after $Attempts attempts"
}

function Submit-AuthorityTx([string[]]$TxArgs) {
    $nodeHome = Get-NodeHome 0
    $rpc = Get-Port 0 26657
    $cliArgs = @("tx", "authority") + $TxArgs + @(
        "--from", "validator", "--keyring-backend", "test", "--home", $nodeHome,
        "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc",
        "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd",
        "--output", "json"
    )
    $raw = Invoke-Pokdd @cliArgs
    $resp = $raw | ConvertFrom-Json
    if ($resp.code -ne 0) { throw "tx rejected: code=$($resp.code) log=$($resp.raw_log)" }
    Write-Host "tx submitted: $($resp.txhash)"
    return $resp.txhash
}

function Get-RpcValidators([int]$NodeIndex) {
    $rpc = Get-Port $NodeIndex 26657
    return @((Invoke-RestMethod "http://127.0.0.1:$rpc/validators" -TimeoutSec 5).result.validators)
}

function Test-AuthorityUpdates {
    Start-Network | Out-Null
    try {
        Wait-Rpc "http://127.0.0.1:$(Get-Port 0 26657)/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$(Get-Port 0 26657)/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 3) { $st } else { $null }
        } | Out-Null

        $op3Key = Get-NodePubkey 3

        # 1. Removal: op3 leaves the CometBFT set (power 0 update).
        Submit-AuthorityTx @("remove-validator", "--operator-id", "did:pokd:local-op3") | Out-Null
        Wait-Rpc "validators" {
            $vals = Get-RpcValidators 0
            if ($vals.Count -eq ($Nodes - 1) -and -not ($vals | Where-Object { $_.pub_key.value -eq $op3Key })) { $vals } else { $null }
        } | Out-Null
        Write-Host "removal applied: validator count $($Nodes - 1)"

        # 2. Re-admission with the same consensus key.
        Submit-AuthorityTx @("add-validator", "--operator-id", "did:pokd:local-op3",
            "--consensus-pubkey", $op3Key, "--power", "1", "--moniker", "node3") | Out-Null
        Wait-Rpc "validators" {
            $vals = Get-RpcValidators 0
            $v = $vals | Where-Object { $_.pub_key.value -eq $op3Key }
            if ($vals.Count -eq $Nodes -and $v -and [int64]$v.voting_power -eq 1) { $vals } else { $null }
        } | Out-Null
        Write-Host "re-admission applied: validator count $Nodes"

        # Equivocation evidence (C6): record double-sign evidence for op3.
        Submit-AuthorityTx @("record-equivocation-evidence", "--operator-id", "did:pokd:local-op3",
            "--height", "100", "--round", "1",
            "--vote-a-hash", ("aa" * 32), "--vote-b-hash", ("bb" * 32)) | Out-Null
        Write-Host "equivocation evidence recorded for did:pokd:local-op3"

        Write-Host "PASS: authority runtime updates (removal + admission) verified end-to-end"
    } finally {
        Stop-Network
    }
}

function Invoke-Perctl {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$CmdArgs)
    $out = & $script:Perctl @CmdArgs
    if ($LASTEXITCODE -ne 0) { throw "perctl $($CmdArgs -join ' ') failed" }
    return $out
}

function Submit-RightsTx([string[]]$TxArgs) {
    $nodeHome = Get-NodeHome 0
    $rpc = Get-Port 0 26657
    $cliArgs = @("tx", "rights") + $TxArgs + @(
        "--from", "validator", "--keyring-backend", "test", "--home", $nodeHome,
        "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc",
        "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd",
        "--output", "json"
    )
    $raw = Invoke-Pokdd @cliArgs
    $resp = $raw | ConvertFrom-Json
    if ($resp.code -ne 0) { throw "rights tx rejected: code=$($resp.code) log=$($resp.raw_log)" }
    Write-Host "rights tx submitted: $($resp.txhash)"
}

function Get-RightState([string]$RightsID) {
    $nodeHome = Get-NodeHome 0
    $rpc = Get-Port 0 26657
    $raw = Invoke-Pokdd query rights right $RightsID --home $nodeHome --node "tcp://127.0.0.1:$rpc" --output json
    return ($raw | ConvertFrom-Json).right.state
}

function Wait-RightState([string]$RightsID, [string]$Expected) {
    Wait-Rpc "right $RightsID" {
        try {
            $state = Get-RightState $RightsID
            if ($state -eq $Expected) { $state } else { $null }
        } catch { $null }
    } | Out-Null
}

function Test-RightsFlow {
    if (-not (Test-Path $script:Perctl)) {
        go build -o build/perctl.exe ./cmd/perctl
    }
    Start-Network | Out-Null
    try {
        Wait-Rpc "http://127.0.0.1:$(Get-Port 0 26657)/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$(Get-Port 0 26657)/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 3) { $st } else { $null }
        } | Out-Null

        $definition = (Invoke-Perctl build-definition --issuer did:pokd:local-issuer --holder did:pokd:local-holder `
                --permissions "view,exercise" --revokers "issuer,holder").Trim()
        $rightsID = (Invoke-Perctl id --definition $definition).Trim()
        Write-Host "rights id: $rightsID"

        Submit-RightsTx @("issue-right", "--definition", $definition)
        Wait-RightState $rightsID "issued"
        Write-Host "state: issued"

        Submit-RightsTx @("activate-right", "--definition", $definition, "--action-seq", "1")
        Wait-RightState $rightsID "active"
        Write-Host "state: active"

        Submit-RightsTx @("exercise-right", "--definition", $definition, "--action-seq", "2")
        Wait-RightState $rightsID "approved"
        Write-Host "state: approved"

        Write-Host "PASS: PER issue -> activate -> exercise verified end-to-end on a live network"
    } finally {
        Stop-Network
    }
}

function Submit-GovTx([string[]]$TxArgs) {
    $nodeHome = Get-NodeHome 0
    $rpc = Get-Port 0 26657
    $cliArgs = @("tx", "governance") + $TxArgs + @(
        "--from", "validator", "--keyring-backend", "test", "--home", $nodeHome,
        "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc",
        "--yes", "--gas", "400000", "--fees", "0upokd",
        "--output", "json"
    )
    # Early-chain state load can race CLI account queries; retry a few times.
    $lastError = $null
    for ($attempt = 1; $attempt -le 6; $attempt++) {
        try {
            $raw = Invoke-Pokdd @cliArgs
            $resp = $raw | ConvertFrom-Json
            if ($resp.code -ne 0) { throw "gov tx rejected: code=$($resp.code) log=$($resp.raw_log)" }
            Write-Host "gov tx submitted: $($resp.txhash)"
            return
        } catch {
            $lastError = $_
            Start-Sleep -Seconds 3
        }
    }
    throw "gov tx failed after retries: $($TxArgs -join ' '): $lastError"
}

function Get-ProposalState([string]$ID) {
    $nodeHome = Get-NodeHome 0
    $rpc = Get-Port 0 26657
    $raw = Invoke-Pokdd query governance proposal $ID --home $nodeHome --node "tcp://127.0.0.1:$rpc" --output json
    return ($raw | ConvertFrom-Json).proposal
}

function Test-GovernanceFlow {
    Start-Network | Out-Null
    try {
        Wait-Rpc "http://127.0.0.1:$(Get-Port 0 26657)/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$(Get-Port 0 26657)/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 5) { $st } else { $null }
        } | Out-Null

        $hash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
        Submit-GovTx @("submit-proposal", "--proposal-id", "gov-test-1", "--body-id", "protocol",
            "--kind", "parameter", "--title-hash", $hash, "--description-hash", $hash,
            "--action-type", "none", "--action-payload", "7b7d", "--conflict-disclosure-hash", $hash)

        Submit-GovTx @("vote", "--proposal-id", "gov-test-1", "--vote", "yes", "--reason-hash", $hash)

        Wait-Rpc "proposal passed" {
            $p = Get-ProposalState "gov-test-1"
            if ($p.status -eq "passed") { $p } else { $null }
        } | Out-Null
        Write-Host "proposal passed after voting period"

        Wait-Rpc "timelock elapsed" {
            $p = Get-ProposalState "gov-test-1"
            $st = Invoke-RestMethod "http://127.0.0.1:$(Get-Port 0 26657)/status" -TimeoutSec 2
            $h = [int64]$st.result.sync_info.latest_block_height
            if ($h -ge [int64]$p.execute_after_height) { $p } else { $null }
        } | Out-Null

        Submit-GovTx @("execute-proposal", "--proposal-id", "gov-test-1")

        Wait-Rpc "proposal executed" {
            $p = Get-ProposalState "gov-test-1"
            if ($p.status -eq "executed") { $p } else { $null }
        } | Out-Null
        Write-Host "PASS: governance proposal -> vote -> timelock -> execute verified end-to-end"
    } finally {
        Stop-Network
    }
}

function Test-HomeNode {
    $homeNodeDir = Join-Path $script:Root "node/home"
    $configPath = Join-Path $homeNodeDir "build/home-node.json"
    New-Item -ItemType Directory -Force -Path (Join-Path $homeNodeDir "build") | Out-Null

    Push-Location $homeNodeDir
    try {
        go build -o build/pokd-home.exe ./cmd/pokd-home
        if ($LASTEXITCODE -ne 0) { throw "pokd-home build failed" }
        $cfg = @{
            node_id           = "home-1"
            operator_did      = "did:pokd:local-issuer"
            cli_path          = $script:Binary
            chain_home        = (Get-NodeHome 0)
            chain_id          = $ChainId
            node              = "tcp://127.0.0.1:26657"
            account           = "validator"
            keyring_backend   = "test"
            rpc_url           = "http://127.0.0.1:26657"
            listen            = "127.0.0.1:9099"
            services          = @("rpc", "availability")
            region            = "local"
            node_type         = "home"
            admin_api_key     = "devnet-admin-key"
            register_on_start = $false
        } | ConvertTo-Json -Depth 5
        [System.IO.File]::WriteAllText($configPath, $cfg)
    } finally {
        Pop-Location
    }

    Start-Network | Out-Null
    $daemon = $null
    try {
        Wait-Rpc "http://127.0.0.1:$(Get-Port 0 26657)/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$(Get-Port 0 26657)/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 12) { $st } else { $null }
        } | Out-Null

        $daemon = Start-Process -FilePath (Join-Path $homeNodeDir "build/pokd-home.exe") `
            -ArgumentList "-config", $configPath -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $homeNodeDir "build/pokd-home.log") `
            -RedirectStandardError (Join-Path $homeNodeDir "build/pokd-home.err.log")
        Write-Host "home node daemon started (pid $($daemon.Id))"

        $health = $null
        for ($i = 0; $i -lt 20; $i++) {
            Start-Sleep -Seconds 2
            try {
                $health = Invoke-RestMethod "http://127.0.0.1:9099/health" -TimeoutSec 3
                break
            } catch { }
        }
        if ($null -eq $health) {
            Get-Content (Join-Path $homeNodeDir "build/pokd-home.err.log") -Tail 5 -ErrorAction SilentlyContinue
            throw "home node daemon health check failed"
        }
        Write-Host "health: chain=$($health.chain_id) height=$($health.height)"

        $reg = Invoke-RestMethod -Uri "http://127.0.0.1:9099/register" -Method Post `
            -Headers @{ "X-Admin-Key" = "devnet-admin-key" } -TimeoutSec 120
        Write-Host "registration: created=$($reg.created) node=$($reg.node_id)"

        $node = $null
        $lastError = $null
        for ($i = 0; $i -lt 60; $i++) {
            Start-Sleep -Seconds 2
            try {
                $candidate = Invoke-RestMethod "http://127.0.0.1:9099/node" -TimeoutSec 15
                if ($candidate.node_id -eq "home-1") { $node = $candidate; break }
            } catch { $lastError = $_.Exception.Message }
        }
        if ($null -eq $node) { Write-Host "last /node error: $lastError" }
        if ($null -eq $node) {
            if ($reg.txhash) {
                $txOut = Invoke-Pokdd query tx $reg.txhash --home (Get-NodeHome 0) --node "tcp://127.0.0.1:$(Get-Port 0 26657)" --output json
                Write-Host "tx result height: $((($txOut | ConvertFrom-Json)).height)"
            }
            $diag = & $script:Binary query nodecapital node home-1 --home (Get-NodeHome 0) --node "tcp://127.0.0.1:$(Get-Port 0 26657)" --output json 2>&1 | Out-String
            Write-Host "direct query output: $diag"
            throw "registered node never became queryable on-chain"
        }
        if ($node.node_id -ne "home-1") { throw "unexpected node record: $($node | ConvertTo-Json -Compress)" }
        if ($node.operator_did -ne "did:pokd:local-issuer") { throw "unexpected operator: $($node.operator_did)" }

        $metrics = Invoke-RestMethod "http://127.0.0.1:9099/metrics" -TimeoutSec 5
        if ($metrics -notmatch 'pokd_home_node_registered 1') { throw "metrics missing registered=1" }

        Write-Host "PASS: home node daemon registered and queryable on-chain (node_type=$($node.node_type), status=$($node.status))"
    } finally {
        if ($daemon) { Stop-Process -Id $daemon.Id -Force -ErrorAction SilentlyContinue }
        Stop-Network
    }
}

function Test-WebhookSettlement {
    # Universal PSP webhook rail (audit F-02/F-17 + mainnet L5 groundwork):
    # a provider-agnostic HMAC-signed webhook settles an on-chain settlement
    # through the gateway. Any PSP that can sign webhooks works — no specific
    # payment company integration. Proves: bad signature rejected, amount
    # mismatch rejected, correct signature settles on-chain.
    $gwExe = Join-Path $script:ChainDir "build/mobilegw.exe"
    Push-Location $script:ChainDir
    try {
        go build -o build/mobilegw.exe ./cmd/mobilegw
        if ($LASTEXITCODE -ne 0) { throw "mobilegw build failed" }
    } finally {
        Pop-Location
    }

    $secret = "webhook-test-secret-do-not-use-in-prod"
    $rpc0 = Get-Port 0 26657

    Start-Network | Out-Null
    $gwProc = $null
    try {
        Wait-Rpc "http://127.0.0.1:$rpc0/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 12) { $st } else { $null }
        } | Out-Null

        # Per-provider webhook secrets (audit R3-08) via env JSON.
        $env:POKD_WEBHOOK_SECRETS_JSON = '{"mock-bank":"' + $secret + '","test-bank":"test-bank-secret"}'
        $gwProc = Start-Process -FilePath $gwExe -ArgumentList @(
            "-pokdd", $script:Binary,
            "-home", (Get-NodeHome 0),
            "-chain-id", $ChainId,
            "-node", "tcp://127.0.0.1:$rpc0",
            "-rpc", "http://127.0.0.1:$rpc0",
            "-listen", "127.0.0.1:8080"
        ) -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $script:ChainDir "build/webhook-gw.log") `
            -RedirectStandardError (Join-Path $script:ChainDir "build/webhook-gw.err.log")
        Write-Host "gateway started (pid $($gwProc.Id))"

        $info = $null
        for ($i = 0; $i -lt 20; $i++) {
            Start-Sleep -Seconds 1
            try { $info = Invoke-RestMethod "http://127.0.0.1:8080/info" -TimeoutSec 3; break } catch { }
        }
        if ($null -eq $info) {
            Get-Content (Join-Path $script:ChainDir "build/webhook-gw.err.log") -Tail 5 -ErrorAction SilentlyContinue
            throw "gateway did not become ready"
        }

        # Outbound event webhooks (developer side): example receiver +
        # evtwebhook dispatcher subscribed to settlement_settled.
        Push-Location $script:ChainDir
        try {
            go build -o build/evtwebhook.exe ./cmd/evtwebhook
            if ($LASTEXITCODE -ne 0) { throw "evtwebhook build failed" }
        } finally { Pop-Location }
        Push-Location (Join-Path $script:Root "services\settlement-adapters")
        try {
            go build -o (Join-Path $script:ChainDir "build/evt-receiver.exe") ./examples/receiver
            if ($LASTEXITCODE -ne 0) { throw "evt receiver build failed" }
        } finally { Pop-Location }
        $evtConfig = Join-Path $script:ChainDir "build/evt-subscriptions.json"
        $evtCfgJson = '{"subscriptions":[{"id":"dapp-demo","url":"http://127.0.0.1:8090/webhook/pokd","secret":"evt-shared-secret","events":["settlement_settled"]}]}'
        [System.IO.File]::WriteAllText($evtConfig, $evtCfgJson, (New-Object System.Text.UTF8Encoding($false)))
        $env:POKD_WEBHOOK_SECRET = "evt-shared-secret"
        $recvProc = Start-Process -FilePath (Join-Path $script:ChainDir "build/evt-receiver.exe") -ArgumentList @("-addr", ":8090") -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $script:ChainDir "build/evt-receiver.log") `
            -RedirectStandardError (Join-Path $script:ChainDir "build/evt-receiver.err.log")
        $evtProc = Start-Process -FilePath (Join-Path $script:ChainDir "build/evtwebhook.exe") -ArgumentList @(
            "-node", "tcp://127.0.0.1:$rpc0", "-config", $evtConfig, "-chain-id", $ChainId) -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $script:ChainDir "build/evtwebhook.log") `
            -RedirectStandardError (Join-Path $script:ChainDir "build/evtwebhook.err.log")
        Write-Host "evtwebhook + receiver started (evt=$($evtProc.Id) recv=$($recvProc.Id))"

        $h0 = [int64](Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 5).result.sync_info.latest_block_height

        # Create a settlement against the genesis mock-bank provider
        # (signer = validator account, which is also the gateway relayer).
        $txArgs = @("tx", "settlement", "create-settlement",
            "--provider-id", "mock-bank",
            "--reward-id", "reward-webhook-1",
            "--amount", "5000", "--currency", "USD",
            "--payer-ref", "payer-1", "--payee-ref", "payee-1",
            "--from", "validator", "--keyring-backend", "test", "--home", (Get-NodeHome 0),
            "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0",
            "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd",
            "--output", "json")
        $raw = Invoke-Pokdd @txArgs
        $resp = $raw | ConvertFrom-Json
        if ($resp.code -ne 0) { throw "create-settlement rejected: code=$($resp.code) log=$($resp.raw_log)" }
        Write-Host "settlement tx: $($resp.txhash)"

        # Settlement ids are deterministic: sha256(domain|provider|rights|
        # reward|be64(amount)|be64(nonce)) with nonce starting at block height.
        function Settlement-Id([long]$Nonce) {
            $ms = New-Object System.IO.MemoryStream
            $w = { param($s) $b = [System.Text.Encoding]::UTF8.GetBytes($s); $ms.Write($b, 0, $b.Length) }
            & $w "pokd/settlement/v1"
            & $w "mock-bank"
            & $w ""
            & $w "reward-webhook-1"
            $be = [System.BitConverter]::GetBytes([uint64]5000)
            [Array]::Reverse($be); $ms.Write($be, 0, 8)
            $bn = [System.BitConverter]::GetBytes([uint64]$Nonce)
            [Array]::Reverse($bn); $ms.Write($bn, 0, 8)
            $sha = [System.Security.Cryptography.SHA256]::Create()
            $hash = $sha.ComputeHash($ms.ToArray())
            return (-join ($hash | ForEach-Object { $_.ToString("x2") }))
        }
        function Get-SettlementState([string]$Id) {
            $rawQ = Invoke-Pokdd query settlement settlement $Id --home (Get-NodeHome 0) --node "tcp://127.0.0.1:$rpc0" --output json
            return (($rawQ | ConvertFrom-Json).settlement)
        }

        $settlementId = $null
        for ($i = 0; $i -lt 60 -and $null -eq $settlementId; $i++) {
            foreach ($nonce in ($h0)..($h0 + 30)) {
                $candidate = Settlement-Id $nonce
                try {
                    $s = Get-SettlementState $candidate
                    if ($s -and $s.status -eq "pending") { $settlementId = $candidate; break }
                } catch { }
            }
            if ($null -eq $settlementId) { Start-Sleep -Seconds 1 }
        }
        if ($null -eq $settlementId) { throw "created settlement not found by deterministic id" }
        Write-Host "settlement id: $settlementId (pending)"

        function Send-Webhook([string]$Body, [string]$SigHex) {
            try {
                return Invoke-RestMethod -Uri "http://127.0.0.1:8080/webhooks/mock-bank" -Method Post `
                    -Body $Body -ContentType "application/json" `
                    -Headers @{ "X-POKD-Signature" = $SigHex } -TimeoutSec 60
            } catch {
                $statusCode = $null
                if ($_.Exception.Response) { $statusCode = [int]$_.Exception.Response.StatusCode }
                return @{ http_error = $statusCode; message = $_.Exception.Message }
            }
        }
        function Sign-Body([string]$Body) {
            $hmac = New-Object System.Security.Cryptography.HMACSHA256
            $hmac.Key = [System.Text.Encoding]::UTF8.GetBytes($secret)
            $sig = $hmac.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($Body))
            return (-join ($sig | ForEach-Object { $_.ToString("x2") }))
        }

        # 1. Bad signature must be rejected (401) and settle nothing.
        $goodBody = "{`"idempotency_key`":`"$settlementId`",`"provider_ref`":`"psp-tx-001`",`"status`":`"succeeded`",`"amount`":5000,`"currency`":`"USD`"}"
        $bad = Send-Webhook $goodBody ("00" * 32)
        if ($bad.http_error -ne 401) { throw "bad-signature webhook not rejected with 401: $($bad | ConvertTo-Json -Compress)" }
        Write-Host "bad signature rejected (401)"

        # 2. Valid signature but wrong amount must be rejected (400).
        $wrongAmtBody = "{`"idempotency_key`":`"$settlementId`",`"provider_ref`":`"psp-tx-001`",`"status`":`"succeeded`",`"amount`":4999,`"currency`":`"USD`"}"
        $wrong = Send-Webhook $wrongAmtBody (Sign-Body $wrongAmtBody)
        if ($wrong.http_error -ne 400) { throw "amount-mismatch webhook not rejected with 400: $($wrong | ConvertTo-Json -Compress)" }
        Write-Host "amount mismatch rejected (400)"

        # 3. Correct HMAC webhook settles the on-chain settlement.
        $ok = Send-Webhook $goodBody (Sign-Body $goodBody)
        Write-Host "webhook response: $($ok | ConvertTo-Json -Compress)"
        if ($ok.status -ne "succeeded" -or $ok.settlement_id -ne $settlementId) { throw "webhook did not settle: $($ok | ConvertTo-Json -Compress)" }
        Write-Host "webhook accepted: status=$($ok.status) settlement_id=$($ok.settlement_id)"

        $final = $null
        for ($i = 0; $i -lt 30 -and $null -eq $final; $i++) {
            Start-Sleep -Seconds 2
            try {
                $s = Get-SettlementState $settlementId
                if ($s.status -eq "settled") { $final = $s }
            } catch { }
        }
        if ($null -eq $final) { throw "settlement never became settled on-chain" }

        # Outbound delivery: evtwebhook must have POSTed settlement_settled
        # to the example receiver (signed, deduped by event_id).
        $evtDelivered = $false
        for ($i = 0; $i -lt 20 -and -not $evtDelivered; $i++) {
            Start-Sleep -Seconds 2
            $recvLog = Get-Content (Join-Path $script:ChainDir "build/evt-receiver.log") -Raw -ErrorAction SilentlyContinue
            if ($recvLog -match 'settlement_settled' -and $recvLog -match $settlementId) { $evtDelivered = $true }
        }
        if (-not $evtDelivered) {
            Get-Content (Join-Path $script:ChainDir "build/evtwebhook.err.log") -Tail 5 -ErrorAction SilentlyContinue
            Get-Content (Join-Path $script:ChainDir "build/evt-receiver.err.log") -Tail 5 -ErrorAction SilentlyContinue
            throw "outbound evtwebhook delivery not observed at receiver"
        }
        Write-Host "outbound event delivered to developer receiver (settlement_settled)"

        # Per-provider secret isolation (audit R3-08): register a second
        # provider; mock-bank's secret must not sign for test-bank.
        $validatorAddrX = (Invoke-Pokdd keys show validator -a --keyring-backend test --home (Get-NodeHome 0)).Trim()
        $regArgs = @("tx", "settlement", "register-provider",
            "--provider-id", "test-bank", "--name", "Test Bank (webhook drill)",
            "--signer-address", $validatorAddrX, "--adapter-kind", "webhook",
            "--from", "validator", "--keyring-backend", "test", "--home", (Get-NodeHome 0),
            "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0",
            "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd", "--output", "json")
        $respReg = $null
        for ($attempt = 1; $attempt -le 5 -and $null -eq $respReg; $attempt++) {
            try { $respReg = (Invoke-Pokdd @regArgs) | ConvertFrom-Json } catch { Start-Sleep -Seconds 3 }
        }
        if ($null -eq $respReg -or $respReg.code -ne 0) { throw "register-provider test-bank rejected" }
        Write-Host "second provider registered: test-bank"

        $h1 = [int64](Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 5).result.sync_info.latest_block_height
        $createArgs2 = @("tx", "settlement", "create-settlement",
            "--provider-id", "test-bank", "--reward-id", "webhook-test-2",
            "--amount", "7000", "--currency", "USD",
            "--payer-ref", "payer-2", "--payee-ref", "payee-2",
            "--from", "validator", "--keyring-backend", "test", "--home", (Get-NodeHome 0),
            "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0",
            "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd", "--output", "json")
        $respC2 = $null
        for ($attempt = 1; $attempt -le 5 -and $null -eq $respC2; $attempt++) {
            try { $respC2 = (Invoke-Pokdd @createArgs2) | ConvertFrom-Json } catch { Start-Sleep -Seconds 3 }
        }
        if ($null -eq $respC2 -or $respC2.code -ne 0) { throw "create-settlement test-bank rejected" }
        function Settlement-Id2([long]$Nonce) {
            $ms = New-Object System.IO.MemoryStream
            $w = { param($s) $b = [System.Text.Encoding]::UTF8.GetBytes($s); $ms.Write($b, 0, $b.Length) }
            & $w "pokd/settlement/v1"; & $w "test-bank"; & $w ""; & $w "webhook-test-2"
            $be = [System.BitConverter]::GetBytes([uint64]7000); [Array]::Reverse($be); $ms.Write($be, 0, 8)
            $bn = [System.BitConverter]::GetBytes([uint64]$Nonce); [Array]::Reverse($bn); $ms.Write($bn, 0, 8)
            $sha = [System.Security.Cryptography.SHA256]::Create()
            return (-join (($sha.ComputeHash($ms.ToArray())) | ForEach-Object { $_.ToString("x2") }))
        }
        $settlementId2 = $null
        for ($i = 0; $i -lt 40 -and $null -eq $settlementId2; $i++) {
            foreach ($nonce in ($h1)..($h1 + 40)) {
                try {
                    $q2 = Get-SettlementState (Settlement-Id2 $nonce)
                    if ($q2 -and $q2.status -eq "pending") { $settlementId2 = $q2.settlement_id; break }
                } catch { }
            }
            if ($null -eq $settlementId2) { Start-Sleep -Seconds 1 }
        }
        if ($null -eq $settlementId2) { throw "second settlement not found by deterministic id" }
        Write-Host "second settlement id: $settlementId2 (pending, provider=test-bank)"

        # Cross-provider forgery: sign with mock-bank secret, address test-bank.
        $body2 = "{`"idempotency_key`":`"$settlementId2`",`"provider_ref`":`"psp-tx-002`",`"status`":`"succeeded`",`"amount`":7000,`"currency`":`"USD`"}"
        try {
            Invoke-RestMethod -Uri "http://127.0.0.1:8080/webhooks/test-bank" -Method Post -Body $body2 `
                -ContentType "application/json" -Headers @{ "X-POKD-Signature" = (Sign-Body $body2) } -TimeoutSec 30 | Out-Null
            throw "cross-provider webhook unexpectedly accepted"
        } catch {
            $sc = $null
            if ($_.Exception.Response) { $sc = [int]$_.Exception.Response.StatusCode }
            if ($sc -ne 401) { throw "cross-provider webhook not rejected with 401 (got $sc): $($_.Exception.Message)" }
            Write-Host "cross-provider forgery rejected (401): mock-bank secret cannot sign for test-bank"
        }
        # Correct per-provider secret settles it.
        $hmac2 = New-Object System.Security.Cryptography.HMACSHA256
        $hmac2.Key = [System.Text.Encoding]::UTF8.GetBytes("test-bank-secret")
        $sig2 = -join (($hmac2.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($body2))) | ForEach-Object { $_.ToString("x2") })
        $wh2 = Invoke-RestMethod -Uri "http://127.0.0.1:8080/webhooks/test-bank" -Method Post -Body $body2 `
            -ContentType "application/json" -Headers @{ "X-POKD-Signature" = $sig2 } -TimeoutSec 180
        if ($wh2.status -ne "succeeded") { throw "test-bank webhook did not settle: $($wh2 | ConvertTo-Json -Compress)" }
        Write-Host "per-provider webhook accepted for test-bank"

        # Emergency pause drill: authority pauses settlement module; creating
        # a new settlement must be rejected; then unpause.
        $validatorAddrP = (Invoke-Pokdd keys show validator -a --keyring-backend test --home (Get-NodeHome 0)).Trim()
        $pauseCommon = @("--from", "validator", "--keyring-backend", "test", "--home", (Get-NodeHome 0),
            "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0",
            "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd", "--output", "json")
        $pjPause = '{"authority":"' + $validatorAddrP + '","paused":true}'
        $pauseArgs = @("tx", "settlement", "update-params", "--params", $pjPause) + $pauseCommon
        $respPause = $null
        for ($attempt = 1; $attempt -le 5 -and $null -eq $respPause; $attempt++) {
            try { $respPause = (Invoke-Pokdd @pauseArgs) | ConvertFrom-Json } catch { Start-Sleep -Seconds 3 }
        }
        if ($null -eq $respPause -or $respPause.code -ne 0) { throw "pause tx rejected" }
        Write-Host "settlement paused by authority tx=$($respPause.txhash)"
        $createRejected = $false
        $createArgsP = @("tx", "settlement", "create-settlement",
            "--provider-id", "mock-bank", "--reward-id", "pause-probe-1",
            "--amount", "100", "--currency", "USD", "--payer-ref", "p", "--payee-ref", "q") + $pauseCommon
        try {
            $rawC = Invoke-Pokdd @createArgsP
            $respC = $rawC | ConvertFrom-Json
            if ($respC.code -ne 0) { $createRejected = $true }
        } catch {
            $createRejected = $true
        }
        if (-not $createRejected) { throw "create-settlement while paused unexpectedly succeeded" }
        Write-Host "create while paused rejected as expected"
        $pjUnpause = '{"authority":"' + $validatorAddrP + '","paused":false}'
        $unpauseArgs = @("tx", "settlement", "update-params", "--params", $pjUnpause) + $pauseCommon
        $respUnpause = $null
        for ($attempt = 1; $attempt -le 5 -and $null -eq $respUnpause; $attempt++) {
            try { $respUnpause = (Invoke-Pokdd @unpauseArgs) | ConvertFrom-Json } catch { Start-Sleep -Seconds 3 }
        }
        if ($null -eq $respUnpause -or $respUnpause.code -ne 0) { throw "unpause tx rejected" }
        Write-Host "settlement unpaused tx=$($respUnpause.txhash)"

        Write-Host "PASS: universal webhook rail verified end-to-end (bad-sig 401, amount-mismatch 400, correct HMAC -> settled; provider=$($final.provider_id) amount=$($final.amount) $($final.currency); emergency pause drill passed)"
    } finally {
        if ($evtProc) { Stop-Process -Id $evtProc.Id -Force -ErrorAction SilentlyContinue }
        if ($recvProc) { Stop-Process -Id $recvProc.Id -Force -ErrorAction SilentlyContinue }
        if ($gwProc) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
        Stop-Network
    }
}

function Test-EconomicsE2E {
    # Full node-builder compensation loop on devnet (L5 rail proof):
    # identity parties -> budget -> service task -> accept -> manual proof ->
    # complete -> evaluate(approve) -> issue reward -> settlement created ->
    # universal HMAC webhook confirms -> link -> mark settled.
    # The payment itself is simulated by the webhook POST (a test PSP);
    # on a live network that POST is sent by the real provider after real
    # off-chain payment. No real customer/money is claimed here.
    $gwExe = Join-Path $script:ChainDir "build/mobilegw.exe"
    Push-Location $script:ChainDir
    try {
        go build -o build/mobilegw.exe ./cmd/mobilegw
        if ($LASTEXITCODE -ne 0) { throw "mobilegw build failed" }
        go build -o build/pokdd.exe ./cmd/pokdd
        if ($LASTEXITCODE -ne 0) { throw "pokdd build failed" }
    } finally {
        Pop-Location
    }

    $rpc0 = Get-Port 0 26657
    $nodeHome0 = Get-NodeHome 0
    $secret = "e2e-webhook-secret-do-not-use-in-prod"
    $hashA = "ab" * 32
    $hashB = "cd" * 32
    $hashC = "ef" * 32

    Start-Network | Out-Null
    $gwProc = $null
    try {
        Wait-Rpc "http://127.0.0.1:$rpc0/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 12) { $st } else { $null }
        } | Out-Null

        $validatorAddr = (Invoke-Pokdd keys show validator -a --keyring-backend test --home $nodeHome0).Trim()
        Write-Host "validator (authority + all demo DIDs controller): $validatorAddr"

        function Submit-ModuleTx([string]$Module, [string[]]$TxArgs, [string]$From = "validator", [switch]$FixedGas, [string]$HomeDir = "") {
            # Fresh accounts have no on-chain account yet, so gas simulation
            # fails ("account not found"); fixed gas skips it. Prefer genesis
            # accounts (node1 validator as contributor controller below).
            $gasArgs = if ($FixedGas) { @("--gas", "200000") } else { @("--gas", "auto", "--gas-adjustment", "1.5") }
            $homeToUse = if ($HomeDir) { $HomeDir } else { $nodeHome0 }
            $cliArgs = @("tx", $Module) + $TxArgs + @(
                "--from", $From, "--keyring-backend", "test", "--home", $homeToUse,
                "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0",
                "--yes") + $gasArgs + @("--fees", "0upokd", "--output", "json")
            # Rapid-fire txs from one account race the on-chain sequence;
            # retry transient submission failures (sequence mismatch etc.).
            $lastErr = $null
            for ($attempt = 1; $attempt -le 6; $attempt++) {
                try {
                    $raw = Invoke-Pokdd @cliArgs
                    $resp = $raw | ConvertFrom-Json
                    if ($resp.code -ne 0) { throw "$Module tx $($TxArgs -join ' ') rejected: code=$($resp.code) log=$($resp.raw_log)" }
                    Write-Host "tx $Module $($TxArgs[0]): $($resp.txhash)"
                    return $resp
                } catch {
                    $lastErr = $_
                    Write-Host "tx $Module $($TxArgs[0]) attempt $attempt failed, retrying: $($_.Exception.Message)"
                    Start-Sleep -Seconds 3
                }
            }
            throw $lastErr
        }
        function Invoke-ChainQuery([string[]]$QueryArgs) {
            $raw = Invoke-Pokdd query @QueryArgs --home $nodeHome0 --node "tcp://127.0.0.1:$rpc0" --output json
            return ($raw | ConvertFrom-Json)
        }

        # 1. Parties (holder/evaluator controlled by the devnet validator key;
        # the contributor identity comes from the movclient verifier below,
        # controlled by a separate contributor key so evaluator != contributor).
        foreach ($did in @("did:pokd:e2e-holder", "did:pokd:e2e-eval")) {
            Submit-ModuleTx "identity" @("register-party", "--did", $did, "--controller-addresses", $validatorAddr) | Out-Null
        }
        # Contributor controller = node1 validator account (genesis-funded,
        # distinct from node0 evaluator/authority key — separation of duties).
        $contribHome = Get-NodeHome 1
        $contribAddr = (Invoke-Pokdd keys show validator -a --keyring-backend test --home $contribHome).Trim()
        Write-Host "contributor controller (node1 validator): $contribAddr"

        # 1b. Gateway (needed by movclient) with webhook secret.
        $gwProc = Start-Process -FilePath $gwExe -ArgumentList @(
            "-pokdd", $script:Binary,
            "-home", $nodeHome0,
            "-chain-id", $ChainId,
            "-node", "tcp://127.0.0.1:$rpc0",
            "-rpc", "http://127.0.0.1:$rpc0",
            "-listen", "127.0.0.1:8080",
            "-webhook-secret", $secret
        ) -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $script:ChainDir "build/e2e-gw.log") `
            -RedirectStandardError (Join-Path $script:ChainDir "build/e2e-gw.err.log")
        $info = $null
        for ($i = 0; $i -lt 20 -and $null -eq $info; $i++) {
            Start-Sleep -Seconds 1
            try { $info = Invoke-RestMethod "http://127.0.0.1:8080/info" -TimeoutSec 3 } catch { }
        }
        if ($null -eq $info) { throw "gateway did not become ready" }
        Write-Host "gateway ready owner=$($info.owner_address)"

        # 1c. Real PoMV: run the Go reference verifier (movclient) end-to-end.
        $movExe = Join-Path $script:ChainDir "build/movclient.exe"
        Push-Location $script:ChainDir
        try {
            go build -o build/movclient.exe ./cmd/movclient
            if ($LASTEXITCODE -ne 0) { throw "movclient build failed" }
        } finally { Pop-Location }
        # Start-Process with file redirects: avoids PS5.1 native-stderr
        # terminating-error behaviour on the sonic warning line.
        $movProc = Start-Process -FilePath $movExe -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $script:ChainDir "build/movclient.out.log") `
            -RedirectStandardError (Join-Path $script:ChainDir "build/movclient.err.log")
        $movProc.WaitForExit()
        $movOut = (Get-Content (Join-Path $script:ChainDir "build/movclient.out.log") -Raw) + "`n" + (Get-Content (Join-Path $script:ChainDir "build/movclient.err.log") -Raw -ErrorAction SilentlyContinue)
        Write-Host $movOut
        if ($movOut -notmatch 'CLOSED_LOOP_PASS') { throw "movclient did not reach PoMV: $movOut" }
        $movDid = $null; $movPub = $null; $vTaskId = $null
        if ($movOut -match 'did:\s*(\S+)') { $movDid = $Matches[1] }
        if ($movOut -match 'pubkey:\s*([0-9a-f]+)') { $movPub = $Matches[1] }
        if ($movOut -match 'task:\s*([0-9a-f]+)') { $vTaskId = $Matches[1] }
        if (-not $movDid -or -not $movPub -or -not $vTaskId) { throw "could not parse movclient did/pubkey/task from output" }
        Write-Host "movclient verifier did=$movDid task=$vTaskId"

        # 1d. Register the verifier DID as an economics party controlled by
        # the separate contributor key (evaluator independence, R3-07) and bind
        # its settlement payee address in x/identity.
        Submit-ModuleTx "identity" @("register-party", "--did", $movDid, "--controller-addresses", $contribAddr) | Out-Null
        Submit-ModuleTx "identity" @("bind-payment-address", "--did", $movDid, "--rail", "evm", "--address", "0x1111111111111111111111111111111111111111") "validator" -HomeDir $contribHome | Out-Null

        # 2. Budget (simulated external funding: foundation grant evidence).
        Submit-ModuleTx "economics" @("register-budget",
            "--budget-id", "e2e-budget-1", "--holder-did", "did:pokd:e2e-holder",
            "--funding-source", "foundation_grant", "--funding-evidence-hash", $hashA,
            "--currency", "USD", "--total-amount", "10000") | Out-Null

        # 3. Service task attributed to the contributor (node builder).
        Submit-ModuleTx "economics" @("define-service-task",
            "--task-id", "e2e-task-1", "--budget-id", "e2e-budget-1",
            "--title-hash", $hashB, "--acceptance-hash", $hashC,
            "--reward-amount", "5000", "--currency", "USD",
            "--evaluator-did", "did:pokd:e2e-eval", "--contributor-did", $movDid) | Out-Null

        Submit-ModuleTx "economics" @("accept-service-task", "--task-id", "e2e-task-1") "validator" -HomeDir $contribHome | Out-Null

        # 4. Contribution proof bound to the real PoMV record (kind=pomv).
        Submit-ModuleTx "economics" @("submit-contribution-proof",
            "--did", $movDid, "--kind", "pomv",
            "--evidence-hash", $hashB, "--task-id", $vTaskId,
            "--verifier-pubkey", $movPub, "--epoch", "1") "validator" -HomeDir $contribHome | Out-Null

        $proofId = $null
        for ($pi = 0; $pi -lt 15 -and $null -eq $proofId; $pi++) {
            try {
                $proofsResp = Invoke-ChainQuery @("economics", "proofs-by-did", $movDid)
                $proofs = @($proofsResp.proofs | Where-Object { $_ })
                if ($proofs.Count -ge 1 -and $proofs[0].proof_id) { $proofId = $proofs[0].proof_id }
            } catch { }
            if ($null -eq $proofId) { Start-Sleep -Seconds 2 }
        }
        if ($null -eq $proofId) {
            # Deterministic fallback: proof ids are sha256(domain||did||kind||
            # evidence||task||be64(epoch)) with 0x00 separators (deriveID).
            $ms = New-Object System.IO.MemoryStream
            $w = { param($s) $b = [System.Text.Encoding]::UTF8.GetBytes($s); $ms.Write($b, 0, $b.Length); $ms.WriteByte(0) }
            & $w "pokd/economics/proof/v1"
            & $w $movDid
            & $w "pomv"
            $ev = [byte[]](0..31 | ForEach-Object { 0xCD })
            $ms.Write($ev, 0, 32); $ms.WriteByte(0)
            & $w $vTaskId
            $be = [byte[]](0, 0, 0, 0, 0, 0, 0, 1)
            $ms.Write($be, 0, 8); $ms.WriteByte(0)
            $sha = [System.Security.Cryptography.SHA256]::Create()
            $proofId = (-join (($sha.ComputeHash($ms.ToArray())) | ForEach-Object { $_.ToString("x2") }))
            Write-Host "proof_id (derived): $proofId"
        } else {
            Write-Host "proof_id: $proofId"
        }

        Submit-ModuleTx "economics" @("complete-service-task", "--task-id", "e2e-task-1", "--proof-id", $proofId) "validator" -HomeDir $contribHome | Out-Null
        Submit-ModuleTx "economics" @("evaluate-service-task", "--task-id", "e2e-task-1", "--approved=true") | Out-Null
        Submit-ModuleTx "economics" @("issue-service-reward", "--reward-id", "e2e-reward-1", "--task-id", "e2e-task-1") | Out-Null

        # 5. Gateway already running from step 1b (movclient + webhook rail).

        # 6. Settlement against genesis mock-bank provider (signer = validator).
        # payer-ref is the budget holder DID (link binding, audit R3-05).
        $h0 = [int64](Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 5).result.sync_info.latest_block_height
        Submit-ModuleTx "settlement" @("create-settlement",
            "--provider-id", "mock-bank", "--reward-id", "e2e-reward-1",
            "--amount", "5000", "--currency", "USD",
            "--payer-ref", "did:pokd:e2e-holder", "--payee-ref", "0x1111111111111111111111111111111111111111") | Out-Null

        function E2E-Settlement-Id([long]$Nonce) {
            $ms = New-Object System.IO.MemoryStream
            $w = { param($s) $b = [System.Text.Encoding]::UTF8.GetBytes($s); $ms.Write($b, 0, $b.Length) }
            & $w "pokd/settlement/v1"
            & $w "mock-bank"
            & $w ""
            & $w "e2e-reward-1"
            $be = [System.BitConverter]::GetBytes([uint64]5000)
            [Array]::Reverse($be); $ms.Write($be, 0, 8)
            $bn = [System.BitConverter]::GetBytes([uint64]$Nonce)
            [Array]::Reverse($bn); $ms.Write($bn, 0, 8)
            $sha = [System.Security.Cryptography.SHA256]::Create()
            $hash = $sha.ComputeHash($ms.ToArray())
            return (-join ($hash | ForEach-Object { $_.ToString("x2") }))
        }
        $settlementId = $null
        for ($i = 0; $i -lt 40 -and $null -eq $settlementId; $i++) {
            foreach ($nonce in ($h0)..($h0 + 40)) {
                try {
                    $q = Invoke-ChainQuery @("settlement", "settlement", (E2E-Settlement-Id $nonce))
                    if ($q.settlement -and $q.settlement.status -eq "pending") { $settlementId = $q.settlement.settlement_id; break }
                } catch { }
            }
            if ($null -eq $settlementId) { Start-Sleep -Seconds 1 }
        }
        if ($null -eq $settlementId) { throw "created settlement not found by deterministic id" }
        Write-Host "settlement id: $settlementId (pending)"

        # 7. Simulated PSP webhook (HMAC-SHA256 hex over raw body).
        $body = "{`"idempotency_key`":`"$settlementId`",`"provider_ref`":`"psp-tx-e2e-1`",`"status`":`"succeeded`",`"amount`":5000,`"currency`":`"USD`"}"
        $hmac = New-Object System.Security.Cryptography.HMACSHA256
        $hmac.Key = [System.Text.Encoding]::UTF8.GetBytes($secret)
        $sigBytes = $hmac.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($body))
        $sigHex = -join ($sigBytes | ForEach-Object { $_.ToString("x2") })
        $whResp = Invoke-RestMethod -Uri "http://127.0.0.1:8080/webhooks/mock-bank" -Method Post `
            -Body $body -ContentType "application/json" -Headers @{ "X-POKD-Signature" = $sigHex } -TimeoutSec 180
        Write-Host "webhook response: $($whResp | ConvertTo-Json -Compress)"
        if ($whResp.status -ne "succeeded") { throw "webhook did not confirm settlement" }

        $settled = $null
        for ($i = 0; $i -lt 30 -and $null -eq $settled; $i++) {
            Start-Sleep -Seconds 2
            try {
                $q = Invoke-ChainQuery @("settlement", "settlement", $settlementId)
                if ($q.settlement.status -eq "settled") { $settled = $q.settlement }
            } catch { }
        }
        if ($null -eq $settled) { throw "settlement never became settled on-chain" }

        # 8. Link + mark reward settled (node builder compensation recorded).
        Submit-ModuleTx "economics" @("link-reward-settlement", "--reward-id", "e2e-reward-1", "--settlement-id", $settlementId) | Out-Null
        Submit-ModuleTx "economics" @("mark-reward-settled", "--reward-id", "e2e-reward-1") | Out-Null

        # Broadcast-sync returns after CheckTx; poll until the mark lands.
        $rewardResp = $null
        $state = $null
        for ($i = 0; $i -lt 30 -and $state -ne "settled"; $i++) {
            Start-Sleep -Seconds 2
            try {
                $rewardResp = Invoke-ChainQuery @("economics", "reward", "e2e-reward-1")
                $state = $rewardResp.reward.state
            } catch { }
        }
        if ($state -ne "settled") { throw "reward state is '$state', expected settled" }
        Write-Host "PASS: node-builder compensation e2e (budget -> task -> proof -> reward -> webhook-settled settlement -> reward settled; amount=$($rewardResp.reward.amount) $($rewardResp.reward.currency), contributor=$($rewardResp.reward.contributor_did))"
    } finally {
        if ($gwProc) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
        Stop-Network
    }
}

function Test-ExportImport {
    # E10 rehearsal: create state, export genesis at height, wipe node data,
    # re-init from the exported genesis with the same validator keys, and
    # verify the chain continues past the export height with state intact.
    $rpc0 = Get-Port 0 26657
    $nodeHome0 = Get-NodeHome 0
    $eiRoot = Join-Path $script:ChainDir "build/export-import"
    $eiProcs = @()

    Start-Network | Out-Null
    try {
        Wait-Rpc "http://127.0.0.1:$rpc0/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 12) { $st } else { $null }
        } | Out-Null

        $validatorAddr = (Invoke-Pokdd keys show validator -a --keyring-backend test --home $nodeHome0).Trim()
        # State to preserve across export/import: an economics budget held by
        # the seeded local-holder party (identity has no query service, so the
        # budget query is the continuity proof).
        $txArgs = @("tx", "economics", "register-budget",
            "--budget-id", "export-budget-1", "--holder-did", "did:pokd:local-holder",
            "--funding-source", "foundation_grant", "--funding-evidence-hash", ("ab" * 32),
            "--currency", "USD", "--total-amount", "7777",
            "--from", "validator", "--keyring-backend", "test", "--home", $nodeHome0,
            "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0",
            "--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd", "--output", "json")
        $raw = Invoke-Pokdd @txArgs
        $resp = $raw | ConvertFrom-Json
        if ($resp.code -ne 0) { throw "register-budget rejected: code=$($resp.code) log=$($resp.raw_log)" }
        Write-Host "state created: budget export-budget-1 tx=$($resp.txhash)"
        # Broadcast-sync returns after CheckTx; wait until the tx is committed
        # and visible before exporting (else export misses the state).
        $visible = $false
        for ($i = 0; $i -lt 30 -and -not $visible; $i++) {
            Start-Sleep -Seconds 2
            try {
                $q0 = (Invoke-Pokdd query economics budget export-budget-1 --home $nodeHome0 --node "tcp://127.0.0.1:$rpc0" --output json) | ConvertFrom-Json
                if ($q0.budget.budget_id -eq "export-budget-1") { $visible = $true }
            } catch { }
        }
        if (-not $visible) { throw "budget never became queryable before export" }
        Write-Host "budget visible on-chain before export"

        $exportHeight = [int64](Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 3).result.sync_info.latest_block_height
        Write-Host "export height will be >= $exportHeight"

        Stop-Network
        Start-Sleep -Seconds 3

        # Export genesis (stdout JSON; strip any log preamble/ANSI noise —
        # anchor on the genesis object start, log lines contain braces too).
        $exportedRaw = Invoke-Pokdd export --home $nodeHome0
        $anchor = $exportedRaw.IndexOf('{"app_name"')
        $lastBrace = $exportedRaw.LastIndexOf('}')
        if ($anchor -lt 0 -or $lastBrace -le $anchor) { throw "export output contains no genesis JSON object" }
        $exported = $exportedRaw.Substring($anchor, $lastBrace - $anchor + 1)
        New-Item -ItemType Directory -Force -Path $eiRoot | Out-Null
        $exportPath = Join-Path $eiRoot "genesis-exported.json"
        [System.IO.File]::WriteAllText($exportPath, $exported, (New-Object System.Text.UTF8Encoding($false)))
        Write-Host "exported genesis: $exportPath ($((Get-Item $exportPath).Length) bytes)"

        # Fresh homes: copy configs + validator/node keys, drop chain data,
        # replace genesis with the exported one.
        if (Test-Path $eiRoot) { } # keep export file; remove prior homes below
        for ($i = 0; $i -lt $Nodes; $i++) {
            $src = Get-NodeHome $i
            $dst = Join-Path $eiRoot "node$i"
            if (Test-Path $dst) { Remove-Item -Recurse -Force $dst }
            Copy-Item -Recurse -Force $src $dst
            # Drop chain data but KEEP priv_validator_state.json (CometBFT
            # refuses to start without it in a copied home).
            Get-ChildItem (Join-Path $dst "data") -ErrorAction SilentlyContinue |
                Where-Object { $_.Name -ne "priv_validator_state.json" } |
                Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
            Remove-Item -Force (Join-Path $dst "node.pid") -ErrorAction SilentlyContinue
            Copy-Item -Force $exportPath (Join-Path $dst "config/genesis.json")
        }

        # Start imported network.
        for ($i = 0; $i -lt $Nodes; $i++) {
            $eiHome = Join-Path $eiRoot "node$i"
            $p = Start-Process -FilePath $script:Binary -ArgumentList @("start", "--home", $eiHome, "--minimum-gas-prices", "0upokd") -PassThru -NoNewWindow `
                -RedirectStandardOutput (Join-Path $eiRoot "node$i.log") -RedirectStandardError (Join-Path $eiRoot "node$i.err.log")
            $eiProcs += $p
            if ($i -lt ($Nodes - 1)) { Start-Sleep -Seconds 3 }
        }

        $expectedMin = $exportHeight
        $finalHeight = 0
        for ($attempt = 0; $attempt -lt 45; $attempt++) {
            Start-Sleep -Seconds 2
            try {
                $st = Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 2
                $finalHeight = [int64]$st.result.sync_info.latest_block_height
                if ($finalHeight -ge ($expectedMin + 3)) { break }
            } catch { }
        }
        Write-Host "imported chain height: $finalHeight (export was >= $expectedMin)"
        if ($finalHeight -lt ($expectedMin + 3)) { throw "imported chain did not continue past export height (final=$finalHeight)" }

        # State continuity: budget created before export is still queryable
        # with identical amount/currency after import.
        $qRaw = Invoke-Pokdd query economics budget export-budget-1 --home (Join-Path $eiRoot "node0") --node "tcp://127.0.0.1:$rpc0" --output json
        $q = $qRaw | ConvertFrom-Json
        if ($q.budget.budget_id -ne "export-budget-1" -or $q.budget.total_amount -ne "7777" -or $q.budget.currency -ne "USD") {
            throw "exported state missing/mismatched budget: $($qRaw.Substring(0, [Math]::Min(400, $qRaw.Length)))"
        }
        Write-Host "PASS: export/import continuity (exported at >=$expectedMin, imported chain at $finalHeight, budget export-budget-1 7777 USD intact)"
    } finally {
        foreach ($p in $eiProcs) { Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue }
        Stop-Network
    }
}

function Test-LoadBasic {
    # E12 basic measurements on a single-host devnet (honest scope: these are
    # local numbers for regression tracking, NOT mainnet performance claims).
    # Measures block rate, RPC status latency, and sequential CLI tx throughput
    # (dominated by pokdd process startup — labelled as such in the output).
    $rpc0 = Get-Port 0 26657
    $nodeHome0 = Get-NodeHome 0

    Start-Network | Out-Null
    try {
        Wait-Rpc "http://127.0.0.1:$rpc0/status" {
            $st = Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge 15) { $st } else { $null }
        } | Out-Null

        $h1 = [int64](Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 3).result.sync_info.latest_block_height
        Start-Sleep -Seconds 30
        $h2 = [int64](Invoke-RestMethod "http://127.0.0.1:$rpc0/status" -TimeoutSec 3).result.sync_info.latest_block_height
        $blocks = $h2 - $h1
        $blocksPerSec = [Math]::Round($blocks / 30.0, 3)
        Write-Host "block rate: $blocks blocks in 30s = $blocksPerSec/s (avg block time $(if ($blocks -gt 0) { [Math]::Round(30.0 / $blocks, 2) } else { 'inf' })s)"

        # RPC status latency (30 sequential curl calls).
        $lat = @()
        for ($i = 0; $i -lt 30; $i++) {
            $sw = [System.Diagnostics.Stopwatch]::StartNew()
            & curl.exe --silent --max-time 5 "http://127.0.0.1:$rpc0/status" *> $null
            $sw.Stop()
            $lat += $sw.Elapsed.TotalMilliseconds
        }
        $latSorted = $lat | Sort-Object
        $avgMs = [Math]::Round(($lat | Measure-Object -Average).Average, 1)
        $p95Ms = [Math]::Round($latSorted[[int]($latSorted.Count * 0.95)], 1)
        Write-Host "rpc /status latency ms: avg=$avgMs p95=$p95Ms min=$([Math]::Round($latSorted[0],1)) max=$([Math]::Round($latSorted[-1],1))"

        # Sequential tx throughput (CLI-bound; measures end-to-end submission
        # rate of this harness, labeled as such).
        $validatorAddr = (Invoke-Pokdd keys show validator -a --keyring-backend test --home $nodeHome0).Trim()
        $txCount = 20
        $txOk = 0
        $swTx = [System.Diagnostics.Stopwatch]::StartNew()
        for ($i = 0; $i -lt $txCount; $i++) {
            # Explicit on-chain sequence avoids rapid-fire sequence races.
            $seq = $null
            try {
                $accRaw = Invoke-Pokdd query auth account $validatorAddr --home $nodeHome0 --node "tcp://127.0.0.1:$rpc0" --output json
                $m = [regex]::Match($accRaw, '"sequence":"(\d+)"')
                if ($m.Success) { $seq = $m.Groups[1].Value }
            } catch { }
            $txArgs = @("tx", "identity", "register-party", "--did", "did:pokd:load-$i",
                "--controller-addresses", $validatorAddr,
                "--from", "validator", "--keyring-backend", "test", "--home", $nodeHome0,
                "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc0")
            if ($seq) { $txArgs += @("--sequence", $seq) }
            $txArgs += @("--yes", "--gas", "auto", "--gas-adjustment", "1.5", "--fees", "0upokd", "--output", "json")
            try {
                $raw = Invoke-Pokdd @txArgs
                $resp = $raw | ConvertFrom-Json
                if ($resp.code -eq 0) { $txOk++ }
            } catch {
                # count and continue
            }
            # Space beyond one block time (devnet timeout_commit ~6s) so each
            # tx lands in its own block; measures sustainable sequential rate.
            Start-Sleep -Seconds 7
        }
        $swTx.Stop()
        $txPerSec = [Math]::Round($txOk / $swTx.Elapsed.TotalSeconds, 3)
        Write-Host "tx submission (sequential CLI, $txOk/$txCount succeeded): $txPerSec/s wall=$([Math]::Round($swTx.Elapsed.TotalSeconds,1))s"

        $result = [ordered]@{
            measuredAtUtc  = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
            scope          = "single-host 4-validator devnet (localnet.ps1 load-test); NOT mainnet performance"
            blocksPerSec   = $blocksPerSec
            blocksIn30s    = $blocks
            rpcStatusMs    = @{ avg = $avgMs; p95 = $p95Ms }
            txSequential   = @{ attempted = $txCount; succeeded = $txOk; perSec = $txPerSec; note = "CLI-bound sequential submission from one account (explicit sequence); not network TPS. Block rate is bounded by devnet timeout_commit, not capacity." }
        }
        $outPath = Join-Path $script:ChainDir "build/load-test-result.json"
        $result | ConvertTo-Json -Depth 5 | Set-Content -Path $outPath -Encoding UTF8
        Write-Host "PASS: load measurements recorded to $outPath (blocks/s=$blocksPerSec rpcAvgMs=$avgMs txSequential/s=$txPerSec CLI-bound)"
    } finally {
        Stop-Network
    }
}

Push-Location $script:ChainDir
try {
    switch ($Action) {
        "init" { Initialize-Network }
        "start" { Start-Network | Out-Null }
        "stop" { Stop-Network }
        "restart" { Stop-Network; Start-Network | Out-Null }
        "test" { Initialize-Network; Test-Network }
        "authority-test" { Initialize-Network; Test-AuthorityUpdates }
        "per-test" { Initialize-Network; Test-RightsFlow }
        "gov-test" { Initialize-Network; Test-GovernanceFlow }
        "home-test" { Initialize-Network; Test-HomeNode }
        "webhook-test" { Initialize-Network; Test-WebhookSettlement }
        "e2e-test" { Initialize-Network; Test-EconomicsE2E }
        "export-test" { Initialize-Network; Test-ExportImport }
        "load-test" { Initialize-Network; Test-LoadBasic }
    }
} finally {
    Pop-Location
}


