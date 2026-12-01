M=/data/adb/modules/thor_wifi_v43
[ "$(id -u)" = 0 ] && [ "$(magisk -V)" = 31100 ] || stop ROOT
[ "$(getprop ro.build.display.id)" = Thor_V1.0.0.377_20260206_165408_user ] || stop FIRMWARE
[ "$(getprop ro.product.device)" = kalama ] && [ "$(getprop ro.build.version.sdk)" = 33 ] && [ "$(getprop ro.boot.slot_suffix)" = _a ] || stop DEVICE
[ "$(getprop ro.boot.verifiedbootstate)" = orange ] && [ "$(getenforce)" = Permissive ] || stop SECURITY_STATE
BOOT=$(cat /proc/sys/kernel/random/boot_id); PID=$(pidof system_server); Z=$(pidof zygote64)
for p in "$PID" "$Z"; do case "$p" in ''|*[!0-9]*) stop PID;; esac; done
emptydir(){
    absent "$1" && return 0
    [ -d "$1" ] && [ ! -L "$1" ] || return 1
    for f in "$1"/* "$1"/.[!.]* "$1"/..?*; do absent "$f" || return 1; done
}
gate(){
    awk '$5=="/dev" && $0 ~ / - tmpfs / {ok=1} END{exit !ok}' /proc/$$/mountinfo || stop DEV_NOT_TMPFS
    [ "$(getprop sys.boot_completed)" = 1 ] && [ "$(cat /proc/sys/kernel/random/boot_id)" = "$BOOT" ] && [ "$(pidof system_server)" = "$PID" ] && [ "$(pidof zygote64)" = "$Z" ] || stop BOOT_CHANGED
    [ -d /data/adb/modules ] && [ ! -L /data/adb/modules ] || stop MODULE_PARENT
    for f in /data/adb/modules/* /data/adb/modules/.[!.]* /data/adb/modules/..?*; do
        absent "$f" || [ "$f" = "$M" ] || stop OTHER_MODULE
    done
    if ! absent "$M"; then
        [ -d "$M" ] && [ ! -L "$M" ] && [ -f "$M/disable" ] && [ ! -L "$M/disable" ] || stop V43_NOT_DISABLED
        absent "$M/pending" && absent "$M/remove" || stop V43_STATE
        [ -f "$M/last-good" ] && [ ! -L "$M/last-good" ] && [ "$(cat "$M/last-good")" != "$BOOT" ] || stop V43_BOOT
    fi
    for f in /data/adb/modules_update /data/adb/post-fs-data.d /data/adb/service.d; do emptydir "$f" || stop GLOBAL_MODULE_STATE; done
    [ "$(cat /sys/bus/pci/devices/0000:01:00.0/vendor)" = 0x17cb ] && [ "$(cat /sys/bus/pci/devices/0000:01:00.0/device)" = 0x1107 ] && [ "$(cat /sys/bus/pci/devices/0000:01:00.0/power/control)" = auto ] || stop PCI
    [ "$(timeout 5 service check wifi)" = 'Service wifi: found' ] || stop WIFI
    for p in 1 "$Z" "$PID"; do
        for pair in \
          /apex/com.android.wifi/javalib/service-wifi.jar:69884bb5f83314f50a5b3fd41bf5119f07969c5a7c48c97b78dde9757f811b90 \
          /system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.odex:7971686d28f65667babd88fde342b53042329d3ebff2b93f29f8852ef31522bc \
          /system/framework/oat/arm64/apex@com.android.wifi@javalib@service-wifi.jar@classes.vdex:ac1f5485bd33fffb69f7c32bfae7c82ef3eccc0f117c0ad1cdc7a2140eeccba5; do
            t=${pair%:*}; h=${pair##*:}
            hash_eq "/proc/$p/root$t" "$h" || stop STOCK_HASH
            [ "$(awk -v t="$t" '$5==t{n++}END{print n+0}' "/proc/$p/mountinfo")" = 0 ] || stop STOCK_MOUNT
        done
        for f in thor-wifi-v30.lock thor-manual-install.lock thor-manual-uninstall.lock; do absent "/proc/$p/root/dev/$f" || stop OTHER_LOCK; done
        [ "$(stat -c '%d:%i' /dev)" = "$(stat -c '%d:%i' "/proc/$p/root/dev")" ] || stop DEV_IDENTITY
        if [ -n "${LOCK_ID:-}" ]; then [ "$(stat -c '%d:%i' "/proc/$p/root$LOCK")" = "$LOCK_ID" ] || stop LOCK_IDENTITY; else absent "/proc/$p/root$LOCK" || stop ACTIVE_LOCK; fi
    done
    for f in thor-wifi-v30.lock thor-manual-install.lock thor-manual-uninstall.lock; do absent "/dev/$f" || stop OTHER_LOCK; done
}
