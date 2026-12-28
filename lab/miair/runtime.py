#!/usr/bin/env python3
"""Prepare the x86 FFmpeg and AirPlay 2 runtime for private HeyPlay lab tests, without executing it.

Source: https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0
Preserve the original notices and build provenance. This subset does not
supply corresponding source code and is not a redistribution bundle.
"""

import argparse
import hashlib
import io
from pathlib import Path, PurePosixPath
import re
import struct
import tarfile
import tempfile

PIN = "a4b45ed818c8b03451a2d41df06b83d7ca8630e4ae81e9f2780c0fe14c89f9a5"
PREFIX = "runtime/amd64/"
HOST = {"libc.so.6", "libm.so.6", "libpthread.so.0", "libdl.so.2",
        "librt.so.1", "ld-linux-x86-64.so.2"}
PROGRAMS = {"bin/ffmpeg", "bin/ffmpeg.real", "bin/shairport-sync", "bin/shairport-sync.real", "bin/nqptp"}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def members(path):
    # Read a snapshot, avoiding a second open after checking the digest.
    raw = path.read_bytes()
    require(hashlib.sha256(raw).hexdigest() == PIN, "unexpected MiAir Plus 2.2.0 x86 FPK digest")
    with tarfile.open(fileobj=io.BytesIO(raw)) as pkg:
        apps = [entry for entry in pkg if entry.name == "app.tgz"]
        require(len(apps) == 1 and apps[0].isfile(), "invalid app.tgz")
        app = pkg.extractfile(apps[0]).read()
    files = {}
    with tarfile.open(fileobj=io.BytesIO(app), mode="r:gz") as archive:
        for item in archive:
            if not item.name.startswith(PREFIX) or item.isdir():
                continue
            name = item.name[len(PREFIX):]
            parts = PurePosixPath(name)
            require(item.isfile() and not parts.is_absolute() and ".." not in parts.parts
                    and str(parts) == name and "\\" not in name and name not in files,
                    f"unsafe or duplicate member {name!r}")
            if name in PROGRAMS or name.startswith(("lib/", "share/alsa/", "licenses/")):
                files[name] = archive.extractfile(item).read()
    return files


def needed(blob):
    """Read DT_NEEDED using the pinned files' ELF64 dynamic and string sections."""
    require(blob[:6] == b"\x7fELF\x02\x01" and struct.unpack_from("<H", blob, 18)[0] == 62,
            "expected little-endian x86-64 ELF")
    offset, = struct.unpack_from("<Q", blob, 40)
    stride, count = struct.unpack_from("<HH", blob, 58)
    require(stride == 64 and 0 < count and offset + stride * count <= len(blob),
            "invalid ELF section table")
    sections = [struct.unpack_from("<IIQQQQIIQQ", blob, offset + i * stride)
                for i in range(count)]
    dynamic = [s for s in sections if s[1] == 6]  # SHT_DYNAMIC
    require(len(dynamic) == 1, "missing or ambiguous ELF dynamic section")
    section = dynamic[0]
    strings = sections[section[6]]  # sh_link
    require(strings[1] == 3 and section[9] == 16, "invalid dynamic string table")
    table = blob[strings[4]:strings[4] + strings[5]]
    for tag, value in struct.iter_unpack("<qQ", blob[section[4]:section[4] + section[5]]):
        if tag == 0:
            break
        if tag == 1:
            soname = table[value:table.index(b"\0", value)].decode("ascii")
            require(re.fullmatch(r"[a-zA-Z0-9_+.-]+", soname) and soname not in {".", ".."},
                    "unusable ELF dependency")
            yield soname


def select(files):
    for name in PROGRAMS | {"share/alsa/alsa.conf", "licenses/FFmpeg-COPYING",
                            "licenses/ffmpeg.commit", "licenses/build-airplay2.sh"}:
        require(files.get(name), f"missing {name}")
    wrapper = files["bin/ffmpeg"]
    for token in (b"#!/bin/sh", b"$base/lib", b"$base/share/alsa/alsa.conf",
                  b'exec "$base/bin/$(basename "$0").real" "$@"'):
        require(token in wrapper, "unexpected FFmpeg launcher layout")
    real = files["bin/ffmpeg.real"]
    for token in (b"/lib64/ld-linux-x86-64.so.2\0", b"--enable-alsa ", b"--enable-outdev=alsa"):
        require(token in real, "missing FFmpeg x86 loader or ALSA output build flags")
    result = {n: b for n, b in files.items() if not n.startswith("lib/")}
    system = set()
    pending = ["bin/ffmpeg.real", "bin/shairport-sync.real", "bin/nqptp"]
    while pending:
        name = pending.pop()
        for dep in needed(result[name]):
            if dep in HOST:
                system.add(dep)
                continue
            target = "lib/" + dep
            require(target in files, f"missing dependency {dep} for {name}")
            if target not in result:
                result[target] = files[target]
                pending.append(target)
    device = result.get("lib/libavdevice.so.62", b"")
    require("lib/libasound.so.2" in result and b"snd_pcm_open\0" in device
            and b"snd_pcm_writei\0" in device, "missing ALSA output symbols")
    versions = [tuple(map(int, version.split(b"."))) for data in result.values()
                if data.startswith(b"\x7fELF")
                for version in re.findall(rb"GLIBC_([0-9]+(?:\.[0-9]+)+)\x00", data)]
    print("System dependencies:", ", ".join(sorted(system)))
    print("Highest GLIBC version string:", ".".join(map(str, max(versions))))
    return result


def publish(dest, files):
    # Build a new tree from regular files only. Never merge with existing files.
    require(not dest.is_symlink() and (not dest.exists()
            or (dest.is_dir() and not any(dest.iterdir()))), "output must be absent or empty")
    dest.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=dest.parent) as workspace:
        stage = Path(workspace) / "runtime"
        stage.mkdir(mode=0o755)
        for name, data in files.items():
            target = stage / name
            target.parent.mkdir(parents=True, exist_ok=True)
            with target.open("xb") as stream:
                stream.write(data)
            target.chmod(0o755 if name in PROGRAMS else 0o644)
        stage.rename(dest)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("fpk", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    try:
        files = select(members(args.fpk))
        publish(args.destination, files)
    except (OSError, ValueError, tarfile.TarError, struct.error, IndexError) as exc:
        parser.error(str(exc))
    print("Bundled libraries:", ", ".join(sorted(n[4:] for n in files if n.startswith("lib/"))))
    print(f"Prepared {len(files)} files, {sum(map(len, files.values()))} bytes. Static checks only.")


if __name__ == "__main__":
    main()
