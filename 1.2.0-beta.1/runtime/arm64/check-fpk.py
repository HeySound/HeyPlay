#!/usr/bin/env python3
"""Compare the complete HeyPlay FPK runtime tree to its manifest without execution."""
# SPDX-License-Identifier: GPL-3.0-or-later
import argparse
from hashlib import sha256
from io import BytesIO
from pathlib import Path
import tarfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('fpk', type=Path)
args = parser.parse_args()
manifest = Path(__file__).with_name('RUNTIME.sha256').read_text().splitlines()
expected = {name: digest for digest, name in (line.split('  ', 1) for line in manifest)}
with tarfile.open(args.fpk) as outer:
    app = outer.extractfile('app.tgz').read()
checked = 0
with tarfile.open(fileobj=BytesIO(app), mode='r:gz') as bundle:
    for item in bundle:
        if not item.name.startswith('runtime/') or item.isdir():
            continue
        name = item.name[len('runtime/'):]
        if not item.isfile() or name not in expected:
            raise SystemExit(f'Unexpected runtime file: {name}')
        if sha256(bundle.extractfile(item).read()).hexdigest() != expected.pop(name):
            raise SystemExit(f'Runtime digest mismatch: {name}')
        if name.startswith('bin/') and not item.mode & 0o111:
            raise SystemExit(f'Non-executable program: {name}')
        checked += 1
if expected:
    raise SystemExit(f'Missing runtime files: {sorted(expected)}')
print(f'All {checked} runtime files match the 1.2.0-beta.1 ARM64 manifest.')
