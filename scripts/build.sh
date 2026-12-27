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
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$target/app/heyplaycheck" ./probe
validator="${FNOS_VALIDATOR:-$HOME/.codex/skills/fnos-developer/scripts/validate_fnos_project.py}"
if [ -f "$validator" ]; then python3 "$validator" "$target"; else echo 'fnOS validator unavailable. Using fnpack checks only.' >&2; fi
(cd "$target" && fnpack build --nosign)
version=$(sed -n 's/^version=//p' "$target/manifest")
files=("$target"/*.fpk)
[[ ${#files[@]} = 1 && -f "${files[0]}" ]]
out="dist/heyplaycheck-$version-$platform-debug.fpk"
cp "${files[0]}" "$out"
shasum -a 256 "$out"
