#!/usr/bin/env bash
# Create a fresh staging area so an old binary, credential or Finder file
# can never be pulled in from the working tree.
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
case "${1:-}" in
    x86) arch=amd64 ;;
    arm) arch=arm64 ;;
    *) echo 'Usage: scripts/build.sh x86|arm' >&2; exit 2 ;;
esac
platform=$1
variant=${2:-probe}
flags=(-buildvcs=false)
case "$variant" in
    probe) ;;
    lab)
        [[ "$platform" = x86 && -n "${3:-}" ]] || { echo "Use x86 lab <miair checkout>" >&2; exit 2; }
        ./lab/miair/run.sh "$3" receiver-x86
        flags+=(-tags=receiverlab)
        ;;
    *) exit 2 ;;
esac
mkdir -p build dist
stage=$(mktemp -d "$root/build/$arch.XXXXXX")
trap 'rm -rf "$stage"' EXIT
(cd "$stage" && fnpack create heyplaycheck >/dev/null)
target="$stage/heyplaycheck"
find "$target" -name .DS_Store -type f -delete
sed "s/^platform=.*/platform=$platform/" packaging/manifest > "$target/manifest"
cp packaging/config/{privilege,resource} "$target/config/"
cp packaging/app/ui/config "$target/app/ui/config"
cp packaging/cmd/main "$target/cmd/main"
chmod +x "$target"/cmd/*
if [[ "$variant" = lab ]]; then
    sed -e 's/^version=.*/version=0.2.0/' -e 's/^desc=.*/desc=本机协议回环自测和音频环境检查。不向局域网广播，不播放声音。/' "$target/manifest" > "$stage/manifest"
    mv "$stage/manifest" "$target/manifest"
    cp dist/heyplay-lab-linux-amd64 "$target/app/receiver-check"
    cp lab/miair/COPYING "$target/app/COPYING"
fi
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath "${flags[@]}" -ldflags="-s -w" -o "$target/app/heyplaycheck" ./probe
validator="${FNOS_VALIDATOR:-$HOME/.codex/skills/fnos-developer/scripts/validate_fnos_project.py}"
if [ -f "$validator" ]; then python3 "$validator" "$target"; else echo 'fnOS validator unavailable. Using fnpack checks only.' >&2; fi
(cd "$target" && fnpack build --nosign)
version=$(sed -n 's/^version=//p' "$target/manifest")
files=("$target"/*.fpk)
[[ ${#files[@]} = 1 && -f "${files[0]}" ]]
out="dist/heyplaycheck-$version-$platform-debug.fpk"
cp "${files[0]}" "$out"
shasum -a 256 "$out"
