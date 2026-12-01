package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Pin the host tools. The versioned Google archive is immutable; verify the
// ZIP before extraction and never replace a working install until the staged
// adb has been validated.
const platformToolsVersion = "37.0.3"
const platformToolsURL = "https://dl.google.com/android/repository/platform-tools_r37.0.3-darwin.zip"
const platformToolsSHA = "df21339b9371fef9b19264404338dc686f59a88a1dce634b963da344909001d6"
const moduleURL = "https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/Thor_V43.zip"

type depsStatus struct {
	ADB          bool   `json:"adb"`
	ADBPath      string `json:"adbPath,omitempty"`
	ADBSource    string `json:"adbSource,omitempty"`
	Module       bool   `json:"module"`
	ModulePath   string `json:"modulePath,omitempty"`
	ModuleDetail string `json:"moduleDetail,omitempty"`
}

func supportDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "AYN Thor Wi-Fi Fix")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

func bundledADB() string {
	dir, err := supportDir()
	if err != nil {
		return ""
	}
	p := filepath.Join(dir, "platform-tools", "adb")
	if regularFile(p) {
		return p
	}
	return ""
}

func (a *app) depsSnapshot() depsStatus {
	d := depsStatus{ModulePath: a.folder}
	if p := findADB(); p != "" {
		d.ADB = true
		d.ADBPath = p
		if p == bundledADB() {
			d.ADBSource = "app"
		} else {
			d.ADBSource = "system"
		}
	}
	if _, err := readExactModule(a.folder); err == nil {
		d.Module = true
	} else {
		d.ModuleDetail = err.Error()
	}
	return d
}

func (a *app) addDepLog(s string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.depLog = append(a.depLog, time.Now().Format("15:04:05")+"  "+s)
	if len(a.depLog) > 100 {
		a.depLog = append([]string(nil), a.depLog[len(a.depLog)-100:]...)
	}
}

func (a *app) downloadADB() error {
	dir, err := supportDir()
	if err != nil {
		return err
	}
	a.addDepLog("Downloading pinned Platform-Tools " + platformToolsVersion + "...")
	adb, err := downloadADBFrom(platformToolsURL, platformToolsSHA, dir)
	if err != nil {
		return err
	}
	a.addDepLog("ADB ready: " + adb)
	return nil
}

func (a *app) downloadModule() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dest := filepath.Join(home, "Downloads", "Thor_V43.zip")
	a.addDepLog("Downloading the official Thor_V43.zip...")
	if err := downloadModuleFrom(moduleURL, dest, moduleSHA); err != nil {
		return err
	}
	a.addDepLog("Module verified: " + dest)
	a.mu.Lock()
	a.folder = dest
	a.mu.Unlock()
	return nil
}

func fetchToFile(url string, max int64, dest string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".download-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, max+1))
	if err != nil {
		tmp.Close()
		return err
	}
	if n > max {
		tmp.Close()
		return fmt.Errorf("download too large")
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, dest)
}

func shaFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func downloadADBFrom(url, expected, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	zipPath := filepath.Join(dir, ".platform-tools.zip")
	if err := fetchToFile(url, 128<<20, zipPath); err != nil {
		return "", err
	}
	defer os.Remove(zipPath)
	h, err := shaFile(zipPath)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(h, expected) {
		return "", fmt.Errorf("platform-tools SHA256 mismatch: got %s", h)
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	stage, err := os.MkdirTemp(dir, ".platform-tools.new-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	for _, f := range zr.File {
		name := filepath.Clean(f.Name)
		if !strings.HasPrefix(name, "platform-tools/") || name == "platform-tools/" {
			continue
		}
		target := filepath.Join(stage, name)
		if !strings.HasPrefix(target, stage+string(os.PathSeparator)) {
			return "", fmt.Errorf("invalid archive path: %s", name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return "", err
			}
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return "", err
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			rc.Close()
			return "", err
		}
		_, copyErr := io.Copy(out, rc)
		rc.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if closeErr != nil {
			return "", closeErr
		}
		if err := os.Chmod(target, 0755); err != nil {
			return "", err
		}
	}

	stagedPlatform := filepath.Join(stage, "platform-tools")
	stagedADB := filepath.Join(stagedPlatform, "adb")
	if !regularFile(stagedADB) {
		return "", fmt.Errorf("platform-tools archive has no adb")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	out, err := exec.CommandContext(ctx, stagedADB, "version").CombinedOutput()
	cancel()
	if err != nil {
		return "", fmt.Errorf("staged adb validation failed: %v: %s", err, out)
	}

	dest := filepath.Join(dir, "platform-tools")
	old := ""
	if _, err := os.Lstat(dest); err == nil {
		old = fmt.Sprintf("%s.old-%d", dest, time.Now().UnixNano())
		if err := os.Rename(dest, old); err != nil {
			return "", err
		}
	}
	if err := os.Rename(stagedPlatform, dest); err != nil {
		if old != "" {
			_ = os.Rename(old, dest)
		}
		return "", err
	}
	if old != "" {
		_ = os.RemoveAll(old)
	}
	return filepath.Join(dest, "adb"), nil
}

func downloadModuleFrom(url, dest, expected string) error {
	if st, err := os.Stat(dest); err == nil && st.Mode().IsRegular() {
		if h, err := shaFile(dest); err == nil && h == expected {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".thor-module-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	if err := fetchToFile(url, 64<<20, tmpName); err != nil {
		return err
	}
	h, err := shaFile(tmpName)
	if err != nil {
		return err
	}
	if h != expected {
		return fmt.Errorf("module SHA256 mismatch: got %s", h)
	}
	if err := os.Chmod(tmpName, 0644); err != nil {
		return err
	}
	return os.Rename(tmpName, dest)
}
