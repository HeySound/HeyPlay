#!/bin/sh
set -eu
unset CDPATH
if [ "$#" -gt 0 ]; then
    mirror=$(cd "$1" && pwd)
    shift
    set -- "$mirror" "$@"
fi
cd "$(dirname "$0")"
python3 restore.py "$@"
export GOWORK=off GOTOOLCHAIN=local GOFLAGS='' GOENV=off
# The Git snapshot omits third-party code. The release archive includes vendor.
if [ ! -e vendor ] && [ ! -L vendor ]; then
    go mod download
    go mod verify
    go mod vendor
fi
if ! cmp -s docs/go-modules.txt vendor/modules.txt; then
    echo "Expected the pinned Go dependency set. See BUILD.md." >&2
    exit 1
fi
export GOPROXY=off
GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 go build \
    -mod=vendor -trimpath -buildvcs=false -ldflags="-s -w" -o heyplay-receiver-linux-amd64 ./receiver
