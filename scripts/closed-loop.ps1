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
    [string]$Apk = "$env:TEMP\opencode\pokd-android\app\build\outputs\apk\debug\app-debug.apk",
    [string]$AVD = "pokd",
    [switch]$Tcg,
    [int]$BootTimeoutMinutes = 10
)

$ErrorActionPreference = "Continue"
$root = Split-Path -Parent $PSScriptRoot
$sdk = Join-Path $env:LOCALAPPDATA "Android\Sdk"
$adb = Join-Path $sdk "platform-tools\adb.exe"
$emulator = Join-Path $sdk "emulator\emulator.exe"
$buildDir = Join-Path $root "chain\build"
$env:Path = [System.Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [System.Environment]::GetEnvironmentVariable('Path','User')

function Wait-Height([int]$Target, [int]$Attempts = 90) {
    for ($i = 0; $i -lt $Attempts; $i++) {
        Start-Sleep -Seconds 2
        try {
            $st = Invoke-RestMethod "http://127.0.0.1:26657/status" -TimeoutSec 2
            if ([int64]$st.result.sync_info.latest_block_height -ge $Target) { return [int64]$st.result.sync_info.latest_block_height }
        } catch { }
    }
    return 0
}

$gwProc = $null
try {
    Write-Host "=== localnet init ==="
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $root "scripts\localnet.ps1") -Action init *> (Join-Path $buildDir "cl-init.log")
    Write-Host "=== localnet start ==="
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $root "scripts\localnet.ps1") -Action start *> (Join-Path $buildDir "cl-start.log")
    $h = Wait-Height 10
    Write-Host "height=$h"
    if ($h -eq 0) { throw "localnet did not reach height 10" }

    Write-Host "=== gateway start ==="
    $gwExe = Join-Path $buildDir "mobilegw.exe"
    $gwProc = Start-Process -FilePath $gwExe -ArgumentList @(
        "-pokdd", (Join-Path $buildDir "pokdd.exe"),
        "-home", (Join-Path $buildDir "localnet\node0"),
        "-chain-id", "pokd-localnet-1",
        "-node", "tcp://127.0.0.1:26657",
        "-rpc", "http://127.0.0.1:26657",
        "-listen", "127.0.0.1:8080"
    ) -PassThru -NoNewWindow -RedirectStandardOutput (Join-Path $buildDir "mobilegw.log") -RedirectStandardError (Join-Path $buildDir "mobilegw.err.log")
    Write-Host "gateway pid=$($gwProc.Id)"
    Start-Sleep -Seconds 3
    $info = Invoke-RestMethod "http://127.0.0.1:8080/info" -TimeoutSec 5
    Write-Host "gateway info: owner=$($info.owner_address) chain=$($info.chain_id)"

    Write-Host "=== emulator start ==="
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
    Write-Host "emulator pid=$($emuProc.Id)"

    $booted = $false
    $bootAttempts = [int]($BootTimeoutMinutes * 60 / 4)
    for ($i = 0; $i -lt $bootAttempts; $i++) {
        Start-Sleep -Seconds 4
        if ($emuProc.HasExited) {
            Write-Host "emulator exited early code=$($emuProc.ExitCode)"
            Get-Content $emuLog -Tail 15 -ErrorAction SilentlyContinue
            Get-Content (Join-Path $buildDir "emulator.err.log") -Tail 15 -ErrorAction SilentlyContinue
            break
        }
        $b = (& $adb shell getprop sys.boot_completed 2>$null)
        if ($b -and $b.Trim() -eq "1") { $booted = $true; break }
    }
    Write-Host "booted=$booted"
    if (-not $booted) { throw "emulator did not boot" }

    Write-Host "=== install + launch ==="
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
        Write-Host "CLOSED_LOOP_PASS"
    } else {
        Write-Host "CLOSED_LOOP_FAIL pomv=$pomv"
    }
}
finally {
    & $adb emu kill *> $null
    if ($gwProc) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $root "scripts\localnet.ps1") -Action stop *> $null
}
