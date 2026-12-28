#!/usr/bin/env python3
"""Restore a verified HeyPlay audio runtime from a release project without running it."""
# SPDX-License-Identifier: GPL-3.0-or-later
import argparse
from hashlib import sha256
from io import BytesIO
from pathlib import Path
import tarfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("arch", choices=("x86_64", "arm64"))
parser.add_argument("archive", type=Path)
parser.add_argument("destination", type=Path)
args = parser.parse_args()
root = Path(__file__).resolve().parent / args.arch
expected, filename = (root / "project.sha256").read_text().strip().split("  ")
raw = args.archive.read_bytes()
if sha256(raw).hexdigest() != expected:
    raise SystemExit(f"Expected the official {filename}.")
prefix = filename[:-len(".tar.gz")] + "/heyplay/app/runtime/"
remaining = {}
for row in (root / "RUNTIME.sha256").read_text().splitlines():
    digest, name = row.split("  ", 1)
    if (name in remaining or not name.startswith(("bin/", "lib/", "share/alsa/", "licenses/"))
            or any(s in ("", ".", "..") for s in name.split("/")) or chr(92) in name):
        raise SystemExit(f"Invalid manifest path: {name}")
    remaining[name] = digest
verified = {}
with tarfile.open(fileobj=BytesIO(raw), mode="r:gz") as archive:
    for item in archive:
        if item.isdir() or not item.name.startswith(prefix):
            continue
        name = item.name[len(prefix):]
        if name not in remaining or not item.isfile():
            raise SystemExit(f"Invalid runtime member: {name}")
        data = archive.extractfile(item).read()
        if sha256(data).hexdigest() != remaining.pop(name):
            raise SystemExit(f"Unexpected file contents: {name}")
        verified[name] = data
if remaining:
    raise SystemExit(f"Missing files: {sorted(remaining)}")
args.destination.mkdir(parents=True, exist_ok=False)
for name, data in verified.items():
    target = args.destination / name
    target.parent.mkdir(exist_ok=True, parents=True)
    with target.open("xb") as f:
        f.write(data)
    target.chmod(0o755 if name.startswith("bin/") else 0o644)
print(f"Verified and restored {len(verified)} {args.arch} runtime files.")
