#!/usr/bin/env bash
# Native integration test. Use a private, short socket path (macOS limit).
set -euo pipefail
cd "$(dirname "$0")/.."
export TRIM_APPDEST
TRIM_APPDEST=$(mktemp -d /tmp/heyplay.XXXXXXXX)
pid=''
cleanup() {
    if [ -n "$pid" ]; then kill -TERM "$pid" 2>/dev/null || :; wait "$pid" || :; fi
    rm -rf "$TRIM_APPDEST"
}
trap cleanup EXIT
bin="$TRIM_APPDEST/probe"
sock="$TRIM_APPDEST/check.sock"
url=http://localhost/app/heyplaycheck
go build -o "$bin" ./probe
if "$bin" status; then exit 1; else test "$?" = 3; fi
echo 'keep' > "$sock"
if "$bin" 2>/dev/null; then exit 1; fi
test "$(cat "$sock")" = keep
rm "$sock"
"$bin" &
pid=$!
for _ in {1..40}; do
    if "$bin" status; then break; fi
    sleep 0.1
done
"$bin" status
if "$bin" 2>/dev/null; then exit 1; fi
test "$(curl -qsS --noproxy '*' --unix-socket "$sock" -o /dev/null -w '%{http_code}' "$url")" = 403
curl -qfsS --noproxy '*' --unix-socket "$sock" -H 'X-Trim-Userid: 1000' -H 'X-Trim-Isadmin: true' "$url" | grep -q '音频接收环境检查'
kill -TERM "$pid"
wait "$pid"
pid=''
test ! -e "$sock"
if "$bin" status; then exit 1; else test "$?" = 3; fi
echo 'Native socket smoke test OK'
