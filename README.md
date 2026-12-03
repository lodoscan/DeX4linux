# DeX4linux

A lightweight Bash wrapper for Arch Linux that spoofs a Miracast sink via `miraclecast` to trigger Samsung DeX mode, minimizes the GStreamer window, and attaches `scrcpy` to secondary display `2` for low-latency rendering and keyboard/mouse input.

## Dependencies
- `scrcpy`
- `android-tools` (`adb`)
- `miraclecast`
- `expect`
- `xdotool`

## Files
- `bin/dex` — Terminal-detecting launcher that runs `dex-mirror` and `dex-cast`
- `bin/dex-mirror` — Starts `miracle-wifid` and `miracle-sinkctl` (temporarily stops `NetworkManager`)
- `bin/dex-cast` — Minimizes `gstplayer` and launches `scrcpy` on `--display-id=2`
- `desktop/dex.desktop` & `desktop/dex.svg` — Application menu entry and icon

---

## Configuración 100 % Inalámbrica (Miracast + Wireless ADB)

Para usar **DeX4linux** sin cables, el teléfono debe conectarse por **Miracast** (para activar el modo DeX) y por **Depuración inalámbrica ADB** (para transmitir imagen, teclado y ratón con baja latencia mediante `scrcpy`).

### Requisitos de red en el PC
Dado que `miracle-wifid` toma el control exclusivo de una interfaz Wi-Fi para crear el enlace Wi-Fi Direct, necesitas una de estas configuraciones:
- **PC conectado por cable Ethernet** al router y tarjeta Wi-Fi libre para Miracast *(recomendado)*.
- **Dos tarjetas Wi-Fi** en el PC (una conectada al router y otra libre para Miracast).

> **Nota si usas Ethernet:** Por defecto, `bin/dex-mirror` ejecuta `systemctl stop NetworkManager`, lo cual desconecta también el cable Ethernet. Para evitarlo, edita `bin/dex-mirror` y reemplaza `systemctl stop NetworkManager` por `nmcli device set wlan0 managed no` (cambiando `wlan0` por tu interfaz Wi-Fi) y `systemctl start NetworkManager` por `nmcli device set wlan0 managed yes`.

### Paso 1: Activar la Depuración Inalámbrica en el Samsung
1. Abre **Ajustes > Acerca del teléfono > Información de software** y pulsa 7 veces sobre **Número de compilación**.
2. Entra en **Ajustes > Opciones de desarrollador**.
3. Activa **Depuración inalámbrica** (y marca *Permitir siempre en esta red*).
4. Toca dentro del texto **Depuración inalámbrica** para abrir su menú.

### Paso 2: Emparejar y conectar ADB en Arch Linux
1. En el menú de **Depuración inalámbrica** del teléfono, pulsa **Emparejar dispositivo con código de emparejamiento**.
2. En tu PC, ejecuta el comando con la IP, puerto y código que muestra el teléfono (solo necesario la primera vez):
   ```bash
   adb pair <IP>:<PUERTO_EMPAREJAMIENTO>
   ```
3. Una vez emparejado, mira la **Dirección IP y puerto** principal en la pantalla de *Depuración inalámbrica* del teléfono (el puerto cambia respecto al anterior) y conecta:
   ```bash
   adb connect <IP>:<PUERTO_CONEXION>
   ```
4. Verifica que el teléfono aparezca listado como `device`:
   ```bash
   adb devices
   ```

### Paso 3: Iniciar DeX inalámbrico
1. Abre **Dex** desde tu menú de aplicaciones o ejecuta `dex` en la terminal.
2. En tu teléfono Samsung, baja el panel de ajustes rápidos, pulsa **DeX** y selecciona tu PC.
3. `dex-cast` minimizará automáticamente la ventana de Miracast y abrirá `scrcpy` con tu escritorio DeX de forma inalámbrica.
