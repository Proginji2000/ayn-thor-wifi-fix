//go:build manual

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Read-only integration test. It never mutates the device: diagnostic only
// reads properties, hashes, mounts, module state and the root shell gates.
// Run with:
//
//	THOR_SERIAL=<serial> go test -tags manual -run TestLiveThorDiagnostic -v
func TestLiveThorDiagnostic(t *testing.T) {
	serial := os.Getenv("THOR_SERIAL")
	if serial == "" {
		t.Skip("THOR_SERIAL is not set")
	}
	zip := os.Getenv("THOR_MODULE_ZIP")
	if zip == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		zip = filepath.Join(home, "Downloads", "Thor_V43.zip")
	}
	adb := findADB()
	if adb == "" {
		t.Fatal("adb not found")
	}
	d := &device{adb: adb, serial: serial, logs: t.TempDir()}
	r := diagnostic(d, zip)
	t.Logf("adb=%t usb=%t compatible=%t files=%t installed=%t state=%s detail=%s logs=%s",
		r.ADB, r.USB, r.Compatible, r.Files, r.Installed, r.State, r.Detail, r.Logs)
	if r.State != "ready" && r.State != "already_fixed" {
		t.Fatalf("expected ready or already_fixed, got %s (%s)", r.State, r.Detail)
	}
	if !r.ADB || !r.USB || !r.Compatible || !r.Files {
		t.Fatalf("incomplete result: %+v", r)
	}
	if r.State == "already_fixed" && !r.Installed {
		t.Fatalf("already_fixed without installed flag: %+v", r)
	}
}
