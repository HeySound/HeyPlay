#!/usr/bin/env python3
"""Recreate the 1.2.0-beta.1 ARM64 runtime from the pinned MiAir Plus FPK without running it."""
# SPDX-License-Identifier: GPL-3.0-or-later
import argparse
from hashlib import sha256
from io import BytesIO
from pathlib import Path
from tarfile import open as open_tar

ROOT = Path(__file__).resolve().parent
PIN = 'f3d559a8bc0ba85618d0fa5c889ca53af7adb5e3366942fa348c304437ca61ca'


def read_member(archive, name):
    entry = archive.getmember(name)
    if not entry.isfile():
        raise SystemExit(f'Not a regular file: {name}')
    return archive.extractfile(entry).read()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('fpk', type=Path)
    parser.add_argument('destination', type=Path)
    args = parser.parse_args()
    raw = args.fpk.read_bytes()
    if sha256(raw).hexdigest() != PIN:
        raise SystemExit('Expected the original MiAir Plus 2.2.0 ARM64 FPK.')
    with open_tar(fileobj=BytesIO(raw)) as package:
        app = read_member(package, 'app.tgz')
    selected = {}
    with open_tar(fileobj=BytesIO(app), mode='r:gz') as payload:
        for line in (ROOT / 'RUNTIME.sha256').read_text().splitlines():
            checksum, name = line.split('  ', 1)
            if (not name.startswith(('bin/', 'lib/', 'share/alsa/', 'licenses/'))
                    or '..' in name.split('/') or '\\' in name or name in selected):
                raise SystemExit(f'Invalid runtime path: {name}')
            if name.startswith('licenses/'):
                data = (ROOT / name).read_bytes()
            else:
                data = read_member(payload, 'runtime/arm64/' + name)
            if sha256(data).hexdigest() != checksum:
                raise SystemExit(f'Digest mismatch: {name}')
            selected[name] = data
    args.destination.mkdir(parents=True, exist_ok=False)
    for name, data in selected.items():
        target = args.destination / name
        target.parent.mkdir(parents=True, exist_ok=True)
        with target.open('xb') as stream:
            stream.write(data)
        target.chmod(0o755 if name.startswith('bin/') else 0o644)
    print(f'Verified and restored {len(selected)} files at {args.destination}')


if __name__ == '__main__':
    main()
