package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

//go:embed worker.sh
var worker []byte

//go:embed enable.sh
var enable []byte

//go:embed stock-gate.sh
var stockGate string

//go:embed verify-tree.sh
var verifier string

//go:embed permanent-preflight.sh
var permanentGate string

var names = []string{"worker.sh", "enable.sh", "bundle/input.jar", "bundle/service-wifi.odex", "bundle/service-wifi.vdex"}
var hashes = []string{"87da2139d36299dcc145c2732f078e264f7424742df703daf845e2ab8f9b6c2f", "1b9c926910ffb6f44764557590dcdad5f8426e19ab3d64b588beacf7dc4ebb46", "3a4f3d5df69a2c7ed733c5454599921ab98974d243b4c4448391812a3e468202", "5f52a3e8434bc473821d661fcb56cafee666960c42068cb57673176fe8460d41", "cd07ab2a5645cae97b114c5c33b3f60b2f96cfe4ad15d300dddf7c3c89efd67c"}

var version = "AYN Thor Wi-Fi Fix v1.0.0-rc.3-macos.2 - pilote prive"

func sha(b []byte) string   { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
func require(ok bool, msg string) error {
	if !ok {
		return fmt.Errorf("%s", msg)
	}
	return nil
}
func payload(dir string) ([][]byte, error) {
	st, e := os.Lstat(dir)
	if e != nil {
		return nil, e
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("dossier source invalide")
	}
	a := [][]byte{worker, enable}
	for _, n := range names[2:] {
		p := filepath.Join(dir, filepath.Base(n))
		s, e := os.Lstat(p)
		if e != nil {
			return nil, e
		}
		if !s.Mode().IsRegular() || s.Size() > 32*1024*1024 {
			return nil, fmt.Errorf("fichier non regulier ou trop grand: %s", p)
		}
		f, e := os.Open(p)
		if e != nil {
			return nil, e
		}
		b, e := io.ReadAll(io.LimitReader(f, 32*1024*1024+1))
		f.Close()
		if e != nil {
			return nil, e
		}
		a = append(a, b)
	}
	for i, b := range a {
		if sha(b) != hashes[i] {
			return nil, fmt.Errorf("SHA256 incorrect: %s", names[i])
		}
	}
	return a, nil
}

const common = `set -eu
umask 077
LOCK_ID=
BASE=$PARENT/thor-wifi-manual
RET=$PARENT/thor-wifi-manual-rc4-retired
PEND=$PARENT/thor-rc4-pending
stop(){ echo "STOP=$1"; exit 1; }
absent(){ [ ! -e "$1" ] && [ ! -L "$1" ]; }
identity(){ stat -c '%d:%i' "$1"; }
hash_eq(){ H=$(sha256sum < "$1") || return 1; [ "${H%% *}" = "$2" ]; }
[ -d "$PARENT" ] && [ ! -L "$PARENT" ] || stop PARENT
case "$(stat -c '%u:%g:%a' "$PARENT")" in 0:0:700|0:0:710|0:0:711|0:0:750|0:0:751|0:0:755) ;; *) stop PARENT_MODE;; esac
`

func prefix(parent, lock, gate, verify string) string {
	return "PARENT=" + quote(parent) + "\nLOCK=" + quote(lock) + "\n" + common + gate + "\n" + verify + "\n"
}
func prod() string { return prefix("/data/local", "/dev/thor-v35.lock", stockGate, verifier) }

const ids = `file_ids(){
    printf '%s\n' "$(identity "$1")"
    for n in worker.sh enable.sh bundle/input.jar bundle/service-wifi.odex bundle/service-wifi.vdex; do identity "$1/$n" || return 1; done
}
`
const plan = `gate
if ! absent "$PEND"; then stop PENDING_TRANSACTION; fi
if absent "$BASE"; then echo MANUAL=ABSENT; elif verify "$BASE"; then echo MANUAL=VERIFIED; else stop MANUAL_UNKNOWN; fi
if absent "$RET"; then echo RETIRED=ABSENT; elif verify "$RET"; then echo RETIRED=VERIFIED; else stop RETIRED_UNKNOWN; fi
echo STOCK_PLAN_PASS
`

func actionScript(pre, action string, data [][]byte) (string, error) {
	if action != "install" && action != "uninstall" && action != "restore" {
		return "", fmt.Errorf("action invalide")
	}
	if action == "install" {
		if len(data) != 5 {
			return "", fmt.Errorf("payload manquant")
		}
		for i, b := range data {
			if sha(b) != hashes[i] {
				return "", fmt.Errorf("hash %s", names[i])
			}
		}
	}
	s := pre + ids + "ACTION=" + quote(action) + "\n" + `gate
absent "$PEND" || stop PENDING_TRANSACTION
case "$ACTION" in
install) absent "$BASE" && absent "$RET" || stop COLLISION;;
uninstall) verify "$BASE" && absent "$RET" || stop ACTIVE_OR_COLLISION;;
restore) verify "$RET" && absent "$BASE" || stop RETIRED_OR_COLLISION;;
esac
mkdir -m 700 "$LOCK" || stop LOCK
LOCK_ID=$(identity "$LOCK")
[ "$(stat -c '%u:%g:%a' "$LOCK")" = 0:0:700 ] || stop LOCK_MODE
gate
mkdir -m 700 "$PEND" || stop PENDING_COLLISION
[ "$(stat -c '%u:%g:%a' "$PEND")" = 0:0:700 ] || stop PENDING_MODE
printf '%s\n' "$ACTION" "$BOOT" "$LOCK_ID" > "$PEND/start"
sync
`
	if action == "install" {
		s += `mkdir -m 755 "$PEND/stage"
mkdir -m 700 "$PEND/stage/bundle"
mkdir -m 755 "$PEND/stage/proofs"
set -C
`
		for i, b := range data {
			enc := base64.StdEncoding.EncodeToString(b)
			var lines strings.Builder
			for len(enc) > 76 {
				lines.WriteString(enc[:76] + "\n")
				enc = enc[76:]
			}
			lines.WriteString(enc + "\n")
			s += "base64 -d > \"$PEND/stage/" + names[i] + "\" <<'RC4_DATA_EOF'\n" + lines.String() + "RC4_DATA_EOF\n"
		}
		s += `set +C
verify "$PEND/stage" || stop IMPORT_HASH
/system/bin/sh -n "$PEND/stage/worker.sh"
/system/bin/sh -n "$PEND/stage/enable.sh"
SRC=$PEND/stage; DST=$BASE
`
	} else if action == "uninstall" {
		s += "SRC=$BASE; DST=$RET\n"
	} else {
		s += "SRC=$RET; DST=$BASE\n"
	}
	s += `gate
verify "$SRC" && absent "$DST" || stop MOVE_PRECONDITION
file_ids "$SRC" > "$PEND/ids"
printf '%s\n' "$SRC" "$DST" > "$PEND/intent"
sync
mv -T -n -- "$SRC" "$DST" || stop MOVE
absent "$SRC" && verify "$DST" || stop MOVE_POSTCONDITION
[ "$(file_ids "$DST")" = "$(cat "$PEND/ids")" ] || stop TREE_IDENTITY
sync
printf 'BOOT=%s\nLOCK=%s\nPENDING=%s\n' "$BOOT" "$LOCK_ID" "$(identity "$PEND")"
echo MOVE_PASS
`
	return s, nil
}

var identRE = regexp.MustCompile(`^[0-9]+:[0-9]+$`)
var bootRE = regexp.MustCompile(`^[a-f0-9-]{36}$`)

type receipt struct{ boot, lock, pending string }

func receiptFrom(out string) (receipt, error) {
	a := strings.Split(strings.TrimSpace(out), "\n")
	if len(a) != 4 || !strings.HasPrefix(a[0], "BOOT=") || !strings.HasPrefix(a[1], "LOCK=") || !strings.HasPrefix(a[2], "PENDING=") || a[3] != "MOVE_PASS" {
		return receipt{}, fmt.Errorf("rapport de transaction incomplet")
	}
	r := receipt{a[0][5:], a[1][5:], a[2][8:]}
	if !bootRE.MatchString(r.boot) || !identRE.MatchString(r.lock) || !identRE.MatchString(r.pending) {
		return receipt{}, fmt.Errorf("identite invalide")
	}
	return r, nil
}
func postScript(pre, action string, r receipt, finish bool) string {
	s := pre + ids + "ACTION=" + quote(action) + "\nLOCK_ID=" + quote(r.lock) + "\n" + `[ "$BOOT" = ` + quote(r.boot) + ` ] || stop BOOT_CHANGED
[ -d "$PEND" ] && [ ! -L "$PEND" ] && [ "$(stat -c '%u:%g:%a' "$PEND")" = 0:0:700 ] && [ "$(identity "$PEND")" = ` + quote(r.pending) + ` ] || stop PENDING_ID
[ "$(stat -c '%u:%g:%a' "$LOCK")" = 0:0:700 ] || stop LOCK_MODE
gate
for n in start intent ids; do
    [ -f "$PEND/$n" ] && [ ! -L "$PEND/$n" ] && [ "$(stat -c '%u:%g:%a:%h' "$PEND/$n")" = 0:0:600:1 ] || stop JOURNAL_FILE
done
absent "$PEND/commit" || stop COMMIT_ALREADY_PRESENT
[ "$(cat "$PEND/start")" = "$(printf '%s\n' "$ACTION" "$BOOT" "$LOCK_ID")" ] || stop START_RECORD
case "$ACTION" in
install) SRC=$PEND/stage; DST=$BASE; absent "$RET" || stop COLLISION;;
uninstall) SRC=$BASE; DST=$RET;;
restore) SRC=$RET; DST=$BASE;;
*) stop ACTION;;
esac
[ "$(cat "$PEND/intent")" = "$(printf '%s\n' "$SRC" "$DST")" ] || stop INTENT
absent "$SRC" && verify "$DST" || stop FINAL_TREE
[ "$(file_ids "$DST")" = "$(cat "$PEND/ids")" ] || stop FINAL_ID
gate
`
	if !finish {
		return s + "echo INDEPENDENT_POSTCONDITION_PASS\n"
	}
	return s + `[ -z "$(ls -A "$LOCK")" ] || stop LOCK_NOT_EMPTY
A=$(mktemp -d "$PARENT/thor-rc4-journal.XXXXXX")
[ "$(stat -c '%u:%g:%a' "$A")" = 0:0:700 ] || stop JOURNAL_MODE
printf '%s\n' COMMITTED > "$PEND/commit"
sync
mv -T -n -- "$PEND" "$A/record"
absent "$PEND" && [ "$(identity "$A/record")" = ` + quote(r.pending) + ` ] || stop JOURNAL_MOVE
sync
[ "$(identity "$LOCK")" = "$LOCK_ID" ] || stop LOCK_CHANGED
rmdir "$LOCK" || stop LOCK_RELEASE
sync
echo COMMIT_PASS
`
}

// Only already-authorized adb root is used. No root setup, flash, or grant.
type device struct {
	adb, logs string
	serial    string
	seq       int
	event     func(string, string)
}

func (d *device) emit(key, detail string) {
	if d.event != nil {
		d.event(key, detail)
	}
}

func (d *device) run(label, script string, timeout time.Duration) (string, error) {
	d.seq++
	d.emit("stage_start", label)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	fmt.Println("Operation:", label)
	target := []string{"-d"}
	if d.serial != "" {
		target = []string{"-s", d.serial}
	}
	cmd := exec.CommandContext(ctx, d.adb, append(target, "shell", "-T", "su -c /system/bin/sh")...)
	hide(cmd)
	cmd.Stdin = strings.NewReader(script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	e := cmd.Run()
	out := strings.ReplaceAll(stdout.String(), "\r", "")
	fmt.Print(out)
	if stderr.Len() > 0 {
		fmt.Print(stderr.String())
	}
	log := filepath.Join(d.logs, fmt.Sprintf("%03d-%s.txt", d.seq, label))
	if le := os.WriteFile(log, []byte(out+"\n--- stderr ---\n"+stderr.String()), 0600); le != nil {
		return out, le
	}
	if e != nil {
		return out, fmt.Errorf("%s: %w; voir %s", label, e, log)
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	return out, nil
}
func has(out, marker string) bool {
	for _, l := range strings.Split(out, "\n") {
		if l == marker {
			return true
		}
	}
	return false
}
func (d *device) expect(label, script, marker string, timeout time.Duration) (string, error) {
	out, e := d.run(label, script, timeout)
	if e != nil || !has(out, marker) || strings.Contains(out, "STOP=") {
		d.emit("stage_not_confirmed", label)
		if e != nil {
			return out, e
		}
		return out, fmt.Errorf("marqueur absent ou STOP: %s", marker)
	}
	d.emit("stage_ok", label)
	return out, nil
}
func (d *device) mutate(action string, data [][]byte) error {
	out0, e := d.expect("stock-plan", prod()+plan, "STOCK_PLAN_PASS", 90*time.Second)
	if e != nil {
		return e
	}
	if action == "install" && has(out0, "MANUAL=VERIFIED") && has(out0, "RETIRED=ABSENT") {
		fmt.Println("ALREADY_INSTALLED - fichiers exacts deja presents, aucune ecriture")
		return nil
	}
	s, e := actionScript(prod(), action, data)
	if e != nil {
		return e
	}
	out, e := d.expect(action, s, "MOVE_PASS", 5*time.Minute)
	if e != nil {
		return e
	}
	r, e := receiptFrom(out)
	if e != nil {
		return e
	}
	if _, e = d.expect("independent", postScript(prod(), action, r, false), "INDEPENDENT_POSTCONDITION_PASS", 90*time.Second); e != nil {
		return e
	}
	if _, e = d.expect("commit", postScript(prod(), action, r, true), "COMMIT_PASS", 90*time.Second); e != nil {
		return e
	}
	_, e = d.expect("final-plan", prod()+plan, "STOCK_PLAN_PASS", 90*time.Second)
	return e
}
func (d *device) activate() error {
	s := prod() + `gate
absent "$PEND" && verify "$BASE" && absent "$RET" || stop MANUAL_STATE
[ ! -e "$BASE/proofs/$BOOT" ] && [ ! -L "$BASE/proofs/$BOOT" ] || stop ALREADY_ATTEMPTED
/system/bin/sh -n "$BASE/enable.sh"
/system/bin/sh "$BASE/enable.sh"
echo DISPATCHED_NOT_YET_ACTIVE
printf 'BOOT=%s\n' "$BOOT"
`
	out, e := d.expect("activate", s, "DISPATCHED_NOT_YET_ACTIVE", 90*time.Second)
	if e != nil {
		return e
	}
	boot := ""
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "BOOT=") {
			boot = l[5:]
		}
	}
	if !bootRE.MatchString(boot) {
		return fmt.Errorf("boot absent")
	}
	fmt.Println("Activation lancee. Le framework peut redemarrer. Ne debranchez pas la Thor.")
	// Only read proof after launch; do not kill/retry the detached worker or disable watchdog.
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(10 * time.Second)
		q := `set -eu
[ "$(cat /proc/sys/kernel/random/boot_id)" = ` + quote(boot) + ` ] || { echo BOOT_CHANGED; exit 1; }
P=/data/local/thor-wifi-manual/proofs/` + boot + `/proof.log
if [ -f "$P" ] && [ ! -L "$P" ]; then tail -n 12 "$P"; fi
`
		o, e := d.run("health", q, 20*time.Second)
		if e != nil {
			if has(o, "BOOT_CHANGED") {
				return fmt.Errorf("redemarrage detecte; verifier l'etat stock")
			}
			continue
		}
		if strings.Contains(o, "WIFI_FIX_ACTIVE") && strings.Contains(o, "WATCHDOG_DISARMED") {
			return d.verifyActive(boot)
		}
		if strings.Contains(o, "STOP_") || strings.Contains(o, "ROLLBACK_REBOOT_REQUESTED") || strings.Contains(o, "NO_MOUNT_ATTEMPTED") {
			return fmt.Errorf("echec signale par worker; ne pas relancer")
		}
	}
	return fmt.Errorf("activation non confirmee; ne pas relancer, laisser le watchdog agir")
}
func (d *device) verifyActive(boot string) error {
	s := `set -eu
[ "$(id -u)" = 0 ]
[ "$(cat /proc/sys/kernel/random/boot_id)" = ` + quote(boot) + ` ]
[ "$(cat /sys/bus/pci/devices/0000:01:00.0/power/control)" = auto ]
[ "$(timeout 5 service check wifi)" = 'Service wifi: found' ]
[ ! -e /dev/thor-v35.lock/armed ]
PID=$(pidof system_server); Z=$(pidof zygote64)
for p in "$PID" "$Z"; do case "$p" in ''|*[!0-9]*) exit 1;; esac; done
for p in 1 "$Z" "$PID"; do
`
	paths := []string{"/apex/com.android.wifi/javalib/service-wifi.jar", "/system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.odex", "/system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.vdex"}
	for i, p := range paths {
		s += "T=" + quote(p) + "\nH=$(sha256sum < \"/proc/$p/root$T\")\n[ \"${H%% *}\" = " + hashes[i+2] + " ]\n[ \"$(awk -v t=\"$T\" '$5==t{n++}END{print n+0}' \"/proc/$p/mountinfo\")\" = 1 ]\n"
	}
	s += `done
[ "$(pidof system_server)" = "$PID" ]
[ "$(cat /proc/sys/kernel/random/boot_id)" = ` + quote(boot) + ` ]
echo MANUAL_ACTIVE_VERIFIED
`
	_, e := d.expect("active-check", s, "MANUAL_ACTIVE_VERIFIED", 90*time.Second)
	return e
}
func regularFile(p string) bool {
	st, e := os.Stat(p)
	return e == nil && st.Mode().IsRegular()
}
func findADB() string {
	if runtime.GOOS == "darwin" {
		if p := bundledADB(); p != "" {
			return p
		}
	}
	home, _ := os.UserHomeDir()
	var fixed []string
	switch runtime.GOOS {
	case "windows":
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			fixed = append(fixed, filepath.Join(local, "Android", "platform-tools", "adb.exe"))
		}
		fixed = append(fixed,
			filepath.Join(home, "Downloads", "platform-tools", "adb.exe"),
			filepath.Join(home, "Downloads", "platform-tools", "platform-tools", "adb.exe"))
	case "darwin":
		// Homebrew and Android Studio first: a quarantined adb extracted from a
		// ZIP in Downloads is a common first-run failure on macOS.
		fixed = append(fixed,
			"/opt/homebrew/bin/adb",
			"/usr/local/bin/adb",
			filepath.Join(home, "Library", "Android", "sdk", "platform-tools", "adb"))
	}
	for _, p := range fixed {
		if regularFile(p) {
			return p
		}
	}
	for _, n := range []string{"adb.exe", "adb"} {
		if p, e := exec.LookPath(n); e == nil {
			return p
		}
	}
	if runtime.GOOS == "darwin" {
		for _, p := range []string{
			filepath.Join(home, "Downloads", "platform-tools", "adb"),
			filepath.Join(home, "Downloads", "platform-tools", "platform-tools", "adb"),
		} {
			if regularFile(p) {
				return p
			}
		}
	}
	return ""
}
func consoleMain() {
	in := bufio.NewReader(os.Stdin)
	ask := func(q string) string {
		fmt.Print(q)
		l, _ := in.ReadString('\n')
		return strings.Trim(strings.TrimSpace(l), `"`)
	}
	fmt.Println(version)
	fmt.Println("Uniquement AYN Thor .377, Magisk 31.1 deja autorise. Pas de flash, pas de root automatique.")
	adb := findADB()
	if adb == "" {
		adb = ask("Chemin complet vers adb: ")
	}
	if adb == "" {
		return
	}
	home, e := os.UserHomeDir()
	if e != nil {
		fmt.Println(e)
		return
	}
	root, e := localLogRoot()
	if e != nil {
		fmt.Println(e)
		return
	}
	logs, e := newLogSession(root)
	if e != nil {
		fmt.Println(e)
		return
	}
	d := device{adb: adb, logs: logs}
	fmt.Println("Journaux:", logs)
	for {
		fmt.Println("\n1 Diagnostic (stock ou Permanent V4.3)\n2 Installer Manual RC4 (stock, fichiers PC)\n3 Desinstaller Manual (quarantaine)\n4 Restaurer Manual depuis la quarantaine\n5 Activer Manual jusqu'au redemarrage\n0 Quitter")
		choice := ask("Choix: ")
		var err error
		switch choice {
		case "0", "":
			return
		case "1":
			_, err = d.expect("diagnostic-stock", prod()+plan, "STOCK_PLAN_PASS", 90*time.Second)
			if err != nil {
				fmt.Println("Etat stock non confirme. Verification Permanent V4.3:")
				_, err = d.expect("diagnostic-permanent", permanentGate, "PREFLIGHT_PASS=installed", 90*time.Second)
			}
		case "2":
			p := ask("Dossier des 3 artefacts [Downloads/Thor_Manual_ART_cMoPMt]: ")
			if p == "" {
				p = filepath.Join(home, "Downloads", "Thor_Manual_ART_cMoPMt")
			}
			var a [][]byte
			a, err = payload(p)
			if err == nil {
				if ask("Installation Manual en etat stock; saisir INSTALLER: ") != "INSTALLER" {
					continue
				}
				err = d.mutate("install", a)
			}
		case "3", "4":
			act := "uninstall"
			confirm := "DESINSTALLER"
			if choice == "4" {
				act = "restore"
				confirm = "RESTAURER"
			}
			if ask("Saisir "+confirm+" (etat stock requis): ") != confirm {
				continue
			}
			err = d.mutate(act, nil)
		case "5":
			fmt.Println("Activation volontaire: redemarrage du framework, watchdog pouvant redemarrer la Thor en cas d'echec. Ne pas combiner les editions.")
			if ask("Saisir ACTIVER: ") != "ACTIVER" {
				continue
			}
			err = d.activate()
		default:
			continue
		}
		if err != nil {
			fmt.Println("BLOCKED:", err)
			fmt.Println("Ne pas supprimer les verrous ni relancer une transaction interrompue. Journaux:", logs)
		} else {
			fmt.Println("PASS - operation confirmee")
		}
	}
}
