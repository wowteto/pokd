#Requires -Version 5.1
<#
.SYNOPSIS
  POKD Sovereign L1 Mainnet (pokd-mainnet-1) multi-validator launcher & E2E verifier.
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts/mainnet.ps1 -Action test
#>
param(
    [ValidateSet("init", "start", "stop", "status", "test")]
    [string]$Action = "test",
    [int]$Nodes = 4,
    [string]$ChainId = "pokd-mainnet-1"
)

$ErrorActionPreference = "Stop"

$script:Root = Split-Path -Parent $PSScriptRoot
$script:ChainDir = Join-Path $script:Root "chain"
$script:BuildDir = Join-Path $script:ChainDir "build"
$script:NetDir = Join-Path $script:BuildDir "mainnet"
$script:Binary = Join-Path $script:BuildDir "pokdd.exe"
$script:Perctl = Join-Path $script:BuildDir "perctl.exe"
$script:Reconcilectl = Join-Path $script:BuildDir "reconcilectl.exe"
$script:GenesisAmount = "10000000000upokd"
$script:MinGasPrice = "0.0025upokd"
$script:TxFee = "2500upokd"

function Invoke-NativeTool {
    param(
        [string]$Exe,
        [string[]]$CmdArgs,
        [switch]$AllowFailure
    )
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $stdoutLines = New-Object System.Collections.Generic.List[string]
        $stderrLines = New-Object System.Collections.Generic.List[string]
        $raw = & $Exe @CmdArgs 2>&1
        foreach ($item in $raw) {
            if ($item -is [System.Management.Automation.ErrorRecord]) {
                $s = $item.ToString()
                if ($s -and $s -notmatch 'WARNING: sonic/ast') { $stderrLines.Add($s) }
            } else {
                $stdoutLines.Add([string]$item)
            }
        }
        $code = $LASTEXITCODE
        $out = $stdoutLines -join "`n"
        $err = $stderrLines -join "`n"
        if (-not $AllowFailure -and $code -ne 0) {
            throw "$Exe $($CmdArgs -join ' ') failed (exit=$code): $out`n$err"
        }
        return $out
    } finally {
        $ErrorActionPreference = $prev
    }
}

function Get-NodeHome([int]$Index) { Join-Path $script:NetDir "node$Index" }
function Get-Port([int]$Index, [int]$Base) { $Base + ($Index * 100) }

function Replace-IfPresent([string]$Path, [string]$Old, [string]$New) {
    $text = [System.IO.File]::ReadAllText($Path)
    if ($text.Contains($Old)) {
        [System.IO.File]::WriteAllText($Path, $text.Replace($Old, $New))
    }
}

function Ensure-Binaries {
    New-Item -ItemType Directory -Force -Path $script:BuildDir | Out-Null
    Push-Location $script:ChainDir
    try {
        go build -o build/pokdd.exe ./cmd/pokdd
        if ($LASTEXITCODE -ne 0) { throw "pokdd build failed" }
        go build -o build/perctl.exe ./cmd/perctl
        if ($LASTEXITCODE -ne 0) { throw "perctl build failed" }
        go build -o build/reconcilectl.exe ./cmd/reconcilectl
        if ($LASTEXITCODE -ne 0) { throw "reconcilectl build failed" }
    } finally {
        Pop-Location
    }
}

