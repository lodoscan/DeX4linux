package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const adbAddr = "127.0.0.1:5037"

var (
	displayIDRegex     = regexp.MustCompile(`mDisplayId=([0-9]+)`)
	displayInfoIDRegex = regexp.MustCompile(`displayId\s+([0-9]+)`)
	displayNameRegex   = regexp.MustCompile(`DisplayInfo\{"([^"]+)"`)
	displayTypeRegex   = regexp.MustCompile(`\btype\s+([A-Z_]+)`)
	displayStateRegex  = regexp.MustCompile(`\bstate\s+([A-Z_]+)`)
	displayResRegex    = regexp.MustCompile(`\breal\s+([0-9]+\s*x\s*[0-9]+)`)
)

type Display struct {
	ID    string
	Name  string
	Type  string
	State string
	Res   string
}

type attemptResult int

const (
	attemptExited attemptResult = iota
	attemptDexDropped
	attemptCancelled
	attemptNoFrame
)

type scrcpyAttempt struct {
	mirrorID string
	extra    []string
	label    string
}

func adbDial() (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", adbAddr, 500*time.Millisecond)
	if err != nil {
		_ = exec.Command("adb", "start-server").Run()
		conn, err = net.DialTimeout("tcp", adbAddr, 2*time.Second)
	}
	return conn, err
}

func adbSend(conn net.Conn, cmd string) error {
	pkt := fmt.Sprintf("%04x%s", len(cmd), cmd)
	if _, err := io.WriteString(conn, pkt); err != nil {
		return err
	}
	status := make([]byte, 4)
	if _, err := io.ReadFull(conn, status); err != nil {
		return err
	}
	if string(status) != "OKAY" {
		lenBuf := make([]byte, 4)
		_, _ = io.ReadFull(conn, lenBuf)
		n, _ := strconv.ParseInt(string(lenBuf), 16, 32)
		msg := make([]byte, n)
		_, _ = io.ReadFull(conn, msg)
		return fmt.Errorf("adb error: %s", string(msg))
	}
	return nil
}

func adbQuery(cmd string) (string, error) {
	conn, err := adbDial()
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	if err := adbSend(conn, cmd); err != nil {
		return "", err
	}
	lenBuf := make([]byte, 4)
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		return "", err
	}
	n, err := strconv.ParseInt(string(lenBuf), 16, 32)
	if err != nil {
		return "", err
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(conn, payload); err != nil {
		return "", err
	}
	return string(payload), nil
}

func adbShell(serial, shellCmd string) (string, error) {
	conn, err := adbDial()
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	if err := adbSend(conn, "host:transport:"+serial); err != nil {
		return "", err
	}
	if err := adbSend(conn, "shell:"+shellCmd); err != nil {
		return "", err
	}
	out, err := io.ReadAll(conn)
	return string(out), err
}

