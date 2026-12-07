//go:build windows

package main

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	procEnumWindows     = user32.NewProc("EnumWindows")
	procGetWindowTextW  = user32.NewProc("GetWindowTextW")
	procShowWindowAsync = user32.NewProc("ShowWindowAsync")
)

func minimizeWindowsConnectApp() {
	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		buf := make([]uint16, 256)
		procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
		title := syscall.UTF16ToString(buf)
		if title == "Connect" || title == "Wireless Display" || title == "Pantalla inalámbrica" {
			procShowWindowAsync.Call(hwnd, 6) // SW_MINIMIZE
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
}

func startMiracastSink(ctx context.Context) (func(), error) {
	fmt.Println("[*] Launching Windows 11 Wireless Display receiver...")
	_ = exec.CommandContext(ctx, "cmd", "/c", "start", "", "ms-projection:").Start()
	go func() {
		time.Sleep(2 * time.Second)
		minimizeWindowsConnectApp()
	}()
	return func() {}, nil
}
