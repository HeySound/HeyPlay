#!/bin/sh
# Exercise the real fnOS start hook in a disposable Linux container with a
# heyplay account. No receiver, network access, sound device or clock is needed.
set -eu
[ "$(id -u)" = 0 ] && [ "$(id -u heyplay)" -gt 0 ]
hook=$(cd "$(dirname "$0")/../packaging/receiver/cmd" && pwd)/main
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
chmod 755 "$work"
export TRIM_USERNAME=heyplay TRIM_APPDEST="$work/app" TRIM_PKGVAR="$work/var" TRIM_PKGTMP="$work/tmp"
unset TRIM_TEMP_LOGFILE
mkdir -p "$work/app/runtime/bin" "$work/tmp" "$work/var/airplay2" "$work/var/miplay"
prepare() {
    # The absence of a main executable stops the hook after privilege drop.
    if sh "$hook" start >"$work/result" 2>&1; then exit 1; fi
    grep -q '缺少 HeyPlay 主程序' "$work/result" || { cat "$work/result"; exit 1; }
}
check_owner() { [ "$(stat -c %U "$1")" = "$2" ] || { echo "unexpected owner: $1"; exit 1; }; }
cd "$work"
umask 077
printf '%s\n' '{"Automatic":true,"Enabled":true,"DLNA":true}' >var/receiver.json
cp var/receiver.json original
touch tmp/heyplay.lock var/airplay2/shairport-sync.conf var/miplay/miplay-identity.json
touch var/miplay/unrelated var/unrelated
chmod 700 var/airplay2 var/miplay
prepare
prepare
cmp original var/receiver.json
[ "$(stat -c %a var/receiver.json)" = 600 ]
for path in var/receiver.json var/miplay var/miplay/miplay-identity.json var/airplay2 var/airplay2/shairport-sync.conf tmp/heyplay.lock; do
    check_owner "$path" heyplay
done
check_owner var/unrelated root
check_owner var/miplay/unrelated root

# Never take ownership through links or process arbitrary application data.
mv var/receiver.json var/saved
ln -s ../original var/receiver.json
mkdir other
touch other/miplay-identity.json
mv var/miplay var/saved-mi
ln -s ../other var/miplay
ln original var/airplay2/test
mv -f var/airplay2/test var/airplay2/shairport-sync.conf
prepare
check_owner original root
check_owner other root
check_owner other/miplay-identity.json root
unlink var/receiver.json
truncate -s 8193 var/receiver.json
prepare
check_owner var/receiver.json root
unlink var/receiver.json
mkfifo var/receiver.json
prepare
check_owner var/receiver.json root
echo 'Upgrade permissions OK'