function Initialize-Mainnet {
    Ensure-Binaries
    if ($Nodes -lt 4) { throw "4-validator BFT requires Nodes >= 4 for default max_power_bps=3000" }
    if (Test-Path $script:NetDir) { Remove-Item -Recurse -Force $script:NetDir }
    New-Item -ItemType Directory -Force -Path $script:NetDir | Out-Null

    $accounts = @()
    $nodeIds = @()
    for ($i = 0; $i -lt $Nodes; $i++) {
        $nodeHome = Get-NodeHome $i
        Invoke-NativeTool $script:Binary @("init", "mainnet-node$i", "--chain-id", $ChainId, "--home", $nodeHome) | Out-Null
        Invoke-NativeTool $script:Binary @("keys", "add", "validator", "--keyring-backend", "test", "--home", $nodeHome) | Out-Null
        $accounts += (Invoke-NativeTool $script:Binary @("keys", "show", "validator", "-a", "--keyring-backend", "test", "--home", $nodeHome)).Trim()
        $nodeIds += (Invoke-NativeTool $script:Binary @("comet", "show-node-id", "--home", $nodeHome)).Trim()

        $rpc = Get-Port $i 26657
        $p2p = Get-Port $i 26656
        $proxy = Get-Port $i 26658
        $grpc = Get-Port $i 9090

        $cfg = Join-Path $nodeHome "config/config.toml"
        Replace-IfPresent $cfg 'proxy_app = "tcp://127.0.0.1:26658"' "proxy_app = `"tcp://127.0.0.1:$proxy`""
        Replace-IfPresent $cfg 'laddr = "tcp://127.0.0.1:26657"' "laddr = `"tcp://127.0.0.1:$rpc`""
        Replace-IfPresent $cfg 'laddr = "tcp://0.0.0.0:26656"' "laddr = `"tcp://0.0.0.0:$p2p`""
        Replace-IfPresent $cfg 'pprof_laddr = "localhost:6060"' 'pprof_laddr = ""'
        Replace-IfPresent $cfg 'allow_duplicate_ip = false' 'allow_duplicate_ip = true'
        Replace-IfPresent $cfg 'addr_book_strict = true' 'addr_book_strict = false'

        $appCfg = Join-Path $nodeHome "config/app.toml"
        Replace-IfPresent $appCfg 'address = "localhost:9090"' "address = `"localhost:$grpc`""
        Replace-IfPresent $appCfg 'iavl-disable-fastnode = false' 'iavl-disable-fastnode = true'
    }

    for ($i = 0; $i -lt $Nodes; $i++) {
        $peers = @()
        for ($j = 0; $j -lt $Nodes; $j++) {
            if ($i -ne $j) { $peers += "$($nodeIds[$j])@127.0.0.1:$(Get-Port $j 26656)" }
        }
        Replace-IfPresent (Join-Path (Get-NodeHome $i) "config/config.toml") 'persistent_peers = ""' "persistent_peers = `"$($peers -join ',')`""
    }

    $node0 = Get-NodeHome 0
    foreach ($acc in $accounts) {
        Invoke-NativeTool $script:Binary @("genesis", "add-genesis-account", $acc, $script:GenesisAmount, "--home", $node0) | Out-Null
    }

    $genPath = Join-Path $node0 "config/genesis.json"
    $genesis = Get-Content $genPath -Raw | ConvertFrom-Json
    $vals = @()
    for ($i = 0; $i -lt $Nodes; $i++) {
        $pv = Get-Content (Join-Path (Get-NodeHome $i) "config/priv_validator_key.json") -Raw | ConvertFrom-Json
        $vals += [pscustomobject]@{
            operator_id      = "did:pokd:mainnet-op$i"
            consensus_pubkey = $pv.pub_key.value
            power            = "1"
            moniker          = "mainnet-node$i"
            metadata_hash    = ""
        }
    }
    $genesis.app_state.authority | Add-Member -NotePropertyName validators -NotePropertyValue $vals -Force
    $genesis.app_state.authority.params.max_power_bps = 3000
    $genesis.app_state.authority.params | Add-Member -NotePropertyName authority -NotePropertyValue $accounts[0] -Force

    foreach ($mod in @("identity", "rights", "verification", "sponsorship", "settlement", "economics", "nodecapital", "agent", "governance")) {
        $m = $genesis.app_state.$mod
        if ($null -eq $m.params) { $m | Add-Member -NotePropertyName params -NotePropertyValue ([pscustomobject]@{}) -Force }
        $m.params | Add-Member -NotePropertyName authority -NotePropertyValue $accounts[0] -Force
    }

    $genesis.app_state.identity | Add-Member -NotePropertyName issuers -NotePropertyValue @([pscustomobject]@{
            did                  = "did:pokd:mainnet-issuer"
            name                 = "POKD Mainnet Issuer"
            jurisdiction         = "CH"
            profiles             = @("core", "contract", "regulated")
            controller_addresses = @($accounts[0])
            status               = "active"
            legal_doc_hash       = ""
        }) -Force
    $genesis.app_state.identity | Add-Member -NotePropertyName parties -NotePropertyValue @(
        [pscustomobject]@{ did = "did:pokd:mainnet-holder1"; controller_addresses = @($accounts[0]) },
        [pscustomobject]@{ did = "did:pokd:mainnet-holder2"; controller_addresses = @($accounts[1]) }
    ) -Force

    $genesis.app_state.verification.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 720 -Force
    $genesis.app_state.verification.params | Add-Member -NotePropertyName min_verifiers -NotePropertyValue 1 -Force
    $genesis.app_state.verification.params | Add-Member -NotePropertyName max_tasks_per_block -NotePropertyValue 20 -Force
    $genesis.app_state.sponsorship.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 720 -Force
    $genesis.app_state.agent.params | Add-Member -NotePropertyName epoch_length -NotePropertyValue 720 -Force

    $genesis.app_state.governance.params | Add-Member -NotePropertyName voting_period_blocks -NotePropertyValue 20 -Force
    $genesis.app_state.governance.params | Add-Member -NotePropertyName timelock_blocks -NotePropertyValue 5 -Force
    $genesis.app_state.governance.params | Add-Member -NotePropertyName emergency_duration_blocks -NotePropertyValue 50 -Force
    $genesis.app_state.governance | Add-Member -NotePropertyName bodies -NotePropertyValue @(
        [pscustomobject]@{ body_id = "protocol"; name = "Protocol Council"; mandate = "protocol"; quorum_bps = 5000; threshold_bps = 6667; status = "active" },
        [pscustomobject]@{ body_id = "security"; name = "Security Committee"; mandate = "security"; quorum_bps = 5000; threshold_bps = 6667; status = "active" },
        [pscustomobject]@{ body_id = "oversight"; name = "Oversight Board"; mandate = "oversight"; quorum_bps = 5000; threshold_bps = 6667; status = "active" }
    ) -Force
    $genesis.app_state.governance | Add-Member -NotePropertyName members -NotePropertyValue @(
        [pscustomobject]@{ did = "did:pokd:gov-protocol"; body_id = "protocol"; controller_address = $accounts[0]; status = "active"; conflict_disclosure_hash = "" },
        [pscustomobject]@{ did = "did:pokd:gov-security"; body_id = "security"; controller_address = $accounts[0]; status = "active"; conflict_disclosure_hash = "" },
        [pscustomobject]@{ did = "did:pokd:gov-oversight"; body_id = "oversight"; controller_address = $accounts[0]; status = "active"; conflict_disclosure_hash = "" }
    ) -Force

    [System.IO.File]::WriteAllText($genPath, ($genesis | ConvertTo-Json -Depth 100))
    for ($i = 1; $i -lt $Nodes; $i++) {
        Copy-Item $genPath (Join-Path (Get-NodeHome $i) "config/genesis.json") -Force
    }

    Invoke-NativeTool $script:Binary @("genesis", "validate", "--home", $node0) | Out-Null
    $recOut = Join-Path $script:NetDir "reconcile-report.json"
    Invoke-NativeTool $script:Reconcilectl @("check", "-genesis", $genPath, "-out", $recOut) | Out-Null
    $sha = (Get-FileHash -Algorithm SHA256 -Path $genPath).Hash.ToLower()
    Set-Content -Path (Join-Path $script:NetDir "genesis.sha256") -Value $sha -Encoding ASCII
    Write-Host "MAINNET_INIT_OK chain_id=$ChainId validators=$Nodes min_gas_prices=$($script:MinGasPrice) sha256=$sha"
}

