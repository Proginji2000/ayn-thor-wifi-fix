package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const moduleSHA = "166542683ca4814ac547d7315bdb31af2880556846b58c6d1fe0e372b53b4f35"
const moduleCheck = `verify_module(){
 D=$1
 [ -d "$D" ] && [ ! -L "$D" ] || return 1
 case "$(stat -c '%u:%g:%a' "$D")" in 0:0:700|0:0:755) ;; *) return 1;; esac
 [ -d "$D/payload" ] && [ ! -L "$D/payload" ] || return 1
 case "$(stat -c '%u:%g:%a' "$D/payload")" in 0:0:700|0:0:755) ;; *) return 1;; esac
 for pair in \
 module.prop:ebbba6ea30f659eea5030decacb96a2f94b5baf6852b76f3bbb20a91ba21ab50 \
 post-fs-data.sh:81347788608125cb7dc26f82bd1efc21d6b1551107071e9b13535e671188c197 \
 service.sh:e6ff0597b77e32c61c233c580ebc9760d599854e1809f535ba8460d8bcd60ee6 \
 skip_mount:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 \
 payload/service-wifi.jar:3a4f3d5df69a2c7ed733c5454599921ab98974d243b4c4448391812a3e468202 \
 payload/service-wifi.odex:5f52a3e8434bc473821d661fcb56cafee666960c42068cb57673176fe8460d41 \
 payload/service-wifi.vdex:cd07ab2a5645cae97b114c5c33b3f60b2f96cfe4ad15d300dddf7c3c89efd67c; do
    F="$D/${pair%:*}"
    [ -f "$F" ] && [ ! -L "$F" ] || return 1
    case "$(stat -c '%u:%g:%a:%h' "$F")" in 0:0:644:1|0:0:755:1) ;; *) return 1;; esac
    hash_eq "$F" "${pair##*:}" || return 1
 done
 for F in "$D/payload"/* "$D/payload"/.[!.]* "$D/payload"/..?*; do
    absent "$F" && continue
    case "$F" in "$D/payload/service-wifi.jar"|"$D/payload/service-wifi.odex"|"$D/payload/service-wifi.vdex") ;; *) return 1;; esac
 done
}
`
const cleanPlan = `gate
absent "$M" || stop MODULE_ALREADY_PRESENT
absent "$PEND" || stop PENDING_TRANSACTION
if absent "$BASE"; then echo MANUAL=ABSENT; elif verify "$BASE"; then echo MANUAL=VERIFIED; else stop MANUAL_UNKNOWN; fi
if absent "$RET"; then echo RETIRED=ABSENT; elif verify "$RET"; then echo RETIRED=VERIFIED; else stop RETIRED_UNKNOWN; fi
echo CLEAN_STOCK_PASS
`

func readExactModule(path string) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > 32*1024*1024 {
		return nil, fmt.Errorf("invalid module file")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 32*1024*1024+1))
	if e != nil {
		return nil, e
	}
	if sha(b) != moduleSHA {
		return nil, fmt.Errorf("module SHA256 mismatch")
	}
	return b, nil
}
func installPermanentScript(b []byte) (string, error) {
	if sha(b) != moduleSHA {
		return "", fmt.Errorf("invalid module SHA256")
	}
	return renderInstallPermanent(b), nil
}
func renderInstallPermanent(b []byte) string {
	enc := base64.StdEncoding.EncodeToString(b)
	var lines strings.Builder
	for len(enc) > 76 {
		lines.WriteString(enc[:76] + "\n")
		enc = enc[76:]
	}
	lines.WriteString(enc + "\n")
	return prod() + moduleCheck + `gate
absent "$M" && absent "$BASE" && absent "$PEND" || stop CLEAN_REQUIRED
if ! absent "$RET"; then verify "$RET" || stop RETIRED_UNKNOWN; fi
mkdir -m 700 "$LOCK" || stop LOCK
LOCK_ID=$(identity "$LOCK")
[ "$(stat -c '%u:%g:%a' "$LOCK")" = 0:0:700 ] || stop LOCK_MODE
gate
W=$(mktemp -d /data/local/thor-wifi-module.XXXXXX)
[ "$(stat -c '%u:%g:%a' "$W")" = 0:0:700 ] || stop WORKSPACE
set -C
base64 -d > "$W/module.zip" <<'MODULE_EOF'
` + lines.String() + `MODULE_EOF
set +C
hash_eq "$W/module.zip" ` + moduleSHA + ` || stop ZIP_HASH
gate
absent "$M" && absent "$BASE" && absent "$PEND" || stop CLEAN_REQUIRED
printf 'BOOT=%s\nLOCK=%s\nWORKSPACE=%s\n' "$BOOT" "$LOCK_ID" "$W"
sync
magisk --install-module "$W/module.zip" || stop MAGISK_INSTALL
sync
echo MODULE_INSTALL_DISPATCHED
`
}

