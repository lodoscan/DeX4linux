Write-Host "===============================================" -ForegroundColor Cyan
Write-Host "       DeX4linux - Windows 11 Setup            " -ForegroundColor Cyan
Write-Host "===============================================" -ForegroundColor Cyan

Write-Host "[*] Installing scrcpy (includes ADB) via winget..."
winget install --id=Genymobile.scrcpy -e --accept-package-agreements --accept-source-agreements

$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if ($isAdmin) {
    Write-Host "[*] Enabling Windows 11 Wireless Display (Miracast Receiver)..."
    Add-WindowsCapability -Online -Name "App.WirelessDisplay.Connect~~~~0.0.1.0"
    Write-Host "[+] Setup complete! Run dex.bat to start Samsung DeX." -ForegroundColor Green
} else {
    Write-Host "[!] Run PowerShell as Administrator to auto-enable 'Wireless Display', or enable it manually:" -ForegroundColor Yellow
    Write-Host "    Settings > System > Optional features > View features > Wireless Display" -ForegroundColor Yellow
}