function Start-Mainnet {
    $pids = @()
    for ($i = 0; $i -lt $Nodes; $i++) {
        $nodeHome = Get-NodeHome $i
        if (-not (Test-Path (Join-Path $nodeHome "config/genesis.json"))) {
            throw "node$i not initialized; run -Action init first"
        }
        $proc = Start-Process -FilePath $script:Binary `
            -ArgumentList @("start", "--home", $nodeHome, "--minimum-gas-prices", $script:MinGasPrice) `
            -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $nodeHome "node.log") `
            -RedirectStandardError (Join-Path $nodeHome "node.err.log")
        Set-Content (Join-Path $nodeHome "node.pid") $proc.Id
        $pids += $proc.Id
        Write-Host "mainnet node$i started (pid=$($proc.Id), rpc=$(Get-Port $i 26657))"
        if ($i -lt ($Nodes - 1)) { Start-Sleep -Seconds 3 }
    }
    return $pids
}

function Stop-Mainnet {
    for ($i = 0; $i -lt $Nodes; $i++) {
        $pidFile = Join-Path (Get-NodeHome $i) "node.pid"
        if (Test-Path $pidFile) {
            $npid = [int](Get-Content $pidFile -Raw).Trim()
            Stop-Process -Id $npid -Force -ErrorAction SilentlyContinue
            Remove-Item $pidFile -Force -ErrorAction SilentlyContinue
        }
    }
    Start-Sleep -Seconds 2
    Write-Host "Stopped mainnet nodes"
}

function Wait-Rpc([scriptblock]$Check, [int]$Attempts = 60) {
    for ($a = 0; $a -lt $Attempts; $a++) {
        Start-Sleep -Seconds 2
        try {
            $v = & $Check
            if ($null -ne $v) { return $v }
        } catch { }
    }
    throw "RPC condition timed out"
}

function Submit-MainnetTx([string[]]$TxArgs) {
    $nodeHome = Get-NodeHome 0
    $rpc = Get-Port 0 26657
    $allArgs = @("tx") + $TxArgs + @(
        "--from", "validator", "--keyring-backend", "test", "--home", $nodeHome,
        "--chain-id", $ChainId, "--node", "tcp://127.0.0.1:$rpc",
        "--yes", "--gas", "400000", "--fees", $script:TxFee, "--output", "json"
    )
    for ($t = 1; $t -le 5; $t++) {
        try {
            $raw = Invoke-NativeTool $script:Binary $allArgs
            $resp = $raw | ConvertFrom-Json
            if ($resp.code -ne 0) { throw "tx rejected: code=$($resp.code) log=$($resp.raw_log)" }
            return $resp.txhash
        } catch {
            if ($t -eq 5) { throw }
            Start-Sleep -Seconds 3
        }
    }
}

function Get-MainnetStatus {
    $st = Invoke-RestMethod "http://127.0.0.1:26657/status" -TimeoutSec 3
    $vals = Invoke-RestMethod "http://127.0.0.1:26657/validators" -TimeoutSec 3
    Write-Host "chain=$($st.result.node_info.network) height=$($st.result.sync_info.latest_block_height) catching_up=$($st.result.sync_info.catching_up) validators=$($vals.result.validators.Count)"
}

function Test-Mainnet {
    Initialize-Mainnet
    Start-Mainnet | Out-Null
    try {
        $rpc = Get-Port 0 26657
        $st = Wait-Rpc {
            $s = Invoke-RestMethod "http://127.0.0.1:$rpc/status" -TimeoutSec 2
            if ([int64]$s.result.sync_info.latest_block_height -ge 3 -and -not $s.result.sync_info.catching_up) { $s } else { $null }
        }
        if ($st.result.node_info.network -ne $ChainId) {
            throw "unexpected chain_id=$($st.result.node_info.network)"
        }
        $vals = @((Invoke-RestMethod "http://127.0.0.1:$rpc/validators" -TimeoutSec 3).result.validators)
        if ($vals.Count -ne $Nodes) { throw "expected $Nodes validators, got $($vals.Count)" }
        Write-Host "MAINNET_BLOCKS_OK chain=$($st.result.node_info.network) height=$($st.result.sync_info.latest_block_height) validators=$($vals.Count)"

        # 1. Unlocked PER-M regulated market right with open FreeWithPolicy transferability
        $defHex = (Invoke-NativeTool $script:Perctl @(
            "build-definition",
            "-issuer", "did:pokd:mainnet-issuer",
            "-holder", "did:pokd:mainnet-holder1",
            "-classification", "PER-M",
            "-profile", "regulated",
            "-category", "revenue",
            "-transferability", "free_with_policy",
            "-provider-class", "psp-live",
            "-permissions", "view,exercise,transfer",
            "-revokers", "issuer,holder"
        )).Trim()
        $rightsId = (Invoke-NativeTool $script:Perctl @("id", "-definition", $defHex)).Trim()

        Submit-MainnetTx @("rights", "issue-right", "--definition", $defHex) | Out-Null
        Wait-Rpc { try { $r = Invoke-NativeTool $script:Binary @("query", "rights", "right", $rightsId, "--node", "tcp://127.0.0.1:$rpc", "--output", "json"); if (($r | ConvertFrom-Json).right.state -eq "issued") { $r } } catch { $null } } | Out-Null

        Submit-MainnetTx @("rights", "activate-right", "--definition", $defHex, "--action-seq", "1") | Out-Null
        Wait-Rpc { try { $r = Invoke-NativeTool $script:Binary @("query", "rights", "right", $rightsId, "--node", "tcp://127.0.0.1:$rpc", "--output", "json"); if (($r | ConvertFrom-Json).right.state -eq "active") { $r } } catch { $null } } | Out-Null

        Submit-MainnetTx @("rights", "transfer-right", "--definition", $defHex, "--action-seq", "2", "--new-holder-did", "did:pokd:mainnet-holder2") | Out-Null
        $rightState = Wait-Rpc { try { $r = (Invoke-NativeTool $script:Binary @("query", "rights", "right", $rightsId, "--node", "tcp://127.0.0.1:$rpc", "--output", "json")) | ConvertFrom-Json; if ($r.right.holder_ref -eq "did:pokd:mainnet-holder2") { $r } } catch { $null } }
        Write-Host "MAINNET_PERM_TRANSFER_OK rights_id=$rightsId new_holder=$($rightState.right.holder_ref)"

        # 2. Unlocked nodecapital C/D project + support intent without mandatory LegalReviewHash
        $hash64 = "aa" * 32
        Submit-MainnetTx @("nodecapital", "register-node", "--node-id", "mn-home-1", "--operator-did", "did:pokd:mainnet-issuer", "--node-type", "home", "--services", "rpc", "--region", "global") | Out-Null
        Submit-MainnetTx @(
            "nodecapital", "publish-project",
            "--project-id", "proj-cd-1",
            "--operator-did", "did:pokd:mainnet-issuer",
            "--node-id", "mn-home-1",
            "--node-type", "home",
            "--budget-amount", "10000",
            "--currency", "USD",
            "--title-hash", $hash64,
            "--equipment-hash", $hash64,
            "--use-of-funds-hash", $hash64,
            "--operations-plan-hash", $hash64,
            "--service-capacity-hash", $hash64,
            "--customer-proof-hash", $hash64,
            "--operating-cost-hash", $hash64,
            "--risk-disclosure-hash", $hash64,
            "--exit-terms-hash", $hash64,
            "--support-types", "C,D"
        ) | Out-Null
        Submit-MainnetTx @(
            "nodecapital", "record-support-intent",
            "--intent-id", "intent-cd-1",
            "--project-id", "proj-cd-1",
            "--supporter-did", "did:pokd:mainnet-holder1",
            "--support-type", "C",
            "--amount", "500",
            "--currency", "USD",
            "--terms-hash", $hash64
        ) | Out-Null
        Write-Host "MAINNET_NODECAPITAL_CD_OK project=proj-cd-1 intent=intent-cd-1"

        Write-Host "MAINNET_E2E_PASS chain=$ChainId"
    } finally {
        Stop-Mainnet
    }
}

switch ($Action) {
    "init"   { Initialize-Mainnet }
    "start"  { Start-Mainnet | Out-Null }
    "stop"   { Stop-Mainnet }
    "status" { Get-MainnetStatus }
    "test"   { Test-Mainnet }
}
