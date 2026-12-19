#Requires -Version 5.1
<#
.SYNOPSIS
  POKD Android offline/recovery test (gate M5): localnet + gateway + emulator.

.DESCRIPTION
  1. Boots chain + gateway + accelerated emulator, installs the APK.
  2. Runs the full autopilot verification loop online; captures the device DID.
  3. Enables airplane mode, force-stops the app, relaunches it offline and
     asserts the UI comes up without crashing (offline launch).
  4. Disables airplane mode, relaunches with autopilot, asserts the SAME DID
     (wrapped identity survived offline + process death) and a fresh
     attestation round reaches PoMV again.
  Prints OFFLINE_RECOVERY_PASS on success. Requires WHPX acceleration
  (emulator-check accel = 0) — TCG software emulation does not execute
  guests on the reference host (see MAINNET_READINESS M3 notes).

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts/offline-recovery.ps1
#>
param(
    [string]$Apk = "",
    [string]$AVD = "",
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

$progressLog = Join-Path $buildDir "offline-recovery-progress.log"
function Log-Step([string]$Msg) {
    $line = "$(Get-Date -Format HH:mm:ss) $Msg"
    Write-Host $line
    Add-Content -Path $progressLog -Value $line
}
function Invoke-LocalnetAction([string]$ActionName, [string]$LogBase) {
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
    for ($i = 0; $i -lt $Attempts; $i++) {
        Start-Sleep -Seconds 2
        try {
            $raw = & curl.exe --silent --max-time 3 "http://127.0.0.1:26657/status" 2>$null
            if ($raw) {
                $h = [int64](($raw | ConvertFrom-Json).result.sync_info.latest_block_height)
                if ($h -ge $Target) { return $h }
            }
        } catch { }
    }
    return 0
}

function Get-UiText {
    & $adb shell uiautomator dump /sdcard/win.xml *> $null
    & $adb pull /sdcard/win.xml (Join-Path $buildDir "win-offline.xml") *> $null
    $xml = Get-Content (Join-Path $buildDir "win-offline.xml") -Raw -ErrorAction SilentlyContinue
    if (-not $xml) { return "" }
    return ($xml -replace "&#10;", "`n")
}

function Wait-Pomv([string]$Phase) {
    for ($i = 0; $i -lt 40; $i++) {
        $text = Get-UiText
        if ($text -match 'POMV_RECORDS=([0-9]+)') {
            $n = [int]$Matches[1]
            if ($n -gt 0) { Log-Step "$Phase POMV_RECORDS=$n (attempt $i)"; return $text }
        }
        if ($text -match 'FAIL:') { Log-Step "$Phase app FAIL: $($text.Substring(0, [Math]::Min(300, $text.Length)))"; return $null }
        Start-Sleep -Seconds 6
    }
    return $null
}

function Get-Did([string]$Text) {
    if ($Text -match 'did=(did:pokd:android-[0-9a-f]+)') { return $Matches[1] }
    return $null
}

$gwProc = $null
try {
    Log-Step "=== localnet init/start ==="
    Invoke-LocalnetAction "init" "off-init"
    Invoke-LocalnetAction "start" "off-start"
    $h = Wait-Height 10
    Log-Step "height=$h"
    if ($h -eq 0) { throw "localnet did not reach height 10" }

    Log-Step "=== gateway start ==="
    $gwProc = Start-Process -FilePath (Join-Path $buildDir "mobilegw.exe") -ArgumentList @(
        "-pokdd", (Join-Path $buildDir "pokdd.exe"),
        "-home", (Join-Path $buildDir "localnet\node0"),
        "-chain-id", "pokd-localnet-1",
        "-node", "tcp://127.0.0.1:26657",
        "-rpc", "http://127.0.0.1:26657",
        "-listen", "127.0.0.1:8080"
    ) -PassThru -NoNewWindow -RedirectStandardOutput (Join-Path $buildDir "mobilegw.log") -RedirectStandardError (Join-Path $buildDir "mobilegw.err.log")
    $info = $null
    for ($i = 0; $i -lt 20 -and $null -eq $info; $i++) {
        Start-Sleep -Seconds 1
        try { $info = Invoke-RestMethod "http://127.0.0.1:8080/info" -TimeoutSec 3 } catch { }
    }
    if ($null -eq $info) { throw "gateway did not become ready" }
    Log-Step "gateway ready owner=$($info.owner_address)"

    Log-Step "=== emulator start ==="
    & $adb emu kill *> $null
    Start-Sleep -Seconds 2
    $emuProc = Start-Process -FilePath $emulator -ArgumentList @(
        "-avd", $AVD, "-no-window", "-no-audio", "-gpu", "swiftshader_indirect", "-no-snapshot-save", "-wipe-data"
    ) -PassThru -NoNewWindow -RedirectStandardOutput (Join-Path $buildDir "emulator.log") -RedirectStandardError (Join-Path $buildDir "emulator.err.log")
    $booted = $false
    $bootAttempts = [int]($BootTimeoutMinutes * 60 / 4)
    for ($i = 0; $i -lt $bootAttempts; $i++) {
        Start-Sleep -Seconds 4
        $b = (& $adb shell getprop sys.boot_completed 2>$null)
        if ($b -and $b.Trim() -eq "1") { $booted = $true; break }
    }
    Log-Step "booted=$booted"
    if (-not $booted) { throw "emulator did not boot" }
    Start-Sleep -Seconds 8

    Log-Step "=== install + online loop ==="
    & $adb install -r $Apk *> $null
    # Guest networking can lag boot_completed; wait for two consecutive
    # successful TCP connects to the gateway before first launch.
    $consecutive = 0
    for ($i = 0; $i -lt 40 -and $consecutive -lt 2; $i++) {
        $nc = (& $adb shell "toybox nc -w 3 10.0.2.2 8080 < /dev/null; echo ok" 2>$null)
        if ($nc -match 'ok') { $consecutive++ } else { $consecutive = 0 }
        Start-Sleep -Seconds 4
    }
    Log-Step "gateway reachable before first launch=$($consecutive -ge 2)"
    if ($consecutive -lt 2) { throw "guest network never reached gateway after boot" }
    & $adb shell am start -n org.pokd.verifier/.MainActivity --es autopilot 1 *> $null
    $text1 = Wait-Pomv "online"
    if ($null -eq $text1) { throw "online loop did not reach PoMV" }
    $did1 = Get-Did $text1
    Log-Step "online DID=$did1"
    if (-not $did1) { throw "could not parse DID from online run" }

    Log-Step "=== airplane mode ON: offline launch must not crash ==="
    & $adb shell cmd connectivity airplane-mode enable 2>$null
    Start-Sleep -Seconds 3
    $am = (& $adb shell settings get global airplane_mode_on 2>$null)
    Log-Step "airplane_mode_on=$am"
    & $adb shell am force-stop org.pokd.verifier *> $null
    & $adb shell am start -n org.pokd.verifier/.MainActivity *> $null
    Start-Sleep -Seconds 6
    $pidNow = (& $adb shell pidof org.pokd.verifier 2>$null)
    $offlineText = Get-UiText
    & $adb shell screencap -p /sdcard/offline.png *> $null
    & $adb pull /sdcard/offline.png (Join-Path $root "mobile\offline-recovery.png") *> $null
    if (-not $pidNow) { throw "app process died while offline" }
    if ($offlineText -notmatch 'POKD Mobile Verifier') { throw "app UI did not come up offline" }
    Log-Step "offline launch OK (pid=$pidNow, UI present, screenshot saved)"

    Log-Step "=== airplane mode OFF: recovery loop must reuse identity ==="
    & $adb shell cmd connectivity airplane-mode disable 2>$null
    Start-Sleep -Seconds 3
    # Require two consecutive successful connects 5s apart: guest WiFi
    # re-association after airplane toggle can flap briefly even after a
    # first TCP success (observed app connect failure right after nc ok).
    $netOk = $false
    $consecutive = 0
    for ($i = 0; $i -lt 30 -and -not $netOk; $i++) {
        $nc = (& $adb shell "toybox nc -w 3 10.0.2.2 8080 < /dev/null; echo ok" 2>$null)
        if ($nc -match 'ok') { $consecutive++ } else { $consecutive = 0 }
        if ($consecutive -ge 2) { $netOk = $true }
        Start-Sleep -Seconds 5
    }
    Log-Step "gateway reachable again=$netOk (consecutive=$consecutive)"
    if (-not $netOk) { throw "network did not recover after airplane off" }
    Start-Sleep -Seconds 10
    $text2 = $null
    for ($launchAttempt = 1; $launchAttempt -le 2 -and $null -eq $text2; $launchAttempt++) {
        & $adb shell am force-stop org.pokd.verifier *> $null
        & $adb shell am start -n org.pokd.verifier/.MainActivity --es autopilot 1 *> $null
        $text2 = Wait-Pomv "recovery $launchAttempt"
        if ($null -eq $text2) { Log-Step "recovery launch $launchAttempt failed; retrying once after settle"; Start-Sleep -Seconds 10 }
    }
    if ($null -eq $text2) { throw "recovery loop did not reach PoMV" }
    $did2 = Get-Did $text2
    Log-Step "recovery DID=$did2"
    if ($did2 -ne $did1) { throw "identity changed across offline/recovery: $did1 -> $did2" }

    Log-Step "OFFLINE_RECOVERY_PASS did=$did1 (identity persisted, offline launch ok, loop recovered)"
}
finally {
    & $adb emu kill *> $null
    if ($gwProc) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    try { Invoke-LocalnetAction "stop" "off-stop" } catch { Write-Host "localnet stop failed: $_" }
}
