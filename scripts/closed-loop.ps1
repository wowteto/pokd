#Requires -Version 5.1
<#
.SYNOPSIS
  POKD Android closed-loop test: localnet + mobile gateway + emulator + app.

.DESCRIPTION
  1. Initializes and starts the 4-validator tokenless localnet.
  2. Starts the mobile gateway (chain/build/mobilegw.exe) on 127.0.0.1:8080
     (the emulator reaches the host loopback via 10.0.2.2; the gateway refuses
     non-loopback binds without an auth token — audit F-03).
  3. Boots the `pokd` AVD headless and installs the debug APK.
  4. Launches the app with autopilot=1 (register -> task -> verify -> sign -> submit -> PoMV poll).
  5. Polls the UI dump for POMV_RECORDS>0, captures a screenshot, stops everything.

.PARAMETER Apk
  Path to app-debug.apk (built from mobile/android in an ASCII path).

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts/closed-loop.ps1
#>
param(
    [string]$Apk = "",
    [string]$AVD = "",
    [switch]$Tcg,
    [int]$BootTimeoutMinutes = 10
)

$ErrorActionPreference = "Continue"
$root = Split-Path -Parent $PSScriptRoot
if (-not $Apk) {
    $repoApk = Join-Path $root "mobile\android\app\build\outputs\apk\debug\app-debug.apk"
    $tmpApk = "$env:TEMP\opencode\pokd-android\app\build\outputs\apk\debug\app-debug.apk"
    $Apk = if (Test-Path $repoApk) { $repoApk } else { $tmpApk }
}
$sdkCandidates = @($env:ANDROID_HOME, $env:ANDROID_SDK_ROOT, (Join-Path $env:LOCALAPPDATA "Android\Sdk"), "$env:TEMP\opencode\android-tools\sdk") | Where-Object { $_ -and (Test-Path $_) }
$sdk = if ($sdkCandidates) { $sdkCandidates[0] } else { Join-Path $env:LOCALAPPDATA "Android\Sdk" }
$adb = Join-Path $sdk "platform-tools\adb.exe"
$emulator = Join-Path $sdk "emulator\emulator.exe"
if (-not $AVD) {
    $avds = @(& $emulator -list-avds 2>$null | Where-Object { $_ -and $_.Trim() })
    if ($avds -contains "pokd") { $AVD = "pokd" }
    elseif ($avds.Count -gt 0) { $AVD = $avds[0].Trim() }
    else { $AVD = "pokd" }
}
$buildDir = Join-Path $root "chain\build"
$env:Path = [System.Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [System.Environment]::GetEnvironmentVariable('Path','User')

# Progress is dual-written (host + file) so a long TCG boot remains observable
# even though redirected host output may buffer.
$progressLog = Join-Path $buildDir "closed-loop-progress.log"
function Log-Step([string]$Msg) {
    $line = "$(Get-Date -Format HH:mm:ss) $Msg"
    Write-Host $line
    Add-Content -Path $progressLog -Value $line
}
function Invoke-LocalnetAction([string]$ActionName, [string]$LogBase) {
    # Poll HasExited instead of -Wait / pipeline capture: synchronous waits
    # on a redirected stream can block forever in .NET when long-lived node
    # grandchildren keep the redirected handle open (observed twice with
    # this script; process-exit polling is immune).
    $proc = Start-Process -FilePath "powershell.exe" `
        -ArgumentList @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", (Join-Path $root "scripts\localnet.ps1"), "-Action", $ActionName) `
        -PassThru -NoNewWindow `
        -RedirectStandardOutput (Join-Path $buildDir "$LogBase.log") `
        -RedirectStandardError (Join-Path $buildDir "$LogBase.err.log")
    $deadline = (Get-Date).AddSeconds(180)
    while ($true) {
        $proc.Refresh()
        if ($proc.HasExited) { break }
        if ((Get-Date) -gt $deadline) { throw "timeout waiting for localnet $ActionName (pid $($proc.Id))" }
        Start-Sleep -Milliseconds 500
    }
    $exitCode = $null
    try { $exitCode = $proc.ExitCode } catch { }
    if ($null -ne $exitCode -and $exitCode -ne 0) { throw "localnet $ActionName failed with exit code $exitCode; see $LogBase.err.log" }
}

function Wait-Height([int]$Target, [int]$Attempts = 90) {
    # curl.exe with a hard --max-time: Invoke-RestMethod's TimeoutSec does not
    # bound response reads in PS 5.1 and can hang indefinitely against a
    # start-up RPC listener (observed; curl returns within 3s regardless).
    for ($i = 0; $i -lt $Attempts; $i++) {
        Start-Sleep -Seconds 2
        try {
            $raw = & curl.exe --silent --max-time 3 "http://127.0.0.1:26657/status" 2>$null
            if ($raw) {
                $h = [int64](($raw | ConvertFrom-Json).result.sync_info.latest_block_height)
                if ($h -ge $Target) { return $h }
            }
        } catch { }
        if ($i % 15 -eq 0) { Log-Step "waiting for height $Target (attempt $i)" }
    }
    return 0
}

$gwProc = $null
try {
    Log-Step "=== localnet init ==="
    Invoke-LocalnetAction "init" "cl-init"
    Log-Step "=== localnet start ==="
    Invoke-LocalnetAction "start" "cl-start"
    $h = Wait-Height 10
    Log-Step "height=$h"
    if ($h -eq 0) { throw "localnet did not reach height 10" }

    Log-Step "=== gateway start ==="
    $gwExe = Join-Path $buildDir "mobilegw.exe"
    $gwProc = Start-Process -FilePath $gwExe -ArgumentList @(
        "-pokdd", (Join-Path $buildDir "pokdd.exe"),
        "-home", (Join-Path $buildDir "localnet\node0"),
        "-chain-id", "pokd-localnet-1",
        "-node", "tcp://127.0.0.1:26657",
        "-rpc", "http://127.0.0.1:26657",
        "-listen", "127.0.0.1:8080"
    ) -PassThru -NoNewWindow -RedirectStandardOutput (Join-Path $buildDir "mobilegw.log") -RedirectStandardError (Join-Path $buildDir "mobilegw.err.log")
    if ($null -eq $gwProc) { throw "gateway process failed to start" }
    Log-Step "gateway pid=$($gwProc.Id)"
    $info = $null
    for ($i = 0; $i -lt 20 -and $null -eq $info; $i++) {
        Start-Sleep -Seconds 1
        try { $info = Invoke-RestMethod "http://127.0.0.1:8080/info" -TimeoutSec 3 } catch { }
    }
    if ($null -eq $info) {
        Get-Content (Join-Path $buildDir "mobilegw.err.log") -Tail 10 -ErrorAction SilentlyContinue
        throw "gateway did not become ready on 127.0.0.1:8080"
    }
    Log-Step "gateway info: owner=$($info.owner_address) chain=$($info.chain_id)"

    Log-Step "=== emulator start ==="
    & $adb emu kill *> $null
    Start-Sleep -Seconds 2
    $emuLog = Join-Path $buildDir "emulator.log"
    $emuArgs = @("-avd", $AVD, "-no-window", "-no-audio", "-gpu", "off", "-no-snapshot-save", "-wipe-data")
    if ($Tcg) {
        $env:ANDROID_I_WANT_MY_TCG = "yes"
        $emuArgs += @("-accel", "off", "-memory", "2048")
    } else {
        $emuArgs += @("-gpu", "swiftshader_indirect")
    }
    $emuProc = Start-Process -FilePath $emulator -ArgumentList $emuArgs -PassThru -NoNewWindow -RedirectStandardOutput $emuLog -RedirectStandardError (Join-Path $buildDir "emulator.err.log")
    if ($null -eq $emuProc) { throw "emulator process failed to start ($emulator)" }
    Log-Step "emulator pid=$($emuProc.Id)"

    $booted = $false
    $bootAttempts = [int]($BootTimeoutMinutes * 60 / 4)
    for ($i = 0; $i -lt $bootAttempts; $i++) {
        Start-Sleep -Seconds 4
        if ($emuProc.HasExited) {
            Log-Step "emulator exited early code=$($emuProc.ExitCode)"
            Get-Content $emuLog -Tail 15 -ErrorAction SilentlyContinue
            Get-Content (Join-Path $buildDir "emulator.err.log") -Tail 15 -ErrorAction SilentlyContinue
            break
        }
        if ($i % 60 -eq 0) { Log-Step "waiting for boot (attempt $i of $bootAttempts)" }
        $b = (& $adb shell getprop sys.boot_completed 2>$null)
        if ($b -and $b.Trim() -eq "1") { $booted = $true; break }
    }
    Log-Step "booted=$booted"
    if (-not $booted) { throw "emulator did not boot" }

    # Guest networking (wlan0/DHCP) can lag boot_completed under WHPX; give it
    # a moment so the app's first gateway connection does not race the route.
    Start-Sleep -Seconds 8

    Log-Step "=== install + launch ==="
    & $adb install -r $Apk
    & $adb shell am start -n org.pokd.verifier/.MainActivity --es autopilot 1
    Start-Sleep -Seconds 15

    $pomv = 0
    $xmlPath = Join-Path $buildDir "win.xml"
    for ($i = 0; $i -lt 40; $i++) {
        & $adb shell uiautomator dump /sdcard/win.xml *> $null
        & $adb pull /sdcard/win.xml $xmlPath *> $null
        $xml = Get-Content $xmlPath -Raw -ErrorAction SilentlyContinue
        if ($xml -match 'POMV_RECORDS=([0-9]+)') {
            $pomv = [int]$Matches[1]
            Write-Host "attempt=$i POMV_RECORDS=$pomv"
            if ($pomv -gt 0) { break }
        }
        if ($xml -match 'FAIL:') { Write-Host "app reported FAIL"; break }
        Start-Sleep -Seconds 6
    }

    & $adb shell screencap -p /sdcard/pokd.png *> $null
    & $adb pull /sdcard/pokd.png (Join-Path $root "mobile\closed-loop.png") *> $null

    Write-Host "--- UI texts ---"
    $xml = Get-Content $xmlPath -Raw -ErrorAction SilentlyContinue
    [regex]::Matches($xml, 'text="([^"]+)"') | ForEach-Object { $_.Groups[1].Value } | Where-Object { $_ } | Select-Object -First 30

    Write-Host "--- gateway log tail ---"
    Get-Content (Join-Path $buildDir "mobilegw.log") -Tail 8 -ErrorAction SilentlyContinue
    Get-Content (Join-Path $buildDir "mobilegw.err.log") -Tail 8 -ErrorAction SilentlyContinue

    if ($pomv -gt 0) {
        Log-Step "CLOSED_LOOP_PASS"
    } else {
        Log-Step "CLOSED_LOOP_FAIL pomv=$pomv"
    }
}
finally {
    & $adb emu kill *> $null
    if ($gwProc) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    try { Invoke-LocalnetAction "stop" "cl-stop" } catch { Write-Host "localnet stop failed: $_" }
}