// Independent read-back of the exact queued module. No reboot is triggered here.
const stagedVerify = `set -eu
stop(){ echo "STOP=$1"; exit 1; }
absent(){ [ ! -e "$1" ] && [ ! -L "$1" ]; }
hash_eq(){ h=$(sha256sum < "$1") || return 1; [ "${h%% *}" = "$2" ]; }
[ "$(id -u)" = 0 ] && [ "$(magisk -V)" = 31100 ] || stop ROOT
[ "$(getprop ro.build.display.id)" = Thor_V1.0.0.377_20260206_165408_user ] || stop FIRMWARE
[ "$(getprop ro.boot.slot_suffix)" = _a ] || stop SLOT
` + moduleCheck + `
M=/data/adb/modules/thor_wifi_v43
U=/data/adb/modules_update/thor_wifi_v43
for P in /data/adb/modules /data/adb/modules_update; do
 [ -d "$P" ] && [ ! -L "$P" ] || stop MODULE_PARENT
 for F in "$P"/* "$P"/.[!.]* "$P"/..?*; do absent "$F" || [ "$F" = "$P/thor_wifi_v43" ] || stop OTHER_MODULE; done
done
verify_module "$U" || stop STAGED_CONTENT
for F in "$U/payload/"*; do [ "$(stat -c '%u:%g:%a:%h' "$F")" = 0:0:644:1 ] || stop PAYLOAD_MODE; done
for F in "$U"/* "$U"/.[!.]* "$U"/..?*; do
 absent "$F" && continue
 case "$F" in "$U/module.prop"|"$U/post-fs-data.sh"|"$U/service.sh"|"$U/skip_mount"|"$U/payload") ;; *) stop EXTRA_STAGED_FILE;; esac
done
[ -d "$M" ] && [ ! -L "$M" ] && [ -f "$M/update" ] && [ ! -L "$M/update" ] || stop UPDATE_MARKER
absent "$M/remove" && absent "$M/disable" || stop MODULE_STATE
hash_eq "$M/module.prop" ebbba6ea30f659eea5030decacb96a2f94b5baf6852b76f3bbb20a91ba21ab50 || stop UPDATE_PROP
echo PERMANENT_STAGED_PASS
`

func removeScript() string {
	return permanentGate + "\n" + moduleCheck + `verify_module "$M" || stop MODULE_CONTENT
[ "$(cat /proc/sys/kernel/random/boot_id)" = "$BOOT" ] || stop BOOT_CHANGED
absent "$M/remove" || stop REMOVE_EXISTS
set -C
: > "$M/remove"
set +C
sync
echo MODULE_REMOVAL_SCHEDULED
`
}
func removalVerify() string {
	return strings.Replace(permanentGate, "for f in pending disable remove;", "for f in pending disable;", 1) + "\n" + moduleCheck + `verify_module "$M" || stop MODULE_CONTENT
[ -f "$M/remove" ] && [ ! -L "$M/remove" ] && [ ! -s "$M/remove" ] || stop REMOVE_MARKER
echo PERMANENT_REMOVAL_PASS
`
}
func (d *device) installPermanent(b []byte) error {
	s, e := installPermanentScript(b)
	if e != nil {
		return e
	}
	out, e := d.expect("permanent-install", s, "MODULE_INSTALL_DISPATCHED", 5*time.Minute)
	if e != nil {
		return e
	}
	boot, lock := "", ""
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "BOOT=") {
			boot = l[5:]
		}
		if strings.HasPrefix(l, "LOCK=") {
			lock = l[5:]
		}
	}
	if !bootRE.MatchString(boot) || !identRE.MatchString(lock) {
		return fmt.Errorf("incomplete install receipt")
	}
	check := `set -eu
[ "$(cat /proc/sys/kernel/random/boot_id)" = ` + quote(boot) + ` ]
[ "$(stat -c '%d:%i' /dev/thor-v35.lock)" = ` + quote(lock) + ` ]
` + stagedVerify
	_, e = d.expect("permanent-staged-check", check, "PERMANENT_STAGED_PASS", 90*time.Second)
	return e
}
func (d *device) removePermanent() error {
	if _, e := d.expect("permanent-remove", removeScript(), "MODULE_REMOVAL_SCHEDULED", 90*time.Second); e != nil {
		return e
	}
	_, e := d.expect("permanent-remove-check", removalVerify(), "PERMANENT_REMOVAL_PASS", 90*time.Second)
	return e
}
