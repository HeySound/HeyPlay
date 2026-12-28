#!/bin/sh
set -eu
cd "$(dirname "$0")"
rev=0454066956f6e5229a92ed1670fc438e5e3ba205
src=${1:-}
if [ -z "$src" ]; then
  src=$(mktemp -d)
  trap 'rm -rf "$src"' EXIT
  git -C "$src" init -q
  git -C "$src" fetch --depth=1 https://github.com/JasirVoriya/cozyting.git "$rev"
fi
test "$(git -C "$src" rev-parse "$rev^{commit}")" = "$rev"
mkdir upstream
git -C "$src" archive "$rev" core LICENSE | tar xf - -C upstream
test -s upstream/core/Cargo.toml
cmp COPYING upstream/LICENSE
