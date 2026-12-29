#!/usr/bin/env bash
# Assemble a community package in a clean directory. Signing is opt-in for local builds.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
if [[ $# != 2 || ! -f "$1" || ! -d "$2" ]]; then
    echo "Usage: $0 <linux-heyplay> <runtime-directory>" >&2
    exit 2
fi
binary="$1"
runtime="$2"
arch="${HEYPLAY_ARCH:-amd64}"
case "$arch" in
    amd64) platform=x86 ;;
    arm64) platform=arm ;;
    *) echo "HEYPLAY_ARCH must be amd64 or arm64" >&2; exit 2 ;;
esac
version="$(sed -n 's/^version=//p' "$here/manifest")"
python3 "$here/verify.py" --arch "$arch" --inputs "$binary" "$runtime"
mkdir -p "$root/build" "$root/dist"
stage="$(mktemp -d "$root/build/heyplay.$platform.XXXXXX")"
trap 'rm -rf "$stage"' EXIT
export COPYFILE_DISABLE=1
(cd "$stage" && fnpack create heyplay >/dev/null)
pkg="$stage/heyplay"
find "$pkg" -type f -name .DS_Store -delete
sed "s/^platform=x86$/platform=$platform/" "$here/manifest" > "$pkg/manifest"
cp "$here"/config/{privilege,resource} "$pkg/config/"
cp "$here/cmd/main" "$pkg/cmd/main"
chmod 755 "$pkg"/cmd/*
chmod 644 "$pkg"/config/resource
cp "$here/app/ui/config" "$pkg/app/ui/config"
cp "$here/icons/ICON.PNG" "$pkg/ICON.PNG"
cp "$here/icons/ICON_256.PNG" "$pkg/ICON_256.PNG"
cp "$pkg/ICON.PNG" "$pkg/app/ui/images/icon_64.png"
cp "$pkg/ICON_256.PNG" "$pkg/app/ui/images/icon_256.png"
cp "$binary" "$pkg/app/heyplay"
chmod 755 "$pkg/app/heyplay"
cp -R "$runtime" "$pkg/app/runtime"
cp "$here"/LICENSE.{ios27,material} "$pkg/app/"
cp "$root/lab/miair/COPYING" "$pkg/app/COPYING"
validator="${FNOS_VALIDATOR:-$HOME/.codex/skills/fnos-developer/scripts/validate_fnos_project.py}"
if [[ -f "$validator" ]]; then
    # fnOS flags any root lifecycle as ineligible for the app store. Only
    # the local community target can use the reviewed clock preparation hook.
    python3 - "$validator" "$pkg" <<'PYVALIDATE'
import json, subprocess, sys
result = subprocess.run([sys.executable, *sys.argv[1:], "--json"], stdout=subprocess.PIPE, text=True)
issues = json.loads(result.stdout)["issues"]
for issue in issues:
    print(issue["severity"], issue["code"], issue["message"])
blocked = [i["code"] for i in issues if i["severity"] in ("blocker", "high")]
if blocked == ["privilege.root"] and result.returncode == 1:
    print("Local builds only. Not eligible for fnOS store submission.")
elif blocked or result.returncode:
    raise SystemExit("Validation failed")
PYVALIDATE
fi
if [[ -n "${HEYPLAY_PROJECT_OUT:-}" ]]; then
    [[ ! -e "$HEYPLAY_PROJECT_OUT" && ! -L "$HEYPLAY_PROJECT_OUT" ]] || exit 2
    cp -R "$pkg" "$HEYPLAY_PROJECT_OUT"
fi
case "${HEYPLAY_BUILD:-debug}" in
    debug)  (cd "$pkg" && fnpack build --nosign); suffix=-debug ;;
    signed) (cd "$pkg" && fnpack build); suffix= ;;
    *) echo "HEYPLAY_BUILD must be debug or signed" >&2; exit 2 ;;
esac
files=("$pkg"/*.fpk)
[[ ${#files[@]} == 1 && -f "${files[0]}" ]]
verify=(--arch "$arch" "${files[0]}" --compare "$binary" "$runtime")
if [[ -z "$suffix" ]]; then verify+=(--signed); fi
python3 "$here/verify.py" "${verify[@]}"
out="$root/dist/heyplay-$version-$platform${suffix}.fpk"
mv "${files[0]}" "$out"
shasum -a 256 "$out"
