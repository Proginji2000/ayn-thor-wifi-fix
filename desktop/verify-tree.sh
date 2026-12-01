verify(){
    D=$1
    for pair in "$D:755" "$D/bundle:700" "$D/proofs:755"; do
        p=${pair%:*}; mode=${pair##*:}
        [ -d "$p" ] && [ ! -L "$p" ] && [ "$(stat -c '%u:%g:%a' "$p")" = "0:0:$mode" ] || return 1
    done
    [ "$(ls -A "$D" | sort)" = "bundle
enable.sh
proofs
worker.sh" ] || return 1
    [ "$(ls -A "$D/bundle" | sort)" = "input.jar
service-wifi.odex
service-wifi.vdex" ] || return 1
    while read -r h f; do
        [ -f "$D/$f" ] && [ ! -L "$D/$f" ] && [ "$(stat -c '%u:%g:%a:%h' "$D/$f")" = 0:0:600:1 ] || return 1
        H=$(sha256sum < "$D/$f") || return 1
        [ "${H%% *}" = "$h" ] || return 1
    done <<'PINNED_MANIFEST'
87da2139d36299dcc145c2732f078e264f7424742df703daf845e2ab8f9b6c2f worker.sh
1b9c926910ffb6f44764557590dcdad5f8426e19ab3d64b588beacf7dc4ebb46 enable.sh
3a4f3d5df69a2c7ed733c5454599921ab98974d243b4c4448391812a3e468202 bundle/input.jar
5f52a3e8434bc473821d661fcb56cafee666960c42068cb57673176fe8460d41 bundle/service-wifi.odex
cd07ab2a5645cae97b114c5c33b3f60b2f96cfe4ad15d300dddf7c3c89efd67c bundle/service-wifi.vdex
PINNED_MANIFEST
}
