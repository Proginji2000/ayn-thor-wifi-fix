package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var page string

type result struct {
	State              string `json:"state"`
	Detail             string `json:"detail,omitempty"`
	ADB                bool   `json:"adb"`
	USB                bool   `json:"usb"`
	Compatible         bool   `json:"compatible"`
	Files              bool   `json:"files"`
	Installed          bool   `json:"installed"`
	Logs               string `json:"logs,omitempty"`
	bootBefore, serial string
}
type app struct {
	mu                       sync.Mutex
	adb, logs, folder, token string
	busy                     bool
	last                     result
	host                     string
	quit                     chan struct{}
	quitOnce                 sync.Once
	halted                   bool
	events                   []liveEvent
	watch                    *rebootWatch
	idleExit                 time.Duration
	lastSeen                 time.Time
	deps                     depsStatus
	depBusy                  bool
	depLog                   []string
	depError                 string
}

func command(adb string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, adb, args...)
	hide(c)
	b, e := c.CombinedOutput()
	return strings.ReplaceAll(string(b), "\r", ""), e
}
func usbSelection(s string) (state, serial string) {
	count := 0
	state = "usb_missing"
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || strings.HasPrefix(l, "List of") || strings.HasPrefix(l, "*") {
			continue
		}
		// A developer Mac often has an emulator attached. The installer targets
		// one physical Thor, so emulator transports never count as candidates.
		if strings.HasPrefix(f[0], "emulator-") {
			continue
		}
		switch f[1] {
		case "device", "unauthorized", "offline":
			count++
			state = f[1]
			if state == "device" {
				serial = f[0]
			}
		}
	}
	if count > 1 {
		return "multiple", ""
	}
	if count == 1 && state == "device" {
		return "connected", serial
	}
	return state, ""
}

