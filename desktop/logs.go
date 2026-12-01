package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Resolve the executable, never the current working directory or user profile.
// A signed .app bundle is not a writable data directory, so the native macOS
// build keeps its portable sessions under ~/Library/Logs instead.
func localLogRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	if runtime.GOOS == "darwin" && isAppBundle(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return ensureLogRoot(filepath.Join(home, "Library", "Logs", "AYN Thor Wi-Fi Fix"))
	}
	return logRootFor(dir)
}

func isAppBundle(exeDir string) bool {
	p := filepath.ToSlash(filepath.Clean(exeDir))
	return strings.Contains(p, ".app/Contents/MacOS")
}

func realLogDir(path string) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("not a real log directory: %s", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	original, err := os.Stat(path)
	if err != nil {
		return err
	}
	target, err := os.Stat(resolved)
	if err != nil {
		return err
	}
	// SameFile handles macOS case-insensitive volumes and redirected parents.
	if !os.SameFile(original, target) {
		return fmt.Errorf("redirected log directory: %s", path)
	}
	return nil
}

func ensureLogRoot(root string) (string, error) {
	if err := os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	if err := realLogDir(root); err != nil {
		return "", err
	}
	// Confirm the directory is writable before opening the UI.
	probe, err := os.CreateTemp(root, ".write-test-")
	if err != nil {
		return "", err
	}
	if err := probe.Close(); err != nil {
		_ = os.Remove(probe.Name())
		return "", err
	}
	if err := os.Remove(probe.Name()); err != nil {
		return "", err
	}
	return root, nil
}

func logRootFor(dir string) (string, error) {
	return ensureLogRoot(filepath.Join(dir, "logs"))
}

func newLogSession(root string) (string, error) {
	if err := realLogDir(root); err != nil {
		return "", err
	}
	return os.MkdirTemp(root, "session-")
}

// No hardware identifiers or host paths are included in this summary.
func saveResult(dir, action string, r result) error {
	if err := realLogDir(dir); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "result.txt"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "ACTION=%s\nSTATE=%s\nADB=%t\nUSB=%t\nCOMPATIBLE=%t\nARCHIVE_VERIFIED=%t\nPERMANENT_ACTIVE_VERIFIED=%t\n", action, r.State, r.ADB, r.USB, r.Compatible, r.Files, r.Installed)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
