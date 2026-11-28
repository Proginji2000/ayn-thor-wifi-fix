#!/system/bin/sh
set -eu
umask 077
BASE=/data/local/thor-wifi-manual
LOCK=/dev/thor-v35.lock
TAG=THOR_MANUAL_ENABLE
report(){ log -t "$TAG" "$*" || :; }
trap 'report "EXIT_RC=$?"' EXIT
[ "$(id -u)" = 0 ]
[ "$(getprop ro.build.display.id)" = Thor_V1.0.0.377_20260206_165408_user ]
[ "$(getprop ro.product.device)" = kalama ]
[ "$(getprop ro.build.version.sdk)" = 33 ]
[ "$(getprop ro.boot.slot_suffix)" = _a ]
[ "$(getprop sys.boot_completed)" = 1 ]
[ "$(cat /sys/bus/pci/devices/0000:01:00.0/power/control)" = auto ]
[ "$(stat -c '%u:%a' "$BASE")" = 0:755 ] && [ ! -L "$BASE" ]
[ "$(stat -c '%u:%a' "$BASE/bundle")" = 0:700 ] && [ ! -L "$BASE/bundle" ]
[ "$(stat -c '%u:%a' "$BASE/proofs")" = 0:755 ] && [ ! -L "$BASE/proofs" ]
check(){ [ -f "$1" ] && [ ! -L "$1" ] && [ "$(sha256sum < "$1" | cut -c1-64)" = "$2" ]; }
check "$BASE/worker.sh" 87da2139d36299dcc145c2732f078e264f7424742df703daf845e2ab8f9b6c2f
check "$BASE/bundle/input.jar" 3a4f3d5df69a2c7ed733c5454599921ab98974d243b4c4448391812a3e468202
check "$BASE/bundle/service-wifi.odex" 5f52a3e8434bc473821d661fcb56cafee666960c42068cb57673176fe8460d41
check "$BASE/bundle/service-wifi.vdex" cd07ab2a5645cae97b114c5c33b3f60b2f96cfe4ad15d300dddf7c3c89efd67c
ID=$(cat /proc/sys/kernel/random/boot_id)
case "$ID" in *[!a-f0-9-]*|'') exit 1;; esac
[ "${#ID}" = 36 ]
[ ! -e "$BASE/proofs/$ID" ] || { report STOP_ALREADY_ATTEMPTED_THIS_BOOT; exit 1; }
[ ! -e /dev/thor-wifi-v30.lock ]
[ ! -e "$LOCK" ] && [ ! -L "$LOCK" ] || { report STOP_ALREADY_ACTIVE_OR_ATTEMPTED; exit 1; }
awk '$5=="/dev" && $0 ~ / - tmpfs / {ok=1} END{exit !ok}' /proc/$$/mountinfo
mkdir -m 700 "$LOCK"
[ "$(stat -c '%u:%a' "$LOCK")" = 0:700 ]
cp "$BASE/worker.sh" "$LOCK/worker.sh"
chmod 600 "$LOCK/worker.sh"
check "$LOCK/worker.sh" 87da2139d36299dcc145c2732f078e264f7424742df703daf845e2ab8f9b6c2f
/system/bin/sh -n "$LOCK/worker.sh"
/system/bin/sh "$LOCK/worker.sh" launch "$ID"
report DISPATCH_PASS