func usbState(s string) string {
	state, _ := usbSelection(s)
	return state
}
func diagnostic(d *device, folder string) result {
	r := result{State: "adb_missing", Logs: d.logs}
	d.emit("checking", "")
	if d.adb == "" {
		return r
	}
	if _, e := command(d.adb, "version"); e != nil {
		return r
	}
	r.ADB = true
	d.emit("adb_ok", "")
	o, e := command(d.adb, "devices")
	if e != nil {
		r.State = "usb_missing"
		return r
	}
	state, serial := usbSelection(o)
	r.State = state
	if r.State != "connected" {
		return r
	}
	r.USB = true
	d.emit("usb_ok", "")
	if !regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`).MatchString(serial) || (d.serial != "" && d.serial != serial) {
		r.State = "blocked"
		r.Detail = "DEVICE_CHANGED"
		return r
	}
	d.serial = serial
	build, e := command(d.adb, "-s", serial, "shell", "getprop", "ro.build.display.id")
	if e != nil || strings.TrimSpace(build) != "Thor_V1.0.0.377_20260206_165408_user" {
		r.State = "blocked"
		r.Detail = "FIRMWARE"
		return r
	}
	d.emit("firmware_ok", "")
	_, ze := readExactModule(folder)
	r.Files = ze == nil
	if r.Files {
		d.emit("archive_ok", "")
	} else {
		d.emit("archive_missing", "")
	}
	o, e = d.expect("check-clean-stock", prod()+cleanPlan, "CLEAN_STOCK_PASS", 90*time.Second)
	if e != nil {
		stock := o
		if installed, pe := d.expect("check-permanent", permanentGate, "PREFLIGHT_PASS=installed", 90*time.Second); pe == nil {
			r.State = "already_fixed"
			r.Compatible = true
			r.Installed = true
			d.emit("installed_ok", "")
			return r
		} else {
			enabled := has(stock, "STOP=V43_NOT_DISABLED")
			if enabled {
				stock = installed
			}
			if has(installed, "STOP=MODULE_STATE") {
				boot, reason := d.pendingProbe()
				if boot != "" && enabled {
					r.State = "module_settling"
					r.Compatible = true
					r.bootBefore, r.serial = boot, d.serial
					d.emit("module_settling", "")
					return r
				}
				if reason != "" {
					stock = "STOP=" + reason
				}
			}
		}
		r.State = "blocked"
		for _, l := range strings.Split(stock, "\n") {
			if strings.HasPrefix(l, "STOP=") {
				r.Detail = strings.TrimPrefix(l, "STOP=")
			}
		}
		if r.Detail == "" {
			r.Detail = "ROOT_OR_STATE"
		}
		return r
	}
	r.Compatible = true
	d.emit("stock_ok", "")
	if has(o, "MANUAL=VERIFIED") {
		if has(o, "RETIRED=VERIFIED") {
			r.State = "blocked"
			r.Detail = "MANUAL_COLLISION"
			return r
		}
		r.State = "cleanup_required"
		return r
	}
	if !r.Files {
		r.State = "files_missing"
		return r
	}
	r.State = "ready"
	return r
}
func (a *app) run(action, folder string) (res result) {
	logs, e := newLogSession(a.logs)
	if e != nil {
		return result{State: "failed", Detail: e.Error(), Logs: a.logs}
	}
	defer func() {
		if err := saveResult(logs, action, res); err != nil {
			a.addEvent("stage_not_confirmed", "LOG_WRITE: "+err.Error())
			if res.Detail == "" {
				res.Detail = "LOG_WRITE: " + err.Error()
			}
		}
	}()
	d := device{adb: a.adb, logs: logs, event: a.addEvent}
	r := diagnostic(&d, folder)
	if action == "check" {
		return r
	}
	// A write request encountering pending must not be resumed automatically.
	if r.State == "module_settling" {
		r.State, r.Detail, r.Compatible = "blocked", "PENDING_CHECK_ONLY", false
		return r
	}
	fail := func(e error) result { r.State = "failed"; r.Detail = e.Error(); return r }
	if (action == "patch" && r.State == "ready") || (action == "remove" && r.State == "already_fixed" && r.Files) {
		b, complete, e := readBoot(d.adb, d.serial)
		if e != nil || !complete {
			return fail(fmt.Errorf("BOOT_ID_UNAVAILABLE"))
		}
		r.bootBefore, r.serial = b, d.serial
	}
	if action == "patch" && r.State == "ready" {
		b, e := readExactModule(folder)
		if e != nil {
			return fail(e)
		}
		if e = d.installPermanent(b); e != nil {
			return fail(e)
		}
		r.State = "patch_reboot"
		return r
	}
	if action == "remove" && r.State == "already_fixed" {
		if !r.Files {
			r.State = "files_missing"
			return r
		}
		if e = d.removePermanent(); e != nil {
			return fail(e)
		}
		r.State = "remove_reboot"
		return r
	}
	if action == "remove" && r.State == "cleanup_required" {
		if e = d.mutate("uninstall", nil); e != nil {
			return fail(e)
		}
		return diagnostic(&d, folder)
	}
	return r
}

func (a *app) handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	if r.Host != a.host {
		http.Error(w, "denied", 403)
		return
	}
	if r.URL.Path == "/" && r.Method == "GET" && r.URL.Query().Get("key") == a.token {
		a.mu.Lock()
		a.lastSeen = time.Now()
		a.mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, strings.ReplaceAll(page, "__TOKEN__", a.token))
		return
	}
	if r.Header.Get("X-Thor-Token") != a.token {
		http.Error(w, "denied", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/exit" && r.Method == "POST" {
		a.mu.Lock()
		if a.busy || a.watch != nil || a.depBusy {
			a.mu.Unlock()
			http.Error(w, "busy", 409)
			return
		}
		a.mu.Unlock()
		fmt.Fprint(w, `{"closed":true}`)
		a.shutdown()
		return
	}
	if r.URL.Path == "/status" && r.Method == "GET" {
		a.mu.Lock()
		a.lastSeen = time.Now()
		defer a.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"busy": a.busy, "result": a.last, "folder": a.folder, "events": a.events, "watch": a.watch.view(time.Now()), "deps": a.deps, "depBusy": a.depBusy, "depLog": a.depLog, "depError": a.depError})
		return
	}
	if r.URL.Path == "/dependencies/adb" || r.URL.Path == "/dependencies/module" {
		if r.Method != http.MethodPost {
			http.Error(w, "not found", 404)
			return
		}
		a.mu.Lock()
		if a.busy || a.watch != nil || a.depBusy {
			a.mu.Unlock()
			http.Error(w, "busy or blocked", 409)
			return
		}
		a.depBusy = true
		a.depError = ""
		a.depLog = nil
		a.mu.Unlock()
		kind := strings.TrimPrefix(r.URL.Path, "/dependencies/")
		go func() {
			var err error
			if kind == "adb" {
				err = a.downloadADB()
			} else {
				err = a.downloadModule()
			}
			a.mu.Lock()
			a.depBusy = false
			if err != nil {
				a.depError = err.Error()
			} else {
				a.depError = ""
			}
			a.deps = a.depsSnapshot()
			a.mu.Unlock()
		}()
		w.WriteHeader(202)
		fmt.Fprint(w, `{"started":true}`)
		return
	}
	if r.URL.Path != "/action" || r.Method != "POST" {
		http.Error(w, "not found", 404)
		return
	}
	var q struct {
		Action, Folder string
		Confirmed      bool
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if e := json.NewDecoder(r.Body).Decode(&q); e != nil {
		http.Error(w, "invalid", 400)
		return
	}
	if q.Action != "check" && q.Action != "patch" && q.Action != "remove" {
		http.Error(w, "invalid", 400)
		return
	}
	if q.Action != "check" && !q.Confirmed {
		http.Error(w, "confirm", 400)
		return
	}
	a.mu.Lock()
	if a.busy || a.halted || a.watch != nil || a.depBusy {
		a.mu.Unlock()
		http.Error(w, "busy or blocked", 409)
		return
	}
	a.busy = true
	if strings.TrimSpace(q.Folder) != "" {
		a.folder = strings.TrimSpace(q.Folder)
	}
	folder := a.folder
	a.adb = findADB()
	a.mu.Unlock()
	go func() {
		a.addEvent("action_"+q.Action, "")
		res := a.run(q.Action, folder)
		a.addEvent("result_"+res.State, "")
		a.mu.Lock()
		a.last = res
		a.busy = false
		a.deps = a.depsSnapshot()
		if res.State == "patch_reboot" || res.State == "remove_reboot" || (q.Action == "check" && res.State == "module_settling") {
			a.watch = newWatch(res, time.Now())
			go a.monitor(a.watch, a.adb, folder)
		}
		if res.State == "failed" {
			a.halted = true
		}
		a.mu.Unlock()
	}()
	w.WriteHeader(202)
	fmt.Fprint(w, `{"started":true}`)
}

func (a *app) shutdown() {
	if a.quit == nil {
		return
	}
	a.quitOnce.Do(func() { close(a.quit) })
}

// The native window closes the process directly; this idle guard is for the
// macOS browser fallback and for an orphaned tab. It never fires mid-operation.
func (a *app) idleMonitor() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.quit:
			return
		case <-ticker.C:
			a.mu.Lock()
			idle := a.idleExit > 0 && !a.busy && !a.depBusy && a.watch == nil && !a.lastSeen.IsZero() && time.Since(a.lastSeen) >= a.idleExit
			a.mu.Unlock()
			if idle {
				a.shutdown()
				return
			}
		}
	}
}

func newApp(token string) (*app, error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return nil, e
	}
	logs, e := localLogRoot()
	if e != nil {
		return nil, e
	}
	a := &app{token: token, quit: make(chan struct{}), folder: filepath.Join(home, "Downloads", "Thor_V43.zip"), logs: logs, last: result{State: "initial", Logs: logs}, lastSeen: time.Now()}
	a.deps = a.depsSnapshot()
	return a, nil
}
