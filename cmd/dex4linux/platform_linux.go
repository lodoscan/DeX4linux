//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

func startMiracastSink(ctx context.Context) (func(), error) {
	if os.Geteuid() != 0 {
		fmt.Println("[*] Authenticating sudo for headless Miracast sink...")
		auth := exec.Command("sudo", "-v")
		auth.Stdin = os.Stdin
		auth.Stdout = os.Stdout
		auth.Stderr = os.Stderr
		if err := auth.Run(); err != nil {
			return nil, err
		}
	}

	cmd := exec.Command("sudo", "-E", "dex-mirror")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	cleanup := func() {
		select {
		case <-done:
			return
		default:
		}
		if cmd.Process != nil {
			_ = exec.Command("sudo", "kill", "-INT", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			<-done
		}
	}
	return cleanup, nil
}
