package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalLogRootAndSessions(t *testing.T) {
	dir := t.TempDir()
	root, err := logRootFor(dir)
	if err != nil || root != filepath.Join(dir, "logs") {
		t.Fatalf("root=%q err=%v", root, err)
	}
	a, err := newLogSession(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := newLogSession(root)
	if err != nil {
		t.Fatal(err)
	}
	if a == b || filepath.Dir(a) != root || filepath.Dir(b) != root {
		t.Fatal("session collision or outside root")
	}
	if _, err = logRootFor(dir); err != nil {
		t.Fatal(err)
	}
}
func TestLogRootRejectsFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "logs"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := logRootFor(dir); err == nil {
		t.Fatal("accepted file as log directory")
	}
}
func TestLogRootRejectsRedirect(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	link := filepath.Join(dir, "logs")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := logRootFor(dir); err == nil {
		t.Fatal("accepted redirected root")
	}
	if _, err := newLogSession(link); err == nil {
		t.Fatal("accepted redirected session parent")
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatal("outside directory modified")
	}
}

func TestResultSummary(t *testing.T) {
	dir := t.TempDir()
	if e := saveResult(dir, "check", result{State: "already_fixed", Installed: true}); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "result.txt"))
	if e != nil || !strings.Contains(string(b), "PERMANENT_ACTIVE_VERIFIED=true") {
		t.Fatalf("%s %v", b, e)
	}
	if e = saveResult(dir, "check", result{}); e == nil {
		t.Fatal("overwrote summary")
	}
}
