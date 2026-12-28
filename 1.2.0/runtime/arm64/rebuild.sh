#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Build from the included source in a disposable Debian 12 arm64 environment.
set -euo pipefail
umask 022
cd "$(dirname "$0")"
root=$PWD
if [[ $EUID == 0 || $(uname -s) != Linux || $(uname -m) != aarch64 ]]; then
    echo 'Run as a regular user on Debian 12 arm64. See README.md.' >&2
    exit 1
fi
if [[ "$root" =~ [[:space:]] ]]; then
    echo 'Use a build directory without spaces.' >&2
    exit 1
fi
sha256sum --quiet -c SHA256SUMS
work="$root/work"
out="$work/arm64"
deps="$work/deps"
libdir=usr/lib/aarch64-linux-gnu
mkdir "$work"
mkdir "$deps" "$work/ffmpeg" "$work/stage"
mkdir -p "$out/bin" "$out/lib" "$out/share/alsa"

# dpkg-source checks the components against each signed .dsc. No network fetch.
# See README.md for package verification, build dependencies and signing keys.
for dsc in "$root"/../inputs/*.dsc; do
    name=$(basename "$dsc")
    pkg=${name%%_*}
    mkdir "$work/$pkg"
    ( cd "$work/$pkg" && dpkg-source -x "$dsc" src && cd src &&
      dpkg-buildpackage -us -uc -b -jauto )
done
for pkg in libasound2 libasound2-data libasound2-dev libmp3lame0 libmp3lame-dev libssl3 libssl-dev; do
    files=("$work"/*/"${pkg}"_*.deb)
    [[ ${#files[@]} == 1 && -f ${files[0]} ]] || { echo "Missing or duplicate $pkg" >&2; exit 1; }
    dpkg-deb -x "${files[0]}" "$deps"
done

# Use the fresh libraries and headers without installing system packages.
export PKG_CONFIG_LIBDIR="$deps/$libdir/pkgconfig:$deps/usr/share/pkgconfig"
export PKG_CONFIG_SYSROOT_DIR="$deps"
export C_INCLUDE_PATH="$deps/usr/include:$deps/usr/include/aarch64-linux-gnu"
export LIBRARY_PATH="$deps/$libdir"
export LD_LIBRARY_PATH="$deps/$libdir"
tar -xzf ../inputs/ffmpeg-n8.1.tar.gz -C "$work/ffmpeg" --strip-components=1
( cd "$work/ffmpeg"
  printf '%s\n' n8.1 >VERSION
  sh "$root/configure-ffmpeg.sh"
  make -j"$(nproc)"
  make DESTDIR="$work/stage" install )
prefix="$work/stage/opt/miair-audio"
install -m 755 original/ffmpeg "$out/bin/ffmpeg"
install -m 755 "$prefix/bin/ffmpeg" "$out/bin/ffmpeg.real"
for lib in libavcodec.so.62 libavdevice.so.62 libavfilter.so.11 libavformat.so.62 libavutil.so.60 libswresample.so.6 libswscale.so.9; do
    cp -L "$prefix/lib/$lib" "$out/lib/"
done
for lib in libasound.so.2 libmp3lame.so.0 libcrypto.so.3 libssl.so.3; do
    cp -L "$deps/$libdir/$lib" "$out/lib/"
done
cp -RL "$deps/usr/share/alsa/." "$out/share/alsa/"
cp -R licenses "$out/"
strip --strip-unneeded "$out/bin/ffmpeg.real" "$out"/lib/*.so.*
chmod 644 "$out"/lib/*.so.*
unset LD_LIBRARY_PATH
"$out/bin/ffmpeg" -version
"$out/bin/ffmpeg" -hide_banner -devices 2>&1 | grep -E '[[:space:]]D?E[[:space:]]+alsa([[:space:]]|$)'
test -f "$out/share/alsa/alsa.conf"
echo "Built: $out"
