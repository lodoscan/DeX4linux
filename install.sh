#!/bin/bash
set -e

echo "==============================================="
echo "        DeX4linux Universal Installer          "
echo "==============================================="

install_packages() {
    if command -v pacman >/dev/null 2>&1; then
        echo "[*] Detected Arch-based distro (pacman)..."
        sudo pacman -S --needed --noconfirm scrcpy android-tools expect iw xdotool xorg-server-xvfb
        if ! command -v miracle-wifid >/dev/null 2>&1; then
            if command -v yay >/dev/null 2>&1; then
                yay -S --needed --noconfirm miraclecast-git
            elif command -v paru >/dev/null 2>&1; then
                paru -S --needed --noconfirm miraclecast-git
            else
                echo "[!] Install 'miraclecast-git' from AUR manually."
            fi
        fi
    elif command -v apt-get >/dev/null 2>&1; then
        echo "[*] Detected Debian/Ubuntu-based distro (apt)..."
        sudo apt-get update
        sudo apt-get install -y scrcpy adb expect iw xdotool wmctrl xvfb git build-essential cmake meson ninja-build \
            libsystemd-dev libglib2.0-dev libgstreamer1.0-dev libgstreamer-plugins-base1.0-dev libreadline-dev libudev-dev
    elif command -v dnf >/dev/null 2>&1; then
        echo "[*] Detected Fedora/RHEL-based distro (dnf)..."
        sudo dnf install -y scrcpy android-tools expect iw xdotool wmctrl xorg-x11-server-Xvfb git cmake meson ninja-build \
            systemd-devel glib2-devel gstreamer1-devel gstreamer1-plugins-base-devel readline-devel
    elif command -v zypper >/dev/null 2>&1; then
        echo "[*] Detected openSUSE (zypper)..."
        sudo zypper install -y scrcpy android-tools expect iw xdotool wmctrl xorg-x11-server-Xvfb git cmake meson ninja \
            systemd-devel glib2-devel gstreamer-devel gstreamer-plugins-base-devel readline-devel
    elif command -v xbps-install >/dev/null 2>&1; then
        echo "[*] Detected Void Linux (xbps)..."
        sudo xbps-install -Sy scrcpy android-tools expect iw xdotool wmctrl xvfb-run
    elif command -v apk >/dev/null 2>&1; then
        echo "[*] Detected Alpine Linux (apk)..."
        sudo apk add scrcpy android-tools expect iw xdotool wmctrl xvfb-run
    else
        echo "[!] Unsupported package manager. Install scrcpy, adb, expect, iw, xvfb, and miraclecast manually."
    fi
}

build_miraclecast_if_missing() {
    if command -v miracle-wifid >/dev/null 2>&1; then
        echo "[*] miraclecast is already installed."
        return
    fi
    echo "[*] Building miraclecast from source..."
    TMP_DIR=$(mktemp -d)
    git clone https://github.com/albfan/miraclecast.git "$TMP_DIR/miraclecast"
    cd "$TMP_DIR/miraclecast"
    meson setup build --prefix=/usr/local
    ninja -C build
    sudo ninja -C build install
    rm -rf "$TMP_DIR"
}

install_packages
build_miraclecast_if_missing

echo "[*] Installing DeX4linux scripts and desktop entries..."
sudo install -Dm755 bin/dex /usr/local/bin/dex
sudo install -Dm755 bin/dex-mirror /usr/local/bin/dex-mirror
sudo install -Dm755 bin/dex-cast /usr/local/bin/dex-cast

if command -v go >/dev/null 2>&1 && [ -f go.mod ]; then
    echo "[*] Go detected — compiling native dex4linux binary..."
    go build -ldflags="-s -w" -o dex4linux ./cmd/dex4linux
    sudo install -Dm755 dex4linux /usr/local/bin/dex4linux
    rm -f dex4linux
fi

if [ -f desktop/dex.desktop ]; then
    sudo install -Dm644 desktop/dex.desktop /usr/share/applications/dex.desktop
fi
if [ -f desktop/dex.svg ]; then
    sudo install -Dm644 desktop/dex.svg /usr/local/share/icons/dex.svg
fi

echo "[+] Installation complete! Run 'dex' (or 'dex4linux' if built with Go)."
