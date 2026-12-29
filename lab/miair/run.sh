#!/usr/bin/env bash
# Run only the receiver tests plus targeted seek tests in a disposable tree.
set -euo pipefail
root="$(cd "$(dirname "$0")" && pwd)"
src=${1:?Pass a local miair-plus git checkout containing v2.2.0}
mode=${2:-patched}
out=heyplay-lab-linux-amd64
pcm_lab=false
build_arm=false
if [[ "$mode" == pcm-input ]]; then
  pcm_lab=true
  mode=receiver-x86
elif [[ "$mode" == app-x86 || "$mode" == app-both ]]; then
  if [[ "$mode" == app-both ]]; then build_arm=true; fi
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
    for patch in output bridge timing seek; do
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
    for f in panel group group_stream group_test audio ap2 handoff_test volume volume_test tone tone_test microphone stack preferences music bluetooth_probe bluetooth_probe_test routing routing_test groupcheck_test multistack_test; do cp "$root/$f.go.txt" "receiver/$f.go"; done
    cp "$root/panel.html" "$root/symbols.html" "$root/../../packaging/receiver/icons/heyplay.svg" receiver/
    for patch in miplay wfd position music handoff; do git apply "$root/$patch.patch"; done
    cp "$root/local_test.go.txt" internal/localaudio/heyplay_test.go
    cp "$root/position_test.go.txt" internal/localaudio/heyplay_position_test.go
    cp "$root/receiver.go.txt" receiver/main.go
    cp "$root/receiver_test.go.txt" receiver/main_test.go
    cp "$root/music_test.go.txt" receiver/music_test.go
    # Same checksummed ALSA binding in the lab and source build.
    cat "$root/microphone.sum" >> go.sum
    go mod edit -require=github.com/ebitengine/purego@v0.11.3
    go mod download github.com/ebitengine/purego
    go mod verify
    # Keep the external audio experiments and D-Bus client out of both FPKs.
    if [[ "$pcm_lab" == true ]]; then
      mkdir internal/pairing
      cp "$root/../../internal/pairing/window.go" internal/pairing/
      go mod edit -require=github.com/godbus/dbus/v5@v5.2.4
      go mod download github.com/godbus/dbus/v5
      go mod verify
      for f in pcm_input bluealsa; do
        cp "$root/$f.go.txt" "receiver/$f.go"
        cp "$root/${f}_test.go.txt" "receiver/${f}_test.go"
      done
      go vet ./receiver
      go test -race -count=3 -timeout=90s -v -run '^Test(PCMInput|BlueALSA)' ./receiver
      GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 go test -c -o "$work/pcm-input.test" ./receiver
      file "$work/pcm-input.test"
      exit 0
    fi
    go test -race -count=1 -timeout 40s -run '^TestHeyPlayPlayFrom' ./internal/localaudio
    cp "$root/air2_test.go.txt" internal/airplay2/heyplay_test.go
    cp "$root/bridge_test.go.txt" internal/airplay2/bridge_test.go
    go vet ./receiver
    go test -race -count=3 -timeout 90s ./receiver ./internal/airplay2
    cp "$root/mi_bridge_test.go.txt" internal/miplay/heyplay_test.go
    go test -race -count=1 -timeout 30s -run '^Test(DiscoveryPacketsAndDebugIP|HeyPlayMiDecoderHandoff)$' ./internal/miplay
    go run -race ./receiver -mode check
    go run -race ./receiver -mode check-all
    dest="$root/../../dist"
    mkdir -p "$dest"
    go mod vendor
    GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 go build -mod=vendor -trimpath -buildvcs=false -ldflags="-s -w" -o "$dest/$out" ./receiver
    file "$dest/$out"
    if [[ "$build_arm" == true ]]; then
      GOOS=linux GOARCH=arm64 GOARM64=v8.0 CGO_ENABLED=0 go build -mod=vendor -trimpath -buildvcs=false -ldflags="-s -w" -o "$dest/heyplay-receiver-linux-arm64" ./receiver
      file "$dest/heyplay-receiver-linux-arm64"
    fi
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
