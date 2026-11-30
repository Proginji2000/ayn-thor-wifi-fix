package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownloadADBFrom(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	adb, err := zw.Create("platform-tools/adb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adb.Write([]byte("#!/bin/sh\necho adb\n")); err != nil {
		t.Fatal(err)
	}
	other, err := zw.Create("platform-tools/other")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(buf.Bytes())
	}))
	defer srv.Close()
	dir := t.TempDir()
	got, err := downloadADBFrom(srv.URL, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !regularFile(got) || filepath.Base(got) != "adb" {
		t.Fatalf("adb not extracted: %s", got)
	}
	st, err := os.Stat(got)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0755 {
		t.Fatalf("mode %o", st.Mode().Perm())
	}
}

func TestDownloadModuleFrom(t *testing.T) {
	payload := []byte("fixture module bytes")
	sum := sha256.Sum256(payload)
	expected := hex.EncodeToString(sum[:])
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	dest := filepath.Join(dir, "Thor_V43.zip")
	if err := downloadModuleFrom(srv.URL, dest, expected); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("module mismatch: %v", err)
	}
	if err := downloadModuleFrom(srv.URL, dest, expected); err != nil {
		t.Fatal("valid existing module was not reused:", err)
	}
	bad := filepath.Join(dir, "bad.zip")
	if err := downloadModuleFrom(srv.URL, bad, strings.Repeat("0", 64)); err == nil {
		t.Fatal("bad SHA accepted")
	}
}

func TestDepsSnapshot(t *testing.T) {
	a := &app{folder: filepath.Join(t.TempDir(), "missing.zip")}
	d := a.depsSnapshot()
	if d.Module || d.ModulePath != a.folder || d.ModuleDetail == "" {
		t.Fatalf("unexpected module state: %+v", d)
	}
}

func TestDependencyEndpointGuards(t *testing.T) {
	a := &app{host: "127.0.0.1:12345", token: "testsecret", quit: make(chan struct{})}
	for _, tc := range []struct {
		method, path, token string
		busy, depBusy       bool
		want                int
	}{
		{"POST", "/dependencies/adb", "", false, false, 403},
		{"GET", "/dependencies/adb", "testsecret", false, false, 404},
		{"POST", "/dependencies/module", "testsecret", true, false, 409},
		{"POST", "/dependencies/module", "testsecret", false, true, 409},
	} {
		a.busy, a.depBusy = tc.busy, tc.depBusy
		r := httptest.NewRequest(tc.method, "http://"+a.host+tc.path, strings.NewReader(`{}`))
		if tc.token != "" {
			r.Header.Set("X-Thor-Token", tc.token)
		}
		w := httptest.NewRecorder()
		a.handler(w, r)
		if w.Code != tc.want {
			t.Fatalf("%s %s: %d != %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}
