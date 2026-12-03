# Dex — Wireless Samsung DeX Launcher for Linux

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
