#!/system/bin/sh
set -eu
umask 077
TAG=THOR_MANUAL_PILOT
LOCK=/dev/thor-v35.lock
ID=${2:-}
case "$ID" in *[!a-f0-9-]*|'') exit 1;; esac
[ "${#ID}" = 36 ] || exit 1
[ "$(cat /proc/sys/kernel/random/boot_id)" = "$ID" ] || exit 1
BASE=/data/local/thor-wifi-manual
SRC=$BASE/bundle
E=$BASE/proofs/$ID
report(){ printf '%s %s\n' "$(date '+%F %T')" "$*" >&9 || true; log -t "$TAG" "$*" || true; }
[ "$(id -u)" = 0 ] || exit 1
if [ "${1:-}" = launch ]; then
    command -v nohup >/dev/null; command -v setsid >/dev/null
    nohup setsid /system/bin/sh "$0" worker "$ID" </dev/null >/dev/null 2>&1 &
    log -t "$TAG" "WORKER_LAUNCHED PID=$!" || true
    exit 0
fi
if [ "${1:-}" = watchdog ]; then
    # Open an independent append handle: Android drops inherited FD9.
    [ "$(stat -c '%u:%a' "$E")" = 0:755 ] || exit 1
    [ -f "$E/proof.log" ] && [ ! -L "$E/proof.log" ] || exit 1
    [ "$(stat -c '%u:%a' "$E/proof.log")" = 0:644 ] || exit 1
    exec 9>>"$E/proof.log"
    report WATCHDOG_CHILD_LOG_OPEN_PASS
    printf '%s\n' "$$" > "$LOCK/watchdog-ready"
    sleep 1200
    [ -f "$LOCK/armed" ] || exit 0
    report WATCHDOG_REBOOT_REQUESTED
    sync
    /system/bin/reboot
    exit 0
fi
[ "${1:-}" = worker ] || exit 1
J=/apex/com.android.wifi/javalib/service-wifi.jar
O=/system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.odex
V=/system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.vdex
J0=69884bb5f83314f50a5b3fd41bf5119f07969c5a7c48c97b78dde9757f811b90
O0=7971686d28f65667babd88fde342b53042329d3ebff2b93f29f8852ef31522bc
V0=ac1f5485bd33fffb69f7c32bfae7c82ef3eccc0f117c0ad1cdc7a2140eeccba5
J1=3a4f3d5df69a2c7ed733c5454599921ab98974d243b4c4448391812a3e468202
O1=5f52a3e8434bc473821d661fcb56cafee666960c42068cb57673176fe8460d41
V1=cd07ab2a5645cae97b114c5c33b3f60b2f96cfe4ad15d300dddf7c3c89efd67c
PCI=/sys/bus/pci/devices/0000:01:00.0
ARMED=0
SUCCESS=0
STEP=PRECHECK
mkdir "$E"
exec 9>>"$E/proof.log"
chmod 644 "$E/proof.log"; chmod 755 "$E"
cleanup(){ rc=$?; trap - EXIT; set +e; report "EXIT_RC=$rc STEP=$STEP"; if [ "$ARMED" = 1 ]; then report ROLLBACK_REBOOT_REQUESTED; sync; /system/bin/reboot; elif [ "$SUCCESS" = 1 ]; then report ACTIVE_UNTIL_REBOOT; else report NO_MOUNT_ATTEMPTED; fi; exit "$rc"; }
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
fail(){ report "STOP_$*"; exit 1; }
# Compare the first field from stdin mode; never depend on filename separators.
check(){ expected=$2; h=$(sha256sum < "$1") || return 1; set -- $h; [ "$#" -ge 1 ] && [ "$1" = "$expected" ]; }
check_view(){ prefix=$1; check "$prefix$J" "$2" && check "$prefix$O" "$3" && check "$prefix$V" "$4"; }
report START
[ "$(getprop ro.build.display.id)" = Thor_V1.0.0.377_20260206_165408_user ] || fail FIRMWARE
[ "$(getprop ro.product.device)" = kalama ] && [ "$(getprop ro.build.version.sdk)" = 33 ] || fail PLATFORM
[ "$(getprop ro.boot.slot_suffix)" = _a ] && [ "$(getprop sys.boot_completed)" = 1 ] || fail BOOT
[ "$(cat "$PCI/power/control")" = auto ] || fail PCI
[ ! -e /dev/thor-wifi-v30.lock ] || fail HISTORICAL_LOCK_PRESENT
[ "$(stat -c '%u:%a' "$LOCK")" = 0:700 ] || fail LOCK
command -v timeout >/dev/null; command -v nohup >/dev/null; command -v setsid >/dev/null
[ -x /system/bin/reboot ] || fail REBOOT
BOOT=$(cat /proc/sys/kernel/random/boot_id)
OLD=$(pidof system_server); Z=$(pidof zygote64)
case "$OLD:$Z" in *[!0-9:]*) fail PID;; esac
[ -n "$OLD" ] && [ -n "$Z" ] || fail PID
for p in 1 "$Z" "$OLD"; do
    check_view "/proc/$p/root" "$J0" "$O0" "$V0" || fail STOCK_TUPLE
    for t in "$J" "$O" "$V"; do
        [ "$(awk -v p="$t" '$5==p{n++}END{print n+0}' "/proc/$p/mountinfo")" = 0 ] || fail EXISTING_MOUNT
    done
