#!/usr/bin/env bash
# Local, unsigned Intel debug package. Never includes the caller's project tree.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
if [[ $# != 2 || ! -f "$1" || ! -d "$2" ]]; then
    echo "Usage: $0 <linux-amd64-heyplay> <runtime-directory>" >&2
    exit 2
fi
binary="$1"
runtime="$2"
python3 "$here/verify.py" --inputs "$binary" "$runtime"
mkdir -p "$root/build" "$root/dist"
stage="$(mktemp -d "$root/build/heyplay.x86.XXXXXX")"
trap 'rm -rf "$stage"' EXIT
export COPYFILE_DISABLE=1
(cd "$stage" && fnpack create heyplay >/dev/null)
pkg="$stage/heyplay"
find "$pkg" -type f -name .DS_Store -delete
cp "$here/manifest" "$pkg/manifest"
cp "$here"/config/{privilege,resource} "$pkg/config/"
cp "$here/cmd/main" "$pkg/cmd/main"
chmod 755 "$pkg"/cmd/*
cp "$here/app/ui/config" "$pkg/app/ui/config"
if [[ -f "$here/icons/ICON.PNG" || -f "$here/icons/ICON_256.PNG" ]]; then
    cp "$here/icons/ICON.PNG" "$pkg/ICON.PNG"
    cp "$here/icons/ICON_256.PNG" "$pkg/ICON_256.PNG"
    cp "$pkg/ICON.PNG" "$pkg/app/ui/images/icon_64.png"
    cp "$pkg/ICON_256.PNG" "$pkg/app/ui/images/icon_256.png"
fi
cp "$binary" "$pkg/app/heyplay"
chmod 755 "$pkg/app/heyplay"
cp -R "$runtime" "$pkg/app/runtime"
cp "$here/LICENSE.ios27" "$pkg/app/LICENSE.ios27"
cp "$root/lab/miair/COPYING" "$pkg/app/COPYING"
validator="${FNOS_VALIDATOR:-$HOME/.codex/skills/fnos-developer/scripts/validate_fnos_project.py}"
if [[ -f "$validator" ]]; then python3 "$validator" "$pkg"; fi
(cd "$pkg" && fnpack build --nosign)
files=("$pkg"/*.fpk)
[[ ${#files[@]} == 1 && -f "${files[0]}" ]]
python3 "$here/verify.py" "${files[0]}"
out="$root/dist/heyplay-0.4.0-x86-debug.fpk"
mv "${files[0]}" "$out"
shasum -a 256 "$out"
