package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEmbeddedHashes(t *testing.T) {
	if sha(worker) != hashes[0] || sha(enable) != hashes[1] {
		t.Fatal("embedded hashes")
	}
}
func TestRealGateSyntax(t *testing.T) {
	for _, s := range []string{prod() + plan, permanentGate, postScript(prod(), "install", receipt{"11111111-1111-1111-1111-111111111111", "1:2", "3:4"}, true)} {
		c := exec.Command("sh", "-n")
		c.Stdin = strings.NewReader(s)
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatalf("syntax %s %v", b, e)
		}
	}
}
func TestInvalidReceipt(t *testing.T) {
	for _, s := range []string{"MOVE_PASS", "BOOT=abc\nLOCK=1:2\nPENDING=3:4\nMOVE_PASS", "BOOT=11111111-1111-1111-1111-111111111111\nLOCK=1:2\nPENDING=bad\nMOVE_PASS"} {
		if _, e := receiptFrom(s); e == nil {
			t.Fatal("invalid accepted")
		}
	}
}
func TestInvalidInput(t *testing.T) {
	if _, e := actionScript(prod(), "install", [][]byte{worker, enable, []byte("bad"), []byte("bad"), []byte("bad")}); e == nil {
		t.Fatal("invalid accepted")
	}
	if _, e := actionScript(prod(), "other", nil); e == nil {
		t.Fatal("invalid action")
	}
}
func fixture(t *testing.T) (string, [][]byte, string, string) {
	t.Helper()
	// This fixture executes the Android gate scripts against the host. They
	// assume Linux root-owned paths and GNU coreutils (stat -c, mv -T); macOS
	// validates their syntax in TestRealGateSyntax and runs them on-device.
	if runtime.GOOS == "darwin" {
		t.Skip("Android gate lifecycle requires Linux root with GNU coreutils")
	}
	old := append([]string(nil), hashes...)
	t.Cleanup(func() { hashes = old })
	payload := [][]byte{worker, enable, []byte("INERT JAR"), []byte("INERT ODEX"), []byte("INERT VDEX")}
	v := verifier
	for i, b := range payload {
		h := sha(b)
		v = strings.ReplaceAll(v, hashes[i], h)
		hashes[i] = h
	}
	p := t.TempDir()
	lock := filepath.Join(p, "mock-lock")
	g := `BOOT=11111111-1111-1111-1111-111111111111
gate(){
 if [ -n "$LOCK_ID" ]; then [ "$(identity "$LOCK")" = "$LOCK_ID" ] || stop LOCK_IDENTITY; else absent "$LOCK" || stop ACTIVE_LOCK; fi
}
`
	return prefix(p, lock, g, v), payload, p, lock
}
func call(t *testing.T, s string, want bool) string {
	t.Helper()
	s = strings.ReplaceAll(s, "/system/bin/sh -n", "/bin/sh -n")
	c := exec.Command("sh")
	c.Stdin = strings.NewReader(s)
	b, e := c.CombinedOutput()
	if (e == nil) != want {
		t.Fatalf("expected %v, got %v: %s", want, e, b)
	}
	return string(b)
}
func move(t *testing.T, pre, act string, p [][]byte) receipt {
	t.Helper()
	s, e := actionScript(pre, act, p)
	if e != nil {
		t.Fatal(e)
	}
	r, e := receiptFrom(call(t, s, true))
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func commit(t *testing.T, pre, act string, r receipt) {
	t.Helper()
	call(t, postScript(pre, act, r, false), true)
	call(t, postScript(pre, act, r, true), true)
	call(t, pre+plan, true)
}
func TestLifecycle(t *testing.T) {
	pre, p, dir, _ := fixture(t)
	call(t, pre+plan, true)
	r := move(t, pre, "install", p)
	commit(t, pre, "install", r)
	base := filepath.Join(dir, "thor-wifi-manual")
	before, e := os.Stat(base)
	if e != nil {
		t.Fatal(e)
	}
	r = move(t, pre, "uninstall", nil)
	commit(t, pre, "uninstall", r)
	r = move(t, pre, "restore", nil)
	commit(t, pre, "restore", r)
	after, e := os.Stat(base)
	if e != nil || !os.SameFile(before, after) {
		t.Fatal("inode changed")
	}
}
func TestDuplicate(t *testing.T) {
	pre, p, _, _ := fixture(t)
	commit(t, pre, "install", move(t, pre, "install", p))
	s, e := actionScript(pre, "install", p)
	if e != nil {
		t.Fatal(e)
	}
	call(t, s, false)
}
func TestInterruptedAfterMove(t *testing.T) {
	pre, p, _, _ := fixture(t)
	r := move(t, pre, "install", p)
	call(t, pre+plan, false)
	s, _ := actionScript(pre, "install", p)
	call(t, s, false)
	commit(t, pre, "install", r)
}
func TestCorruptAfterMove(t *testing.T) {
	pre, p, dir, _ := fixture(t)
	r := move(t, pre, "install", p)
	if e := os.WriteFile(filepath.Join(dir, "thor-wifi-manual", "bundle", "input.jar"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	call(t, postScript(pre, "install", r, false), false)
	call(t, postScript(pre, "install", r, true), false)
}
func TestSymlinkCollision(t *testing.T) {
	pre, p, dir, _ := fixture(t)
	if e := os.Symlink("missing", filepath.Join(dir, "thor-wifi-manual")); e != nil {
		t.Fatal(e)
	}
	s, _ := actionScript(pre, "install", p)
	call(t, s, false)
}
func TestExistingLock(t *testing.T) {
	pre, p, _, lock := fixture(t)
	if e := os.Mkdir(lock, 0700); e != nil {
		t.Fatal(e)
	}
	s, _ := actionScript(pre, "install", p)
	call(t, s, false)
}
func TestTamperedJournal(t *testing.T) {
	pre, p, dir, _ := fixture(t)
	r := move(t, pre, "install", p)
	if e := os.WriteFile(filepath.Join(dir, "thor-rc4-pending", "intent"), []byte("wrong"), 0600); e != nil {
		t.Fatal(e)
	}
	call(t, postScript(pre, "install", r, false), false)
}