done
report STOCK_PRECHECK_PASS
D=$(mktemp -d /data/local/tmp/thor-live-root.XXXXXX)
cp "$SRC/input.jar" "$D/service-wifi.jar"
cp "$SRC/service-wifi.odex" "$D/service-wifi.odex"
cp "$SRC/service-wifi.vdex" "$D/service-wifi.vdex"
chown 0:0 "$D" "$D/"*
chmod 700 "$D"; chmod 644 "$D/"*
check "$D/service-wifi.jar" "$J1" && check "$D/service-wifi.odex" "$O1" && check "$D/service-wifi.vdex" "$V1" || fail STAGING_HASH
report ROOT_STAGING_PASS
STEP=WATCHDOG_AND_MOUNT
nohup setsid /system/bin/sh "$0" watchdog "$ID" </dev/null >"$LOCK/watchdog-launch.log" 2>&1 &
WD=$!
for i in 1 2 3 4 5; do [ -f "$LOCK/watchdog-ready" ] && break; sleep 1; done
[ -s "$LOCK/watchdog-ready" ] || { report "WATCHDOG_STDERR=$(head -c 512 "$LOCK/watchdog-launch.log" | tr '\n' ' ')"; fail WATCHDOG_NOT_READY; }
WD_PID=$(cat "$LOCK/watchdog-ready")
case "$WD_PID" in ''|*[!0-9]*) fail WATCHDOG_PID;; esac
kill -0 "$WD_PID" || fail WATCHDOG_NOT_RUNNING
ARMED=1
touch "$LOCK/armed"
kill -0 "$WD_PID" || fail WATCHDOG_NOT_RUNNING_AFTER_ARM
ARM_UPTIME=$(cut -d " " -f1 /proc/uptime)
report WATCHDOG_ARMED_1200S
mount --bind "$D/service-wifi.jar" "$J"
mount --bind "$D/service-wifi.odex" "$O"
mount --bind "$D/service-wifi.vdex" "$V"
for p in 1 "$Z" "$OLD"; do check_view "/proc/$p/root" "$J1" "$O1" "$V1" || fail NAMESPACE; done
report BUNDLE_MOUNT_PASS
STEP=FRAMEWORK_RESTART
report FRAMEWORK_RESTART_REQUESTED
setprop ctl.restart zygote
NEW=; LAST=; STABLE=0; READY=0
for i in $(seq 1 60); do
    NEW=$(pidof system_server || true); WIFI=$(timeout 2 service check wifi 2>&1 || true)
    if [ -n "$NEW" ] && [ "$NEW" != "$OLD" ] && [ "$WIFI" = 'Service wifi: found' ]; then
        if [ "$NEW" = "$LAST" ]; then STABLE=$((STABLE+1)); else LAST=$NEW; STABLE=1; fi
        if [ "$STABLE" -ge 11 ]; then READY=1; break; fi
    else STABLE=0; LAST=; fi
    sleep 1
