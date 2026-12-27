#!/bin/sh
set -eu
if [ "$#" -gt 0 ]; then
    mirror=$(cd "$1" && pwd)
    shift
    set -- "$mirror" "$@"
fi
cd "$(dirname "$0")"
python3 restore.py "$@"
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' GOENV=off
case "${HEYPLAY_ARCH:-amd64}" in
    amd64) export GOARCH=amd64 GOAMD64=v1 ;;
    arm64) export GOARCH=arm64 GOARM64=v8.0 ;;
    *) echo 'HEYPLAY_ARCH must be amd64 or arm64' >&2; exit 2 ;;
esac
GOOS=linux CGO_ENABLED=0 go build \
    -mod=vendor -trimpath -buildvcs=false -ldflags="-s -w" -o "heyplay-receiver-linux-$GOARCH" ./receiver
