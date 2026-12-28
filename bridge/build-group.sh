#!/bin/sh
# Build from the prepared, pinned core. Remap source locations in Rust
# diagnostics even in stripped binaries so host paths stay out of releases.
set -eu
mkdir -p "$1"
dest=$(cd "$1" && pwd -P)
cd "$(dirname "$0")"
export CARGO_TARGET_X86_64_UNKNOWN_LINUX_MUSL_LINKER=rust-lld
export CARGO_TARGET_AARCH64_UNKNOWN_LINUX_MUSL_LINKER=rust-lld
CARGO_HOME=$(printenv CARGO_HOME || echo "$HOME/.cargo")
CARGO_TARGET_DIR=$(printenv CARGO_TARGET_DIR || echo "$PWD/target")
export CARGO_HOME CARGO_TARGET_DIR
separator=$(printf '\037')
cache=$(cd "$CARGO_HOME" && pwd -P)
export CARGO_ENCODED_RUSTFLAGS="--remap-path-prefix=$CARGO_HOME=/cargo$separator--remap-path-prefix=$cache=/cargo$separator--remap-path-prefix=$(pwd -P)=/heyplay-group"
for arch in x86_64 aarch64; do
 target="$arch-unknown-linux-musl"
 cargo build --release --offline --locked --target "$target"
 mkdir -p "$dest/$arch"
 file="$CARGO_TARGET_DIR/$target/release/heyplay-group"
 if LC_ALL=C grep -aFq -e '/Users/' -e '/var/folders/' -e "$HOME/" "$file"; then
   echo 'unexpected developer path in executable' >&2
   exit 1
 fi
 cp "$file" "$dest/$arch/"
done
