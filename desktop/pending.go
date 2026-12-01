package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Separate read-only gate. Never relax the installed gate or its use by removal.
// The original exact tuple, mount, inventory and boot/PID checks are retained.
func pendingGate() string {
	old := `    for f in pending disable remove; do absent "$M/$f" || stop MODULE_STATE; done
    [ -f "$M/last-good" ] && [ ! -L "$M/last-good" ] || stop LAST_GOOD_FILE
    need LAST_GOOD test "$(cat "$M/last-good")" = "$BOOT"`
	replacement := `    absent "$M/disable" || stop MODULE_DISABLED
    absent "$M/remove" || stop MODULE_REMOVAL_PENDING
    pending_current(){
        [ -d "$M/pending" ] && [ ! -L "$M/pending" ] || return 1
        [ "$(stat -c '%u:%g:%a' "$M/pending")" = 0:0:700 ] || return 1
        F="$M/pending/boot_id"
        [ -f "$F" ] && [ ! -L "$F" ] || return 1
        [ "$(stat -c '%u:%g:%a:%h' "$F")" = 0:0:600:1 ] || return 1
        [ "$(cat "$F")" = "$BOOT" ] || return 1
        [ -f "$M/trial.log" ] && [ ! -L "$M/trial.log" ] || return 1
        [ "$(stat -c '%u:%g:%a:%h' "$M/trial.log")" = 0:0:600:1 ] || return 1
        grep -Fxq "BOOT_ID=$BOOT" "$M/trial.log" && grep -Fxq EARLY_MOUNTS_PASS "$M/trial.log"
    }
    need CURRENT_BOOT_PENDING pending_current`
	if strings.Count(permanentGate, old) != 1 {
		return "echo STOP=PENDING_GATE_CONTRACT; exit 1\n"
	}
	s := strings.Replace(permanentGate, old, replacement, 1)
	end := `printf 'PREFLIGHT_PASS=%s\n' "$MODE"`
	if strings.Count(s, end) != 1 {
		return "echo STOP=PENDING_GATE_CONTRACT; exit 1\n"
	}
	return strings.Replace(s, end, `# A pending result is never an installed or mutation authorization.
`+moduleCheck+`verify_module "$M" || stop MODULE_CONTENT
need FINAL_PENDING pending_current
need FINAL_NO_DISABLE absent "$M/disable"
need FINAL_NO_REMOVE absent "$M/remove"
need FINAL_BOOT test "$(cat /proc/sys/kernel/random/boot_id)" = "$BOOT"
need FINAL_PID test "$(pidof system_server)" = "$PID"
need FINAL_INVENTORY module_inventory
printf 'PENDING_BOOT=%s\nPENDING_CURRENT_BOOT_PASS\n' "$BOOT"`, 1)
}

var pendingBootRE = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func pendingReceipt(out string, err error) (string, error) {
	if err != nil || strings.Contains(out, "STOP=") || strings.Count("\n"+out+"\n", "\nPENDING_CURRENT_BOOT_PASS\n") != 1 || strings.Contains(out, "PREFLIGHT_PASS=") {
		return "", fmt.Errorf("PENDING_UNVERIFIED")
	}
	boot := ""
	found := false
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "PENDING_BOOT=") {
			if found {
				return "", fmt.Errorf("DUPLICATE_BOOT")
			}
			found = true
			boot = strings.TrimPrefix(l, "PENDING_BOOT=")
		}
	}
	if !pendingBootRE.MatchString(boot) {
		return "", fmt.Errorf("INVALID_PENDING_BOOT")
	}
	return boot, nil
}
func (d *device) pendingProbe() (string, string) {
	out, e := d.expect("check-pending", pendingGate(), "PENDING_CURRENT_BOOT_PASS", 90*time.Second)
	boot, err := pendingReceipt(out, e)
	if err == nil {
		return boot, ""
	}
	for _, reason := range []string{"MODULE_DISABLED", "MODULE_REMOVAL_PENDING", "CURRENT_BOOT_PENDING", "FINAL_PENDING", "FINAL_NO_DISABLE", "FINAL_NO_REMOVE", "MODULE_CONTENT"} {
		if has(out, "STOP="+reason) {
			return "", reason
		}
	}
	return "", "PENDING_UNVERIFIED"
}
