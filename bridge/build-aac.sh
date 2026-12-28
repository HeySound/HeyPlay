#!/bin/sh
# Build an isolated, pipe-only AAC encoder from the existing HeyPlay FFmpeg input.
# Debian 12 arm64 host: gcc, make, libc6-dev, gcc-x86-64-linux-gnu, libc6-dev-amd64-cross.
set -eu
archive=$1
out=$2
echo "d77341a08192916d4e7a3c5ba2481097b42747be8d61a03d897a537e4973702a  $archive" | sha256sum -c -
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tar xzf "$archive" --strip-components=1 -C "$work"
for arch in x86_64 aarch64; do
  mkdir -p "$out/$arch" "$work/build-$arch"
  (
    cd "$work/build-$arch"
    ../configure --disable-everything --disable-autodetect --disable-doc --disable-debug \
      --disable-x86asm --disable-network --disable-ffplay --disable-ffprobe --disable-swscale \
      --disable-avdevice --disable-shared --enable-static --enable-small --enable-ffmpeg \
      --enable-cross-compile --arch="$arch" --target-os=linux --cross-prefix="$arch-linux-gnu-" \
      --enable-protocol=pipe --enable-demuxer=pcm_s16le --enable-decoder=pcm_s16le \
      --enable-encoder=aac --enable-muxer=adts --enable-filter=aresample,aformat,anull \
      --enable-swresample
    make -j4 ffmpeg
    cp ffmpeg "$out/$arch/heyplay-aac"
  )
done
