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

Write-Host "[*] Launching Windows Wireless Display receiver..."
Start-Process "ms-projection:"

Write-Host "---------------------------------------------------------"
Write-Host "[*] READY! On your Samsung phone:" -ForegroundColor Cyan
Write-Host "    Open Quick Settings -> tap 'DeX' -> select this PC."
Write-Host "---------------------------------------------------------"
Write-Host "[*] Waiting for Samsung DeX connection (scrcpy starts once DeX connects)..."

function Get-DexDisplayId {
    $displays = adb -s $device shell dumpsys display 2>$null
    $match = [regex]::Match(($displays -join "`n"), 'mDisplayId=([1-9][0-9]*)')
    if ($match.Success) {
        return $match.Groups[1].Value
    }
    return $null
}

$displayId = $null
while (-not $displayId) {
    $state = adb -s $device get-state 2>$null
    if ($state -ne "device") {
        Write-Host "[!] ADB connection lost while waiting for DeX." -ForegroundColor Red
        exit 1
    }
    $displayId = Get-DexDisplayId
    if (-not $displayId) {
        Start-Sleep -Seconds 2
    }
}

Start-Sleep -Seconds 2
Get-Process | Where-Object { $_.ProcessName -match "Receiver|Connect" -and $_.MainWindowHandle -ne 0 } | ForEach-Object {
    [Win32Window]::ShowWindowAsync($_.MainWindowHandle, 6) | Out-Null
}

Write-Host "[+] DeX connected! Launching scrcpy on Display $displayId..." -ForegroundColor Green
$scrcpyProc = Start-Process -FilePath "scrcpy" -ArgumentList "-s", $device, "--display-id=$displayId" -PassThru

while (-not $scrcpyProc.HasExited) {
    Start-Sleep -Seconds 2
    $activeDisplay = Get-DexDisplayId
    if (-not $activeDisplay) {
        Write-Host "[*] Samsung DeX disconnected. Closing scrcpy..." -ForegroundColor Yellow
        Stop-Process -Id $scrcpyProc.Id -Force -ErrorAction SilentlyContinue
        break
    }
}
