package main

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestPendingReceipt(t *testing.T) {
	good := "PENDING_BOOT=" + newBoot + "\nPENDING_CURRENT_BOOT_PASS\n"
	for _, tc := range []struct {
		name, output string
		err          error
		ok           bool
	}{
		{"current", good, nil, true}, {"disabled", "STOP=MODULE_DISABLED\n", nil, false}, {"remove", "STOP=MODULE_REMOVAL_PENDING\n", nil, false}, {"stale", "STOP=CURRENT_BOOT_PENDING\n", nil, false}, {"malformed", "PENDING_BOOT=------------------------------------\nPENDING_CURRENT_BOOT_PASS\n", nil, false}, {"duplicate", good + good, nil, false}, {"stop", good + "STOP=FINAL_NO_DISABLE\n", nil, false}, {"active_marker", good + "PREFLIGHT_PASS=installed\n", nil, false}, {"transport", good, errors.New("disconnected"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, e := pendingReceipt(tc.output, tc.err)
			if (e == nil) != tc.ok || (tc.ok && b != newBoot) {
				t.Fatalf("boot=%q error=%v", b, e)
			}
		})
	}
}
func TestPendingGateIsReadOnly(t *testing.T) {
	s := pendingGate()
	for _, p := range []string{"CURRENT_BOOT_PENDING", "FINAL_PENDING", "MODULE_DISABLED", "MODULE_REMOVAL_PENDING", "EXACT_TUPLE_AND_MOUNTS", "MOUNT_IDENTITY", "FINAL_BOOT", "FINAL_PID", "verify_module", "EARLY_MOUNTS_PASS", "PENDING_CURRENT_BOOT_PASS"} {
		if !strings.Contains(s, p) {
			t.Fatal("missing", p)
		}
	}
	if strings.Contains(s, "PREFLIGHT_PASS=") || strings.Contains(s, "MODULE_REMOVAL_SCHEDULED") {
		t.Fatal("authorization marker")
	}
	if strings.Contains(permanentGate, "PENDING_CURRENT_BOOT_PASS") || strings.Contains(removeScript(), "PENDING_CURRENT_BOOT_PASS") {
		t.Fatal("mutation gate changed")
	}
	if c, e := exec.LookPath("sh"); e == nil {
		cmd := exec.Command(c, "-n")
		cmd.Stdin = strings.NewReader(s)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%s %v", out, e)
		}
	}
}
func TestPendingCountdown(t *testing.T) {
	now := time.Now()
	w := newWatch(result{State: "module_settling", bootBefore: newBoot, serial: "fixture"}, now)
	if w.view(now).Seconds != 120 {
		t.Fatal("initial timer")
	}
	for _, sec := range []int{0, 1, 119, 120} {
		at := now.Add(time.Duration(sec) * time.Second)
		want := "settling"
		if sec == 120 {
			want = "verifying"
		}
		if w.observe(at, newBoot, true, nil) != want || w.view(at).Seconds != 120-sec {
			t.Fatalf("%d %+v", sec, w.view(at))
		}
	}
}
func TestPendingInterrupted(t *testing.T) {
	for _, tc := range []struct {
		boot     string
		complete bool
		err      error
	}{{thirdBoot, true, nil}, {newBoot, false, nil}, {"", false, errors.New("offline")}} {
		now := time.Now()
		w := newWatch(result{State: "module_settling", bootBefore: newBoot}, now)
		if w.observe(now.Add(3*time.Second), tc.boot, tc.complete, tc.err) != "pending_interrupted" {
			t.Fatal(tc)
		}
	}
}