func firstConnectedDevice() (string, error) {
	raw, err := adbQuery("host:devices")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == "device" {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("no connected ADB device found (connect USB or run 'adb connect <IP>:<PORT>')")
}

func listExternalDisplays(serial string) map[string]Display {
	out, err := adbShell(serial, "dumpsys display")
	raw := make(map[string]Display)
	if err != nil {
		return raw
	}
	var curID string
	for _, line := range strings.Split(out, "\n") {
		if m := displayIDRegex.FindStringSubmatch(line); len(m) >= 2 {
			curID = m[1]
		}
		if strings.Contains(line, "DisplayInfo{") {
			id := curID
			if m := displayInfoIDRegex.FindStringSubmatch(line); len(m) >= 2 {
				id = m[1]
			}
			if id == "" || id == "0" {
				continue
			}
			d := Display{ID: id}
			if m := displayNameRegex.FindStringSubmatch(line); len(m) >= 2 {
				d.Name = m[1]
			}
			if m := displayTypeRegex.FindStringSubmatch(line); len(m) >= 2 {
				d.Type = m[1]
			}
			if m := displayStateRegex.FindStringSubmatch(line); len(m) >= 2 {
				d.State = m[1]
			}
			if m := displayResRegex.FindStringSubmatch(line); len(m) >= 2 {
				d.Res = strings.ReplaceAll(m[1], " ", "")
			}
			raw[id] = d
		}
	}

	active := make(map[string]Display)
	for id, d := range raw {
		if d.Type == "INTERNAL" || d.State == "OFF" || strings.EqualFold(d.Name, "scrcpy") {
			continue
		}
		active[id] = d
	}
	return active
}

func sortedDisplays(m map[string]Display) []Display {
	list := make([]Display, 0, len(m))
	for _, d := range m {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool {
		a, _ := strconv.Atoi(list[i].ID)
		b, _ := strconv.Atoi(list[j].ID)
		return a < b
	})
	return list
}

func detectNewDisplays(serial string, baseline map[string]Display) []Display {
	active := listExternalDisplays(serial)
	added := make(map[string]Display)
	for id, d := range active {
		if _, existed := baseline[id]; !existed {
			added[id] = d
		}
	}
	return sortedDisplays(added)
}

func formatDisplays(list []Display) string {
	parts := make([]string, 0, len(list))
	for _, d := range list {
		parts = append(parts, fmt.Sprintf("[id=%s name=%q type=%s state=%s res=%s]", d.ID, d.Name, d.Type, d.State, d.Res))
	}
	return strings.Join(parts, " ")
}

func streamDisplayEvents(ctx context.Context, serial string, notify chan<- struct{}) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		conn, err := adbDial()
		if err != nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		if err := adbSend(conn, "host:transport:"+serial); err != nil ||
			adbSend(conn, "shell:logcat -T 1 -v tag -s DisplayManagerService:I WifiDisplayController:I") != nil {
			conn.Close()
			time.Sleep(500 * time.Millisecond)
			continue
		}

		done := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				_ = conn.Close()
			case <-done:
			}
		}()

		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "Display") || strings.Contains(line, "WifiDisplay") {
				select {
				case notify <- struct{}{}:
				default:
				}
			}
		}
		close(done)
		conn.Close()
		time.Sleep(300 * time.Millisecond)
	}
}

func buildScrcpyArgs(serial, displayID string, extra []string) []string {
	helpOut, _ := exec.Command("scrcpy", "--help").CombinedOutput()
	helpStr := string(helpOut)

	args := []string{"-s", serial}
	if strings.Contains(helpStr, "--display-id") {
		args = append(args, "--display-id="+displayID)
	} else {
		args = append(args, "--display="+displayID)
	}
	// Non-OTG SDK input: desktop right/middle click forwarded; Shift+click for Back/Home
	if strings.Contains(helpStr, "--mouse") {
		args = append(args, "--mouse=sdk")
	}
	if strings.Contains(helpStr, "--mouse-bind") {
		args = append(args, "--mouse-bind=++++:bhsn")
	}
	if strings.Contains(helpStr, "--keyboard") {
		args = append(args, "--keyboard=sdk")
	}
	if strings.Contains(helpStr, "--video-bit-rate") {
		args = append(args, "--video-bit-rate=16M")
	} else if strings.Contains(helpStr, "--bit-rate") {
		args = append(args, "--bit-rate=16M")
	}
	if strings.Contains(helpStr, "--max-fps") {
		args = append(args, "--max-fps=60")
	}
	if strings.Contains(helpStr, "--keep-active") {
		args = append(args, "--keep-active")
	} else if strings.Contains(helpStr, "--stay-awake") {
		args = append(args, "--stay-awake")
	}
	if strings.Contains(helpStr, "--window-title") {
		args = append(args, "--window-title=Samsung DeX")
	}
	args = append(args, extra...)
	return args
}

// nudgeDisplay wakes SurfaceFlinger on an idle Android 15 DeX display so frame #1 emits immediately.
func nudgeDisplay(serial, displayID string) {
	cmd := fmt.Sprintf("input -d %s keyevent 224; input -d %s mouse tap 10 10 2>/dev/null || input -d %s tap 10 10", displayID, displayID, displayID)
	_, _ = adbShell(serial, cmd)
}

