package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPermanentRejectInvalidArchive(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Thor_V43.zip")
	if e := os.WriteFile(p, []byte("wrong"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readExactModule(p); e == nil {
		t.Fatal("bad archive accepted")
	}
	if _, e := installPermanentScript([]byte("wrong")); e == nil {
		t.Fatal("bad archive accepted for root")
	}
}
func TestPermanentReadOnlyAndRemoveSyntax(t *testing.T) {
	for _, s := range []string{prod() + cleanPlan, stagedVerify, removeScript(), removalVerify(), renderInstallPermanent([]byte("fixture"))} {
		c := exec.Command("sh", "-n")
		c.Stdin = strings.NewReader(s)
		if o, e := c.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, o)
		}
	}
	if !strings.Contains(removeScript(), `"$M/remove"`) {
		t.Fatal("target flag missing")
	}
	if strings.Contains(removeScript(), "--remove-modules") {
		t.Fatal("global removal")
	}
}
