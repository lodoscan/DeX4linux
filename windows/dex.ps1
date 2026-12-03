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

# Check ADB device first
$adbDevices = adb devices | Select-String -Pattern "\tdevice$"
if (-not $adbDevices) {
    Write-Host "[!] No ADB device connected." -ForegroundColor Red
    Write-Host "[!] Connect your phone via USB or run 'adb connect <IP>:<PORT>' first." -ForegroundColor Yellow
    Pause
    exit 1
}
$device = ($adbDevices[0].ToString() -split "\t")[0]
Write-Host "[*] ADB device ready: $device" -ForegroundColor Green

# Launch Windows 11 native Wireless Display (Miracast receiver)
Write-Host "[*] Launching Windows Wireless Display receiver..."
Start-Process "ms-projection:"

Write-Host "---------------------------------------------------------"
Write-Host "[*] READY! On your Samsung phone:" -ForegroundColor Cyan
Write-Host "    Open Quick Settings -> tap 'DeX' -> select this PC."
Write-Host "---------------------------------------------------------"
Write-Host "[*] Waiting for Samsung DeX secondary display (Display 2)..."

$dexReady =$false
for ($i = 0; $i -lt 60; $i++) {$displays = adb -s $device shell dumpsys display 2>$null
    if ($displays -match "Display 2" -or $displays -match "mDisplayId=2") {
        $dexReady =$true
        break
    }
    Start-Sleep -Seconds 2
}

if (-not $dexReady) {
    Write-Host "[!] Timed out waiting for DeX display." -ForegroundColor Red
    Pause
    exit 1
}

# Minimize the Windows Wireless Display / Connect receiver window
Start-Sleep -Seconds 2
Get-Process | Where-Object { $_.ProcessName -match "Receiver\vert{}Connect" -and $_.MainWindowHandle -ne 0 } | ForEach-Object {
    [Win32Window]::ShowWindowAsync($_.MainWindowHandle, 6) | Out-Null
}

Write-Host "[+] DeX detected! Launching scrcpy on Display 2..." -ForegroundColor Green
scrcpy -s $device --display-id=2
