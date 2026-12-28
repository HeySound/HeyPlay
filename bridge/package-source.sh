#!/bin/sh
# Stage the complete network sender source + notices next to the application.
set -eu
dest=$1
mkdir -p "$dest"
dest=$(cd "$dest" && pwd)
cd "$(dirname "$0")"
export COPYFILE_DISABLE=1
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
folder="$work/heyplay-group"
mkdir -p "$folder/src" "$folder/.cargo"
cp Cargo.toml Cargo.lock COPYING prepare.sh build-group.sh build-aac.sh package-source.sh README.md "$folder/"
cp src/main.rs "$folder/src/"
cp -R upstream "$folder/"
(cd "$folder" && cargo vendor --offline --locked vendor > "$work/config" &&
  cp "$work/config" .cargo/config.toml && cargo metadata --offline --locked --format-version 1 > /dev/null)
tar -C "$work" -czf "$dest/HeyPlay-Group-source.tar.gz" heyplay-group
cp COPYING "$dest/Group-AGPL.txt"