func runScrcpyAttempt(
	ctx context.Context,
	serial string,
	triggerID string,
	att scrcpyAttempt,
	events <-chan struct{},
) attemptResult {
	args := buildScrcpyArgs(serial, att.mirrorID, att.extra)
	fmt.Printf("[+] Trying [%s]: scrcpy %s\n", att.label, strings.Join(args, " "))

	attemptCtx, attemptCancel := context.WithCancel(ctx)
	defer attemptCancel()

	pr, pw := io.Pipe()
	var scrcpyCmd *exec.Cmd
	if stdbufPath, err := exec.LookPath("stdbuf"); err == nil {
		stdbufArgs := append([]string{"-oL", "-eL", "scrcpy"}, args...)
		scrcpyCmd = exec.CommandContext(attemptCtx, stdbufPath, stdbufArgs...)
	} else {
		scrcpyCmd = exec.CommandContext(attemptCtx, "scrcpy", args...)
	}
	scrcpyCmd.Stdout = pw
	scrcpyCmd.Stderr = pw

	if err := scrcpyCmd.Start(); err != nil {
		_ = pw.Close()
		_ = pr.Close()
		fmt.Fprintf(os.Stderr, "[!] Failed to start scrcpy: %v\n", err)
		return attemptNoFrame
	}

	gotFrame := make(chan struct{})
	var frameOnce sync.Once
	markFrame := func() {
		frameOnce.Do(func() { close(gotFrame) })
	}

	scanDone := make(chan struct{})
	go func() {
		defer close(scanDone)
		defer pr.Close()
		scanner := bufio.NewScanner(pr)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Println(line)
			if strings.Contains(line, "INFO:") && strings.Contains(strings.ToLower(line), "texture") {
				markFrame()
			}
		}
	}()

	// Trigger initial frame redraw on static Android 15 virtual displays after scrcpy-server attaches
	go func() {
		for _, delay := range []time.Duration{1200 * time.Millisecond, 1500 * time.Millisecond, 2000 * time.Millisecond} {
			select {
			case <-gotFrame:
				return
			case <-attemptCtx.Done():
				return
			case <-time.After(delay):
				nudgeDisplay(serial, att.mirrorID)
			}
		}
	}()

	scrcpyDone := make(chan error, 1)
	go func() {
		err := scrcpyCmd.Wait()
		_ = pw.Close()
		<-scanDone
		scrcpyDone <- err
	}()

	stopScrcpy := func() {
		if scrcpyCmd.Process != nil {
			_ = scrcpyCmd.Process.Signal(syscall.SIGTERM)
		}
		select {
		case <-scrcpyDone:
		case <-time.After(1 * time.Second):
			if scrcpyCmd.Process != nil {
				_ = scrcpyCmd.Process.Kill()
			}
			<-scrcpyDone
		}
	}

	frameTimeout := time.NewTimer(8 * time.Second)
	defer frameTimeout.Stop()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	lastCheck := time.Now()
	checkDexDropped := func() bool {
		if time.Since(lastCheck) < 300*time.Millisecond {
			return false
		}
		lastCheck = time.Now()
		active := listExternalDisplays(serial)
		_, trigOK := active[triggerID]
		_, mirOK := active[att.mirrorID]
		return !trigOK || !mirOK
	}

	for {
		select {
		case <-ctx.Done():
			stopScrcpy()
			return attemptCancelled

		case err := <-scrcpyDone:
			select {
			case <-gotFrame:
				fmt.Println("[*] scrcpy closed.")
				return attemptExited
			default:
				if err != nil {
					return attemptNoFrame
				}
				fmt.Println("[*] scrcpy closed.")
				return attemptExited
			}

		case <-frameTimeout.C:
			select {
			case <-gotFrame:
			default:
				fmt.Printf("[!] No video frame received on Display %s after 8s — trying next candidate...\n", att.mirrorID)
				stopScrcpy()
				return attemptNoFrame
			}

		case <-events:
			if checkDexDropped() {
				fmt.Println("[*] Samsung DeX disconnected. Closing scrcpy...")
				stopScrcpy()
				return attemptDexDropped
			}

		case <-ticker.C:
			if checkDexDropped() {
				fmt.Println("[*] Samsung DeX disconnected. Closing scrcpy...")
				stopScrcpy()
				return attemptDexDropped
			}
		}
	}
}

