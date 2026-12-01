package main

import (
	"fmt"
	"strings"
	"time"
)

type liveEvent struct {
	Time   string `json:"time"`
	Key    string `json:"key"`
	Detail string `json:"detail,omitempty"`
}

func (a *app) addEvent(key, detail string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, liveEvent{time.Now().Format("15:04:05"), key, detail})
	if len(a.events) > 500 {
		a.events = append([]liveEvent(nil), a.events[len(a.events)-500:]...)
	}
}

const settlePeriod = 120 * time.Second
const rebootLimit = 10 * time.Minute

type rebootWatch struct {
	before, serial, action, boot, phase string
	started, since                      time.Time
}
type watchView struct {
	Phase   string `json:"phase"`
	Seconds int    `json:"seconds"`
}

func newWatch(r result, now time.Time) *rebootWatch {
	if r.State == "module_settling" {
		return &rebootWatch{before: r.bootBefore, boot: r.bootBefore, serial: r.serial, action: r.State, phase: "settling", started: now, since: now}
	}
	return &rebootWatch{before: r.bootBefore, serial: r.serial, action: r.State, phase: "await_reboot", started: now}
}
func (w *rebootWatch) view(now time.Time) *watchView {
	if w == nil {
		return nil
	}
	v := &watchView{Phase: w.phase}
	if w.phase == "settling" {
		left := settlePeriod - now.Sub(w.since)
		if left > 0 {
			v.Seconds = int((left + time.Second - 1) / time.Second)
		}
	}
	return v
}

// Only a different boot ID and Android boot completion start the timer.
func (w *rebootWatch) observe(now time.Time, boot string, complete bool, err error) string {
	if w.action == "module_settling" {
		// Bind to the exact current boot; no reset or retry on disconnect/change.
		if err != nil || boot != w.boot || !complete {
			w.phase = "pending_interrupted"
			return w.phase
		}
		if now.Sub(w.started) >= settlePeriod {
			w.phase = "verifying"
		} else {
			w.phase = "settling"
		}
		return w.phase
	}
	if now.Sub(w.started) >= rebootLimit {
		w.phase = "timeout"
		return w.phase
	}
	if err != nil || !bootRE.MatchString(boot) {
		w.phase = "await_usb"
		return w.phase
	}
	if boot == w.before {
		w.phase = "await_reboot"
		w.since = time.Time{}
		w.boot = ""
		return w.phase
	}
	if boot != w.boot {
		w.boot = boot
		w.since = time.Time{}
	}
	if !complete {
		w.phase = "booting"
		w.since = time.Time{}
		return w.phase
	}
	if w.since.IsZero() {
		w.since = now
	}
	if now.Sub(w.since) >= settlePeriod {
		w.phase = "verifying"
	} else {
		w.phase = "settling"
	}
	return w.phase
}
func readBoot(adb, serial string) (string, bool, error) {
	if serial == "" {
		return "", false, fmt.Errorf("no selected device")
	}
	out, e := command(adb, "-s", serial, "shell", "cat /proc/sys/kernel/random/boot_id; getprop sys.boot_completed")
	if e != nil {
		return "", false, e
	}
	parts := strings.Fields(out)
	// Some Android builds restrict boot_id to already-authorized root.
	if len(parts) < 1 || !bootRE.MatchString(parts[0]) {
		out, e = command(adb, "-s", serial, "shell", "su -c 'cat /proc/sys/kernel/random/boot_id; getprop sys.boot_completed'")
		if e != nil {
			return "", false, e
		}
		parts = strings.Fields(out)
	}
	if len(parts) < 1 || len(parts) > 2 || !bootRE.MatchString(parts[0]) {
		return "", false, fmt.Errorf("invalid boot response")
	}
	return parts[0], len(parts) == 2 && parts[1] == "1", nil
}
func (a *app) monitor(w *rebootWatch, adb, folder string) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	if w.action != "module_settling" {
		a.addEvent("await_reboot", "")
	}
	for {
		select {
		case <-a.quit:
			return
		case <-ticker.C:
		}
		boot, complete, e := readBoot(adb, w.serial)
		a.mu.Lock()
		old := w.phase
		phase := w.observe(time.Now(), boot, complete, e)
		a.mu.Unlock()
		if phase != old {
			a.addEvent(phase, "")
		}
		if phase == "timeout" || phase == "pending_interrupted" {
			a.mu.Lock()
			a.watch = nil
			a.last.State = "blocked"
			a.last.Detail = "REBOOT_TIMEOUT"
			if phase == "pending_interrupted" {
				a.last.Detail = "PENDING_INTERRUPTED"
			}
			a.last.Compatible = false
			a.last.Installed = false
			a.mu.Unlock()
			a.addEvent("result_blocked", "")
			return
		}
		if phase != "verifying" {
			continue
		}
		// No write operation is ever retried by the monitor.
		a.mu.Lock()
		select {
		case <-a.quit:
			a.mu.Unlock()
			return
		default:
		}
		a.busy = true
		a.mu.Unlock()
		logs, e := newLogSession(a.logs)
		r := result{State: "blocked", Detail: "LOG_DIRECTORY", Logs: a.logs}
		if e == nil {
			d := device{adb: adb, serial: w.serial, logs: logs, event: a.addEvent}
			if w.action == "module_settling" {
				// Exactly one full installed gate after the bounded wait; never start another wait.
				a.mu.Lock()
				r = a.last
				a.mu.Unlock()
				r.Logs = logs
				r.State, r.Detail, r.Compatible, r.Installed = "blocked", "PENDING_NOT_CONFIRMED", false, false
				_, ze := readExactModule(folder)
				r.Files = ze == nil
				if _, err := d.expect("check-permanent", permanentGate, "PREFLIGHT_PASS=installed", 90*time.Second); err == nil {
					r.State, r.Detail, r.Compatible, r.Installed = "already_fixed", "", true, true
					d.emit("installed_ok", "")
				}
			} else {
				r = diagnostic(&d, folder)
			}
		}
		expected := ((w.action == "patch_reboot" || w.action == "module_settling") && r.State == "already_fixed") || (w.action == "remove_reboot" && (r.State == "ready" || r.State == "cleanup_required" || r.State == "files_missing"))
		finalBoot, finalComplete, finalErr := readBoot(adb, w.serial)
		if finalErr != nil || !finalComplete || finalBoot != w.boot {
			expected = false
			r.Detail = "BOOT_CHANGED_DURING_VERIFY"
		}
		if !expected {
			if r.Detail == "" {
				if w.action == "module_settling" {
					r.Detail = "PENDING_NOT_CONFIRMED"
				} else {
					r.Detail = "UNEXPECTED_POST_REBOOT_STATE"
				}
			}
			r.State = "blocked"
			r.Compatible = false
			r.Installed = false
		}
		if e == nil {
			label := "post-reboot-check"
			if w.action == "module_settling" {
				label = "pending-final-check"
			}
			if err := saveResult(logs, label, r); err != nil {
				a.addEvent("stage_not_confirmed", "LOG_WRITE: "+err.Error())
				if r.Detail == "" {
					r.Detail = "LOG_WRITE: " + err.Error()
				}
			}
		}
		a.addEvent("result_"+r.State, "")
		a.mu.Lock()
		a.last = r
		a.watch = nil
		a.busy = false
		a.mu.Unlock()
		return
	}
}
