set -eu
MODE=installed
M=/data/adb/modules/thor_wifi_v43
J=/apex/com.android.wifi/javalib/service-wifi.jar
O=/system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.odex
V=/system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.vdex
stop(){ echo "STOP=$1"; exit 1; }
need(){ label=$1; shift; if "$@"; then echo "CHECK=$label"; else stop "$label"; fi; }
absent(){ [ ! -e "$1" ] && [ ! -L "$1" ]; }
emptydir(){
    if absent "$1"; then return 0; fi
    [ -d "$1" ] && [ ! -L "$1" ] || return 1
    for f in "$1"/* "$1"/.[!.]* "$1"/..?*; do absent "$f" || return 1; done
}
module_inventory(){
    [ -d /data/adb/modules ] && [ ! -L /data/adb/modules ] || return 1
    for f in /data/adb/modules/* /data/adb/modules/.[!.]* /data/adb/modules/..?*; do
        if absent "$f"; then continue; fi
        [ "$MODE" = installed ] && [ "$f" = "$M" ] || return 1
    done
    emptydir /data/adb/modules_update
}
hash_eq(){ h=$(sha256sum < "$1") || return 1; [ "${h%% *}" = "$2" ]; }
count(){ awk -v p="$2" '$5==p{n++}END{print n+0}' "/proc/$1/mountinfo"; }
need ROOT test "$(id -u)" = 0
need MAGISK test "$(magisk -V)" = 31100
need FIRMWARE test "$(getprop ro.build.display.id)" = Thor_V1.0.0.377_20260206_165408_user
need PRODUCT test "$(getprop ro.product.device)" = kalama
need API test "$(getprop ro.build.version.sdk)" = 33
need SLOT test "$(getprop ro.boot.slot_suffix)" = _a
need BOOT_STATE test "$(getprop ro.boot.verifiedbootstate)" = orange
need SELINUX_TESTED_STATE test "$(getenforce)" = Permissive
need BOOT_COMPLETE test "$(getprop sys.boot_completed)" = 1
BOOT=$(cat /proc/sys/kernel/random/boot_id)
PID=$(pidof system_server)
case "$PID" in ''|*[!0-9]*) stop PID;; esac
[ -n "$BOOT" ] || stop BOOT_ID
need PCI_VENDOR test "$(cat /sys/bus/pci/devices/0000:01:00.0/vendor)" = 0x17cb
need PCI_DEVICE test "$(cat /sys/bus/pci/devices/0000:01:00.0/device)" = 0x1107
need PCI_AUTO test "$(cat /sys/bus/pci/devices/0000:01:00.0/power/control)" = auto
need WIFI test "$(timeout 5 service check wifi)" = 'Service wifi: found'
need MODULE_INVENTORY module_inventory
need GLOBAL_POST_FS_DATA emptydir /data/adb/post-fs-data.d
need GLOBAL_SERVICE emptydir /data/adb/service.d
for f in /dev/thor-v35.lock /dev/thor-wifi-v30.lock /dev/thor-manual-install.lock /dev/thor-manual-uninstall.lock; do absent "$f" || stop LEGACY_LOCK; done
echo CHECK=LEGACY_LOCKS
if [ "$MODE" = stock ]; then
    need MODULE_ABSENT absent "$M"
    JH=69884bb5f83314f50a5b3fd41bf5119f07969c5a7c48c97b78dde9757f811b90
    OH=7971686d28f65667babd88fde342b53042329d3ebff2b93f29f8852ef31522bc
    VH=ac1f5485bd33fffb69f7c32bfae7c82ef3eccc0f117c0ad1cdc7a2140eeccba5
    N=0
else
    need MODULE_DIR test -d "$M"
    need MODULE_NOT_LINK test ! -L "$M"
    case "$(stat -c '%u:%g:%a' "$M")" in 0:0:700|0:0:755) ;; *) stop MODULE_OWNER;; esac
    echo CHECK=MODULE_OWNER
    for f in pending disable remove; do absent "$M/$f" || stop MODULE_STATE; done
    [ -f "$M/last-good" ] && [ ! -L "$M/last-good" ] || stop LAST_GOOD_FILE
    need LAST_GOOD test "$(cat "$M/last-good")" = "$BOOT"
    JH=3a4f3d5df69a2c7ed733c5454599921ab98974d243b4c4448391812a3e468202
    OH=5f52a3e8434bc473821d661fcb56cafee666960c42068cb57673176fe8460d41
    VH=cd07ab2a5645cae97b114c5c33b3f60b2f96cfe4ad15d300dddf7c3c89efd67c
    N=1
fi
for p in 1 "$PID"; do
    for t in "$J" "$O" "$V"; do
        case "$t" in "$J") h=$JH; ext=jar;; "$O") h=$OH; ext=odex;; "$V") h=$VH; ext=vdex;; esac
        hash_eq "/proc/$p/root$t" "$h" || stop TUPLE_HASH
        [ "$(count "$p" "$t")" = "$N" ] || stop MOUNT_COUNT
        if [ "$MODE" = installed ]; then
            F="$M/payload/service-wifi.$ext"
            [ -f "$F" ] && [ ! -L "$F" ] || stop PAYLOAD_FILE
            [ "$(stat -c '%d:%i' "$F")" = "$(stat -c '%d:%i' "/proc/$p/root$t")" ] || stop MOUNT_IDENTITY
        fi
    done
done
echo CHECK=EXACT_TUPLE_AND_MOUNTS
need SAME_BOOT test "$(cat /proc/sys/kernel/random/boot_id)" = "$BOOT"
need SAME_PID test "$(pidof system_server)" = "$PID"
need FINAL_MODULE_INVENTORY module_inventory
printf 'PREFLIGHT_PASS=%s\n' "$MODE"