func buildAttempts(newList []Display, allActive map[string]Display) []scrcpyAttempt {
	seen := make(map[string]bool)
	orderedIDs := make([]string, 0, len(allActive))

	addID := func(id string) {
		if _, ok := allActive[id]; ok && !seen[id] {
			seen[id] = true
			orderedIDs = append(orderedIDs, id)
		}
	}

	// Priority 1: Any display explicitly named DeX / Desktop
	for _, d := range sortedDisplays(allActive) {
		low := strings.ToLower(d.Name)
		if strings.Contains(low, "dex") || strings.Contains(low, "desktop") {
			addID(d.ID)
		}
	}
	// Priority 2: Newly created external display(s) (newest first)
	for i := len(newList) - 1; i >= 0; i-- {
		addID(newList[i].ID)
	}
	// Priority 3: One UI 7 classic DeX display ID (Display 2) if active
	addID("2")
	// Priority 4: Any remaining active external display
	for _, d := range sortedDisplays(allActive) {
		addID(d.ID)
	}

	var attempts []scrcpyAttempt
	// Pass 1: Default H.264 + native VA-API across ranked displays
	for _, id := range orderedIDs {
		d := allActive[id]
		attempts = append(attempts, scrcpyAttempt{
			mirrorID: id,
			label:    fmt.Sprintf("Display %s (%s/%s) — HW", id, d.Name, d.Type),
		})
	}
	// Pass 2: Android software encoder + scrcpy software decode on ranked displays
	for _, id := range orderedIDs {
		d := allActive[id]
		attempts = append(attempts, scrcpyAttempt{
			mirrorID: id,
			extra:    []string{"--video-encoder=c2.android.avc.encoder", "--hwdec=disabled"},
			label:    fmt.Sprintf("Display %s (%s/%s) — SW Encoder", id, d.Name, d.Type),
		})
	}
	return attempts
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	serial, err := firstConnectedDevice()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[*] ADB device connected via TCP socket: %s\n", serial)

	baseline := listExternalDisplays(serial)
	if len(baseline) > 0 {
		fmt.Printf("[*] Baseline displays: %s\n", formatDisplays(sortedDisplays(baseline)))
	}

	stopSink, err := startMiracastSink(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] Failed to start Miracast sink: %v\n", err)
		os.Exit(1)
	}
	defer stopSink()

	events := make(chan struct{}, 1)
	go streamDisplayEvents(ctx, serial, events)

	fmt.Println("[*] Waiting for Samsung DeX connection (event-driven)...")
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var newList []Display
	for len(newList) == 0 {
		select {
		case <-ctx.Done():
			return
		case <-events:
		case <-ticker.C:
			if _, err := adbQuery("host:devices"); err != nil {
				fmt.Fprintln(os.Stderr, "[!] ADB server disconnected.")
				return
			}
		}
		if detected := detectNewDisplays(serial, baseline); len(detected) > 0 {
			time.Sleep(1200 * time.Millisecond)
			newList = detectNewDisplays(serial, baseline)
		}
	}

	triggerID := newList[len(newList)-1].ID
	allActive := listExternalDisplays(serial)
	fmt.Printf("[+] DeX connected! Active displays: %s\n", formatDisplays(sortedDisplays(allActive)))

	for _, att := range buildAttempts(newList, allActive) {
		res := runScrcpyAttempt(ctx, serial, triggerID, att, events)
		if res != attemptNoFrame {
			return
		}
		if _, ok := listExternalDisplays(serial)[triggerID]; !ok {
			fmt.Println("[*] Samsung DeX disconnected.")
			return
		}
	}

	fmt.Fprintln(os.Stderr, "[!] All display/encoder attempts received no video frames.")
}
