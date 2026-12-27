#!/usr/bin/env python3
"""Recover the pinned, unmodified AirPort protocol file. Never print its contents."""
import hashlib
from pathlib import Path
import subprocess
import sys

target = Path(__file__).resolve().parent / "internal/airplay/airport.go"
if len(sys.argv) > 2:
    sys.exit("usage: python3 restore.py [path-to-miair-plus]")
if target.is_symlink():
    sys.exit("unexpected symlink at " + str(target))
if target.exists():
    data = target.read_bytes()
elif len(sys.argv) == 2:
    source = Path(sys.argv[1]).resolve()
    local = source / "internal/airplay/airport.go"
    if (source / ".git").exists() or (source / "HEAD").is_file():
        data = subprocess.check_output(["git", "show", "78b830eb9e62003dfe1fe615a04c93cef807c2ae:internal/airplay/airport.go"], cwd=source)
    else:
        data = local.read_bytes()
else:
    data = subprocess.check_output(["curl", "--fail", "--silent", "--show-error",
                                   "--max-time", "60", "--proto", "=https", "https://raw.githubusercontent.com/BearHero520/miair-plus/78b830eb9e62003dfe1fe615a04c93cef807c2ae/internal/airplay/airport.go"])
if hashlib.sha256(data).hexdigest() != "2d7910f92ef0162df921c4be11553026290be5f022ed1304a5120799f08d75d7":
    sys.exit("SHA-256 mismatch for internal/airplay/airport.go. No changes made.")
if not target.exists():
    with target.open("xb") as stream:
        stream.write(data)
