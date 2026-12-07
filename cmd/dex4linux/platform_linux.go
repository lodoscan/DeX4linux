//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"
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

	sinkDir, err := os.MkdirTemp("", "dex4linux-sink-*")
	if err != nil {
		return nil, fmt.Errorf("create sink temp dir: %w", err)
	}

	sessionFile := fmt.Sprintf("/tmp/dex-mirror-session-%d", os.Getpid())
	if err := os.WriteFile(sessionFile, []byte("active\n"), 0644); err != nil {
		_ = os.RemoveAll(sinkDir)
		return nil, fmt.Errorf("create sink session file: %w", err)
	}

	args := []string{"--session-file", sessionFile, "--parent-pid", strconv.Itoa(os.Getpid())}
	var cmd *exec.Cmd
	if os.Geteuid() == 0 {
		cmd = exec.Command("dex-mirror", args...)
	} else {
		sudoArgs := append([]string{"-n", "-E", "dex-mirror"}, args...)
		cmd = exec.Command("sudo", sudoArgs...)
	}
	cmd.Dir = sinkDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		_ = os.Remove(sessionFile)
		_ = os.RemoveAll(sinkDir)
		return nil, err
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	cleanup := func() {
		_ = os.Remove(sessionFile)
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			fmt.Println("[!] Timed out waiting for dex-mirror cleanup.")
		}
		_ = os.RemoveAll(sinkDir)
	}
	return cleanup, nil
}
