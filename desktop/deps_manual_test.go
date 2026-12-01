//go:build manual

package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Network-facing manual test for the pinned Platform-Tools archive. It
// downloads the exact pinned version/SHA, extracts atomically and runs the
// staged adb; nothing is installed in the app support directory.
func TestPinnedPlatformToolsDownload(t *testing.T) {
	adb, err := downloadADBFrom(platformToolsURL, platformToolsSHA, t.TempDir())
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
}
