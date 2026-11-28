//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// ADB fixture: no device contacted; exercise diagnostic state branches with actual log output.
func TestDiagnosticStates(t *testing.T) {
	for _, tc := range []struct {
		name, stock, permanent, pending, state string
		installed, compatible                  bool
	}{
		{"stock", "MANUAL=ABSENT\nRETIRED=VERIFIED\nCLEAN_STOCK_PASS", "STOP=MODULE_INVENTORY", "", "files_missing", false, true},
		{"active", "STOP=V43_NOT_DISABLED", "PREFLIGHT_PASS=installed", "", "already_fixed", true, true},
		{"disabled", "STOP=MODULE_ALREADY_PRESENT", "STOP=MODULE_STATE", "STOP=MODULE_DISABLED", "blocked", false, false},
		{"manual", "MANUAL=VERIFIED\nRETIRED=ABSENT\nCLEAN_STOCK_PASS", "STOP=MODULE_INVENTORY", "", "cleanup_required", false, true},
		{"invalid_active", "STOP=V43_NOT_DISABLED", "STOP=TUPLE_HASH", "", "blocked", false, false},
		{"pending", "STOP=V43_NOT_DISABLED", "STOP=MODULE_STATE", "PENDING_BOOT=" + newBoot + "\nPENDING_CURRENT_BOOT_PASS", "module_settling", false, true},
		{"pending_disabled", "STOP=V43_NOT_DISABLED", "STOP=MODULE_STATE", "STOP=MODULE_DISABLED", "blocked", false, false},
		{"pending_removed", "STOP=V43_NOT_DISABLED", "STOP=MODULE_STATE", "STOP=MODULE_REMOVAL_PENDING", "blocked", false, false},
		{"pending_stale", "STOP=V43_NOT_DISABLED", "STOP=MODULE_STATE", "STOP=CURRENT_BOOT_PENDING", "blocked", false, false},
		{"pending_tampered", "STOP=V43_NOT_DISABLED", "STOP=MODULE_STATE", "STOP=MODULE_CONTENT", "blocked", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			adb := filepath.Join(dir, "adb")
			stock := filepath.Join(dir, "stock")
			installed := filepath.Join(dir, "installed")
			for path, content := range map[string]string{stock: tc.stock + "\n", installed: tc.permanent + "\n", filepath.Join(dir, "pending"): tc.pending + "\n"} {
				if e := os.WriteFile(path, []byte(content), 0600); e != nil {
					t.Fatal(e)
				}
			}
			script := `#!/bin/sh
case "$1" in
version) echo 'Android Debug Bridge';;
devices) printf 'List of devices attached\nfixture device\n';;
-d) echo fixture;;
-s) case "$4" in
getprop) echo Thor_V1.0.0.377_20260206_165408_user;;
-T) input=$(cat); case "$input" in *PENDING_CURRENT_BOOT_PASS*) cat "$(dirname "$0")/pending";; *CLEAN_STOCK_PASS*) cat "$(dirname "$0")/stock";; *) cat "$(dirname "$0")/installed";; esac;;
*) exit 1;; esac;;
*) exit 1;; esac
`
			// command args for root shell are -s fixture shell -T ...; getprop is argument 4.
			if e := os.WriteFile(adb, []byte(script), 0700); e != nil {
				t.Fatal(e)
			}
			d := device{adb: adb, logs: dir}
			r := diagnostic(&d, filepath.Join(dir, "missing.zip"))
			if r.State != tc.state || r.Installed != tc.installed || r.Compatible != tc.compatible {
				t.Fatalf("got %+v", r)
			}
			if _, e := os.Stat(filepath.Join(dir, "001-check-clean-stock.txt")); e != nil {
				t.Fatal(e)
			}
		})
	}
}
