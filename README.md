# OpenDeX

[![Latest Release](https://img.shields.io/github/v/release/lodoscan/OpenDeX?style=flat-square)](https://github.com/lodoscan/OpenDeX/releases/latest)
[![Build Status](https://img.shields.io/github/actions/workflow/status/lodoscan/OpenDeX/release.yml?style=flat-square&label=build)](https://github.com/lodoscan/OpenDeX/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/github/license/lodoscan/OpenDeX?style=flat-square)](LICENSE)

Cross-platform **Samsung DeX** launcher for **Linux (all distributions)** and **Windows 11**. It triggers Samsung DeX mode via Miracast, hides the laggy Miracast video window, and renders the DeX desktop over `scrcpy` with full keyboard and mouse support.

---

## Prebuilt Downloads

Download the latest binaries (`opendex-linux-amd64`, `opendex.exe`, and `SHA256SUMS.txt`) from the [GitHub Releases page](https://github.com/lodoscan/OpenDeX/releases/latest).

---

> **Prerequisite — USB Debugging:** Enable **Developer options → USB debugging** on your Samsung phone and accept the computer authorization prompt so `adb` and `scrcpy` can detect the DeX display.

## Linux Installation (All Distros: Arch, Ubuntu/Debian, Fedora, openSUSE, Void, Alpine)

### Automatic Install
```bash
git clone https://github.com/lodoscan/OpenDeX.git
cd OpenDeX
chmod +x install.sh
./install.sh
```
*Supports both **X11** (`xdotool`/`wmctrl`) and **Wayland** (`kdotool`/`hyprctl`/`swaymsg`), plus `systemd`, `OpenRC`, and `runit`.*

### Build from Source
Requires Go (`go.mod` version):
```bash
make linux        # builds dist/opendex-linux-amd64
make install      # installs to /usr/local/bin/opendex
make windows      # cross-compiles windows/opendex.exe
make all          # builds both Linux and Windows binaries
```

### Usage on Linux
1. Connect your Samsung phone via USB or Wireless ADB (`adb devices`).
2. Run `opendex` (or `dex`) in terminal, or launch **Dex** from your application menu.
3. On your Samsung phone, open Quick Settings → tap **DeX** → select your PC.

---

## Windows 11 Installation & Usage

Windows 11 includes a built-in Miracast receiver (*Wireless Display*), so no third-party Miracast daemon is needed.

### 1. Setup (One-Time)
Install `scrcpy` (which includes `adb`) and enable **Wireless Display**:
```powershell
winget install Genymobile.scrcpy
```
Then enable **Settings → System → Optional features → View features → Wireless Display** *(or run `windows\install.ps1` as Administrator)*.

### 2. Usage on Windows 11
1. Download `opendex.exe` from [Releases](https://github.com/lodoscan/OpenDeX/releases/latest) (or run `make windows`).
2. Place `opendex.exe` in a folder on your `PATH` or alongside `scrcpy.exe` and `adb.exe`.
3. Connect your Samsung phone via USB or Wireless ADB (`adb connect <IP>:<PORT>`).
4. Run `.\opendex.exe` in PowerShell or Command Prompt.
5. On your Samsung phone, open Quick Settings → tap **DeX** → select your PC.
6. Once DeX activates, `opendex.exe` minimizes the Windows Wireless Display window and opens `scrcpy`.

---

## Configuración 100 % Inalámbrica (Miracast + Wireless ADB)

Para usar **OpenDeX** sin cables, el teléfono debe conectarse por **Miracast** (para activar DeX) y por **Depuración inalámbrica ADB** (para `scrcpy`).

### Requisitos de red en Linux
`miracle-wifid` necesita controlar una interfaz Wi-Fi en exclusiva para crear el enlace Wi-Fi Direct:
- **PC por Ethernet + tarjeta Wi-Fi libre** *(recomendado — `dex-mirror` libera solo la interfaz Wi-Fi sin cortar Ethernet)*.
- **Dos tarjetas Wi-Fi** en el PC.

### Paso 1: Activar Depuración Inalámbrica en el Samsung
1. **Ajustes → Acerca del teléfono → Información de software** → pulsa 7 veces **Número de compilación**.
2. **Ajustes → Opciones de desarrollador** → activa **Depuración inalámbrica** y entra en su menú.

### Paso 2: Emparejar y conectar ADB desde el PC
1. En el teléfono pulsa **Emparejar dispositivo con código de emparejamiento** y ejecuta en el PC (solo la primera vez):
   ```bash
   adb pair <IP>:<PUERTO_EMPAREJAMIENTO>
   ```
2. Conecta usando el puerto principal que muestra la pantalla de *Depuración inalámbrica*:
   ```bash
   adb connect <IP>:<PUERTO_CONEXION>
   adb devices
   ```

### Paso 3: Iniciar DeX inalámbrico
Ejecuta `opendex` (Linux) o `opendex.exe` (Windows 11) y activa **DeX** desde los ajustes rápidos de tu teléfono.

## License

Distributed under the MIT License. See [LICENSE](LICENSE) for details.
