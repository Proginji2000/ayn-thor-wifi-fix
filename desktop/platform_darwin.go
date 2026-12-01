//go:build darwin

package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

var guiApp *app

var powerMu sync.Mutex
var powerCmd *exec.Cmd

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func startupError(e error) {
	fmt.Fprintln(os.Stderr, e)
	msg := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ").Replace(e.Error())
	c := exec.Command("/usr/bin/osascript", "-e",
		`display alert "AYN Thor Wi-Fi Fix" message "`+msg+`" as critical`)
	_ = c.Run()
}

// Keep the Mac awake only while a device operation or post-boot watch is
// active; an idle window must not prevent normal sleep.
func setPower(on bool) {
	powerMu.Lock()
	defer powerMu.Unlock()
	if on {
		if powerCmd != nil {
			return
		}
		c := exec.Command("/usr/bin/caffeinate", "-dims", "-w", fmt.Sprint(os.Getpid()))
		hide(c)
		if err := c.Start(); err != nil {
			return
		}
		powerCmd = c
		go func() {
			_ = c.Wait()
			powerMu.Lock()
			if powerCmd == c {
				powerCmd = nil
			}
			powerMu.Unlock()
		}()
		return
	}
	if powerCmd != nil {
		_ = powerCmd.Process.Kill()
		powerCmd = nil
	}
}

func powerMonitor(a *app) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.quit:
			setPower(false)
			return
		case <-ticker.C:
			a.mu.Lock()
			on := a.busy || a.depBusy || a.watch != nil
			a.mu.Unlock()
			setPower(on)
		}
	}
}

func main() {
	// AppKit must be created on the process main thread, and the Go main
	// goroutine must stay there while NSApplication runs.
	runtime.LockOSThread()

	if len(os.Args) > 1 && (os.Args[1] == "--console" || os.Args[1] == "-console") {
		consoleMain()
		return
	}

	var b [32]byte
	if _, e := rand.Read(b[:]); e != nil {
		return
	}
	a, e := newApp(hex.EncodeToString(b[:]))
	if e != nil {
		startupError(e)
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		startupError(e)
		return
	}
	a.host = l.Addr().String()
	a.idleExit = 15 * time.Minute
	s := &http.Server{Handler: http.HandlerFunc(a.handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, MaxHeaderBytes: 16384}
	go s.Serve(l)

	guiApp = a
	go a.idleMonitor()
	go powerMonitor(a)

	u := fmt.Sprintf("http://%s/?key=%s", a.host, a.token)
	done := make(chan struct{})
	go func() {
		select {
		case <-a.quit:
			stopNativeWindow()
		case <-done:
		}
	}()

	runNativeWindow(u)
	close(done)
	a.shutdown()
	time.Sleep(200 * time.Millisecond)
	_ = s.Close()
}
