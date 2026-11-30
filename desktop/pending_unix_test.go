//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Execute the actual pending marker helper against inert temporary files, not Android.
func TestPendingMarkerFiles(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("root-owned fixture requires root")
	}
	s := pendingGate()
	start := strings.Index(s, "    pending_current(){")
	end := strings.Index(s, "    need CURRENT_BOOT_PENDING")
	if start < 0 || end < start {
		t.Fatal("helper missing")
	}
	helper := s[start:end]
	for _, name := range []string{"valid", "stale", "symlink", "wrong_mode", "no_early_evidence", "missing", "hardlink"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			pd := filepath.Join(dir, "pending")
			if e := os.Mkdir(pd, 0700); e != nil {
				t.Fatal(e)
			}
			marker := filepath.Join(pd, "boot_id")
			id := newBoot
			if name == "stale" {
				id = oldBoot
			}
			if e := os.WriteFile(marker, []byte(id+"\n"), 0600); e != nil {
				t.Fatal(e)
			}
			trial := "BOOT_ID=" + newBoot + "\nEARLY_MOUNTS_PASS\n"
			if name == "no_early_evidence" {
				trial = "BOOT_ID=" + newBoot + "\n"
			}
			if e := os.WriteFile(filepath.Join(dir, "trial.log"), []byte(trial), 0600); e != nil {
				t.Fatal(e)
			}
			switch name {
			case "symlink":
				if e := os.Rename(marker, marker+".real"); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(marker+".real", marker); e != nil {
					t.Fatal(e)
				}
			case "wrong_mode":
				if e := os.Chmod(marker, 0666); e != nil {
					t.Fatal(e)
				}
			case "missing":
				if e := os.Remove(marker); e != nil {
					t.Fatal(e)
				}
			case "hardlink":
				if e := os.Link(marker, marker+".other"); e != nil {
					t.Fatal(e)
				}
			}
			cmd := exec.Command("sh", "-c", helper+"\npending_current")
			cmd.Env = append(os.Environ(), "M="+dir, "BOOT="+newBoot)
			out, e := cmd.CombinedOutput()
			if (e == nil) != (name == "valid") {
				t.Fatalf("%s %v", out, e)
			}
		})
	}
}
