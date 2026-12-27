#!/usr/bin/env bash
# Run only the receiver tests plus targeted seek tests in a disposable tree.
set -euo pipefail
root="$(cd "$(dirname "$0")" && pwd)"
src=${1:?Pass a local miair-plus git checkout containing v2.2.0}
mode=${2:-patched}
out=heyplay-lab-linux-amd64
if [[ "$mode" == app-x86 ]]; then
  out=heyplay-receiver-linux-amd64
  mode=receiver-x86
fi
sha=78b830eb9e62003dfe1fe615a04c93cef807c2ae
[[ "$(git -C "$src" rev-parse 'v2.2.0^{commit}')" == "$sha" ]]
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git -C "$src" archive "$sha" | tar xf - -C "$work"
cd "$work"
case "$mode" in
  baseline|reproduce) ;;
  patched|build|prototype|receiver-x86)
    for patch in output bridge seek; do
      git apply --check "$root/$patch.patch"
      git apply "$root/$patch.patch"
    done ;;
  *) exit 2 ;;
esac
unset TEST_AIRPLAY2_RUNTIME
export GOWORK=off
go mod download
go mod verify
core=(./internal/{airplay,airplay2,config,diagnostics,dlna,localaudio,media})
if [[ "$mode" == build || "$mode" == prototype || "$mode" == receiver-x86 ]]; then
  # Compile from a reduced tree. No server, cloud SDK, web app or packaging.
  mkdir -p slim/internal
  cp go.mod go.sum slim/
  cp -R "${core[@]}" slim/internal/
  cd slim
  if [[ "$mode" == receiver-x86 ]]; then
    mkdir receiver internal/output internal/flvaudio
    cp "$root/../../internal/flvaudio/extract.go" internal/flvaudio/
    cp "$root/dlna_hook.go.txt" internal/dlna/heyplay_local.go
    cp -R "$work/internal/miplay" internal/
    cp "$root/../../internal/output/port.go" internal/output/
    cp "$root/audio_hook.go.txt" internal/localaudio/heyplay_output.go
    for f in panel audio stack preferences music; do cp "$root/$f.go.txt" "receiver/$f.go"; done
    cp "$root/panel.html" receiver/
    for patch in miplay position music; do git apply "$root/$patch.patch"; done
    cp "$root/local_test.go.txt" internal/localaudio/heyplay_test.go
    cp "$root/position_test.go.txt" internal/localaudio/heyplay_position_test.go
    go test -race -count=1 -timeout 40s -run '^TestHeyPlayPlayFrom' ./internal/localaudio
    cp "$root/receiver.go.txt" receiver/main.go
    cp "$root/receiver_test.go.txt" receiver/main_test.go
    cp "$root/music_test.go.txt" receiver/music_test.go
    go vet ./receiver
    go test -race -count=3 -timeout 60s ./receiver
    cp "$root/mi_bridge_test.go.txt" internal/miplay/heyplay_test.go
    go test -race -count=1 -timeout 30s -run '^Test(DiscoveryPacketsAndDebugIP|HeyPlayMiDecoderHandoff)$' ./internal/miplay
    go run -race ./receiver -mode check
    go run -race ./receiver -mode check-all
    dest="$root/../../dist"
    mkdir -p "$dest"
    GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$dest/$out" ./receiver
    file "$dest/$out"
    exit 0
  fi
  if [[ "$mode" == prototype ]]; then
    mkdir internal/output
    cp "$root/../../internal/output/port.go" internal/output/
    cp "$root/local_test.go.txt" internal/localaudio/heyplay_test.go
    cp "$root/pipeline_test.go.txt" internal/localaudio/heyplay_pipeline_test.go
    cp "$root/shared_test.go.txt" internal/localaudio/heyplay_shared_test.go
    export no_proxy="127.0.0.1,localhost" NO_PROXY="127.0.0.1,localhost"
    go test -race -count=5 -timeout=90s -v -run '^TestHeyPlay(SharedPort|SOAPToPCM)$' ./internal/localaudio
    exit 0
  fi
  for arch in amd64 arm64; do
    GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -mod=readonly "${core[@]}"
    echo "built linux/$arch receiver packages"
  done
  exit 0
fi
export TEST_FFMPEG
TEST_FFMPEG=$(command -v ffmpeg)
export no_proxy="127.0.0.1,localhost" NO_PROXY="127.0.0.1,localhost"
args=(-race -count=1 -timeout=90s -v)
if [[ "$mode" != baseline ]]; then
  cp "$root/local_test.go.txt" internal/localaudio/heyplay_test.go
  cp "$root/pipeline_test.go.txt" internal/localaudio/heyplay_pipeline_test.go
  cp "$root/mute_test.go.txt" internal/dlna/heyplay_test.go
  cp "$root/bridge_test.go.txt" internal/airplay2/bridge_test.go
  cp "$root/seek_test.go.txt" internal/server/heyplay_seek_test.go
fi
if [[ "$mode" == reproduce ]]; then
  go test "${args[@]}" -run '^TestHeyPlay' "${core[@]}" ./internal/server
else
  go test "${args[@]}" "${core[@]}"
  if [[ "$mode" == patched ]]; then
    go test "${args[@]}" -run '^TestHeyPlaySeek' ./internal/server
    go vet "${core[@]}" ./internal/server
  fi
fi
