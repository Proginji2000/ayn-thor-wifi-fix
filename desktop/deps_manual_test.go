//go:build manual

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Network-facing manual test for the pinned Platform-Tools archive. It uses
// the real official ZIP, verifies the SHA-256, exercises the existing-install
// preservation on a bad SHA, then performs the real atomic replacement and
// runs the staged adb. Nothing is installed in the app support directory.
func TestPinnedPlatformToolsDownload(t *testing.T) {
	dir := t.TempDir()
	oldADB := filepath.Join(dir, "platform-tools", "adb")
	if err := os.MkdirAll(filepath.Dir(oldADB), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldADB, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}

	// A wrong SHA must leave the existing install untouched.
	if _, err := downloadADBFrom(platformToolsURL, strings.Repeat("0", 64), dir); err == nil {
		t.Fatal("bad SHA accepted")
	}
	if b, err := os.ReadFile(oldADB); err != nil || string(b) != "old" {
		t.Fatalf("existing adb was replaced on bad SHA: %q %v", b, err)
	}

	// The real pinned archive replaces it atomically after validation.
	adb, err := downloadADBFrom(platformToolsURL, platformToolsSHA, dir)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(adb, "version").CombinedOutput()
	if err != nil {
		t.Fatalf("adb version: %v: %s", err, out)
	}
	if !strings.Contains(string(out), platformToolsVersion) {
		t.Fatalf("unexpected adb version: %s", out)
	}
	if b, err := os.ReadFile(oldADB); err != nil || string(b) == "old" {
		t.Fatalf("existing adb was not replaced: %q %v", b, err)
	}
	leftovers, err := filepath.Glob(filepath.Join(dir, "platform-tools.old-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Fatalf("old install leftover: %v", leftovers)
	}
}
