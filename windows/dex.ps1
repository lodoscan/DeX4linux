Add-Type @"
using System;
using System.Runtime.InteropServices;
public class Win32Window {
    [DllImport("user32.dll")]
    public static extern bool ShowWindowAsync(IntPtr hWnd, int nCmdShow);
}
"@

Write-Host "===============================================" -ForegroundColor Cyan
Write-Host "      DeX4linux (Windows 11 Miracast + scrcpy) " -ForegroundColor Cyan
Write-Host "===============================================" -ForegroundColor Cyan

$adbDevices = adb devices | Select-String -Pattern "\tdevice$"
if (-not $adbDevices) {
    Write-Host "[!] No ADB device connected." -ForegroundColor Red
    Write-Host "[!] Connect your phone via USB or run 'adb connect <IP>:<PORT>' first." -ForegroundColor Yellow
    Pause
    exit 1
}
$device = ($adbDevices[0].ToString() -split "\t")[0]
Write-Host "[*] ADB device ready: $device" -ForegroundColor Green

Start-Process "ms-projection:"
Write-Host "[*] Miracast receiver launched. Enable 'DeX' on your Samsung phone and select this PC." -ForegroundColor Cyan
Write-Host "[*] Waiting for Samsung DeX connection..."

function Get-DexDisplayId {
    $displays = adb -s $device shell dumpsys display 2>$null
    foreach ($line in $displays) {
        if ($line -match 'DisplayInfo\{.*displayId\s+([1-9][0-9]*)' -and $line -notmatch 'type INTERNAL' -and $line -notmatch 'state OFF') {
            return $Matches[1]
        }
    }
    return $null
}

$displayId =$null
while (-not $displayId) {
    if ((adb -s $device get-state 2>$null) -ne "device") {
        Write-Host "[!] ADB connection lost." -ForegroundColor Red
        exit 1
    }
    $displayId = Get-DexDisplayId
    if (-not $displayId) { Start-Sleep -Milliseconds 750 }
}

Start-Sleep -Milliseconds 800
Get-Process | Where-Object { $_.ProcessName -match "Receiver\vert{}Connect" -and $_.MainWindowHandle -ne 0 } | ForEach-Object {
    [Win32Window]::ShowWindowAsync($_.MainWindowHandle, 6) | Out-Null
}

$helpOut = (scrcpy --help 2>&1) -join "`n"
$argsList = @("-s", $device, "--display-id=$displayId")
if ($helpOut -match "--keyboard") { $argsList += "--keyboard=uhid" }
if ($helpOut -match "--mouse") { $argsList += "--mouse=uhid" }
if ($helpOut -match "--video-codec") { $argsList += @("--video-codec=h265", "--video-bit-rate=16M") }
if ($helpOut -match "--turn-screen-off") { $argsList += "--turn-screen-off" }
if ($helpOut -match "--stay-awake") { $argsList += "--stay-awake" }
if ($helpOut -match "--window-title") { $argsList += "--window-title=Samsung DeX" }

Write-Host "[+] DeX connected! Launching scrcpy on Display $displayId..." -ForegroundColor Green
$scrcpyProc = Start-Process -FilePath "scrcpy" -ArgumentList $argsList -PassThru

while (-not $scrcpyProc.HasExited) {
    Start-Sleep -Seconds 1
    if (-not (Get-DexDisplayId)) {
        Write-Host "[*] Samsung DeX disconnected. Closing scrcpy..." -ForegroundColor Yellow
        Stop-Process -Id $scrcpyProc.Id -Force -ErrorAction SilentlyContinue
        break
    }
}
