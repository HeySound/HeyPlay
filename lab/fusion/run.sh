#!/usr/bin/env bash
# Pull only the portable modules from the pinned checkout. Disable the real
# ALSA factory on the test host. Keep device workers, temporal behaviour,
# config migration and the upstream mock provider intact.
set -euo pipefail
root="$(cd "$(dirname "$0")" && pwd)"
source_dir=${1:?Pass a local FusionPlay git checkout containing v1.7.18}
mode=${2:-patched}
sha=0f64ffa27cb3abe6f80772eee0e8b9b19b094ef1
[[ "$(git -C "$source_dir" rev-parse 'v1.7.18^{commit}')" == "$sha" ]]
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git -C "$source_dir" archive "$sha" fnos/backend/{src/{audio,config.rs,volume.rs,session.rs},tests/audio_engine_mock.rs} | tar xf - -C "$work"
cd "$work"
case "$mode" in
  baseline) ;;
  reproduce) cat "$root/regression.rs" >> fnos/backend/tests/audio_engine_mock.rs ;;
  patched) git apply "$root/fix.patch"; cat "$root/regression.rs" >> fnos/backend/tests/audio_engine_mock.rs ;;
  *) exit 2 ;;
esac
cd fnos/backend
cp "$root/Cargo.toml" "$root/Cargo.lock" .
printf '%s\n' 'pub mod audio;' 'pub mod config;' 'pub mod session;' 'pub mod volume;' > src/lib.rs
python3 - <<'PY'
from pathlib import Path
path = Path('src/audio/mod.rs')
s = path.read_text()
assert s.count('pub mod alsa;') == 1
path.write_text(s.replace('pub mod alsa;', ''))
path = Path('src/audio/engine.rs')
s = path.read_text()
key = 'pub fn new(settings: &AudioSettings) -> Result<Arc<Self>> {'
assert s.count(key) == 1
path.write_text(s.replace(key, '#[cfg(any())]\n    ' + key))
PY
args=(--locked)
if [[ "$mode" == reproduce ]]; then args+=(--test audio_engine_mock heyplay_); fi
cargo test "${args[@]}" -- --test-threads=1