done
[ "$READY" = 1 ] || fail FRAMEWORK_NOT_READY
stable(){ kill -0 "$WD_PID" 2>/dev/null && [ "$(pidof system_server)" = "$NEW" ] && [ "$(cat /proc/sys/kernel/random/boot_id)" = "$BOOT" ] && [ "$(cat "$PCI/power/control")" = auto ] && [ "$(timeout 5 service check wifi)" = 'Service wifi: found' ]; }
stable || fail FRAMEWORK_STATE
check_view "/proc/$NEW/root" "$J1" "$O1" "$V1" || fail FRAMEWORK_TUPLE
report FRAMEWORK_STABILITY_PASS
STEP=ART_MAPPING
prove_mapping(){
    label=$1; target=$2; file=$3; executable=$4
    inode=$(stat -c '%i' "$file")
    [ "$(stat -c '%d:%i' "$file")" = "$(stat -c '%d:%i' "/proc/$NEW/root$target")" ] || return 1
    dev=$(awk -v p="$target" '$5==p{d=$3;n++}END{if(n==1)print d;else exit 1}' "/proc/$NEW/mountinfo") || return 1
    hexdev=$(printf '%x:%x' "${dev%:*}" "${dev#*:}")
    count=$(awk -v inode="$inode" -v dev="$hexdev" -v executable="$executable" '
      function norm(s,a){split(s,a,":");sub(/^0+/,"",a[1]);sub(/^0+/,"",a[2]);return a[1]":"a[2]}
      $5==inode && norm($4)==norm(dev){if(executable==0||substr($2,3,1)=="x")n++}END{print n+0}' "/proc/$NEW/maps")
    [ "$count" -gt 0 ] || return 1
    report "${label}_MAPPING_PASS COUNT=$count"
}
prove_mapping ODEX "$O" "$D/service-wifi.odex" 1 || fail ODEX_MAPPING
prove_mapping VDEX "$V" "$D/service-wifi.vdex" 0 || fail VDEX_MAPPING
report ART_MAPPING_PASS
STEP=STARTUP_SETTLE
report STARTUP_SETTLE_BEGIN_45S
for tick in $(seq 1 9); do
    sleep 5
    stable || fail STARTUP_STATE_CHANGED
done
rc=0; timeout -k 2 10 dumpsys wifiscanner >"$D/scanner-warmup.log" 2>&1 || rc=$?
report "STARTUP_SCANNER_RC=$rc"
[ "$rc" = 0 ] && [ -s "$D/scanner-warmup.log" ] && ! grep -Eiq '^[[:space:]]*(Can.t find service|Permission Denial|DUMP TIMEOUT|Error dumping service)' "$D/scanner-warmup.log" || fail STARTUP_SCANNER
stable || fail STARTUP_STATE_CHANGED
report STARTUP_SETTLE_PASS
STEP=SCANS
PASS_COUNT=0; FAIL_COUNT=0; IP_PASS=0
for i in 1; do
    stable || fail STATE_CHANGED
    start=$(cut -d ' ' -f1 /proc/uptime)
    req=0; timeout 10 cmd wifi start-scan >"$D/request-$i.log" 2>&1 || req=$?
    report "REQUEST_$i RC=$req"
    pass=0
    while :; do
        sleep 3
        sample=$(cut -d ' ' -f1 /proc/uptime)
        rc=0; timeout 5 cmd wifi list-scan-results >"$D/results-$i.log" 2>&1 || rc=$?
        now=$(cut -d ' ' -f1 /proc/uptime)
        window=$(awk -v a="$sample" -v b="$start" 'BEGIN{printf "%.3f",a-b}')
        elapsed=$(awk -v a="$now" -v b="$start" 'BEGIN{printf "%.3f",a-b}')
        metrics=$(awk -v elapsed="$window" '
          tolower($1)=="bssid" && tolower($4)=="age(sec)" {header=1;next}
          $1 ~ /^[[:xdigit:]]{2}(:[[:xdigit:]]{2}){5}$/ {total++;age=$4;sub(/,/,".",age);if(age~/^[0-9]+([.][0-9]+)?$/){numeric++;if(age+0<=elapsed-0.5)fresh++}}
          END{if(!header)fresh=0;printf "%d %d %d\n",total,numeric,fresh}' "$D/results-$i.log")
        set -- $metrics
        report "POLL_$i ELAPSED=$elapsed RC=$rc TOTAL=$1 NUMERIC=$2 NEW=$3"
        if [ "$req" = 0 ] && [ "$rc" = 0 ] && [ "$3" -gt 0 ]; then pass=1; break; fi
        if awk -v t="$elapsed" 'BEGIN{exit !(t>=30)}'; then break; fi
    done
    rc=0; timeout -k 2 10 dumpsys wifiscanner >"$D/scanner-$i.log" 2>&1 || rc=$?
    report "SCANNER_HEALTH_$i RC=$rc"
    [ "$rc" = 0 ] && [ -s "$D/scanner-$i.log" ] && ! grep -Eiq '^[[:space:]]*(Can.t find service|Permission Denial|DUMP TIMEOUT|Error dumping service)' "$D/scanner-$i.log" || fail SCANNER
    stable || fail STATE_CHANGED
    if [ "$pass" = 1 ]; then PASS_COUNT=$((PASS_COUNT+1)); report "CYCLE_$i PASS"; else FAIL_COUNT=$((FAIL_COUNT+1)); report "CYCLE_$i FAIL"; fi
    # Optional interface-bound IP reachability, not an HTTPS/Internet validation.
    if [ "$i" = 1 ] || [ "$i" = 8 ]; then
        if [ "$(cat /sys/class/net/wlan0/carrier 2>/dev/null || true)" = 1 ] && timeout 6 ping -I wlan0 -c 1 -W 2 1.1.1.1 >/dev/null 2>&1; then IP_PASS=$((IP_PASS+1)); report "WIFI_IP_PROBE_$i PASS"; else report "WIFI_IP_PROBE_$i UNCONFIRMED"; fi
    fi
    sync
     :
done
stable || fail FINAL_STATE
check_view "/proc/$NEW/root" "$J1" "$O1" "$V1" || fail FINAL_TUPLE
prove_mapping ODEX "$O" "$D/service-wifi.odex" 1 || fail FINAL_ODEX
prove_mapping VDEX "$V" "$D/service-wifi.vdex" 0 || fail FINAL_VDEX
[ "$PASS_COUNT" = 1 ] && [ "$FAIL_COUNT" = 0 ] || fail READINESS_SCAN
stable || fail FINAL_STATE
check_view "/proc/$NEW/root" "$J1" "$O1" "$V1" || fail FINAL_TUPLE
# Do not disarm close to the expiry deadline.
NOW=$(cut -d ' ' -f1 /proc/uptime)
awk -v a="$ARM_UPTIME" -v b="$NOW" 'BEGIN{exit !(b>=a && b-a<900)}' || fail WATCHDOG_DEADLINE
report READINESS_SCAN_PASS
sync
rm "$LOCK/armed"
[ ! -e "$LOCK/armed" ] || fail WATCHDOG_DISARM
ARMED=0
SUCCESS=1
STEP=ACTIVE
report WATCHDOG_DISARMED
report WIFI_FIX_ACTIVE
sync
exit 0
