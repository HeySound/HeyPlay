#!/usr/bin/env python3
"""Inspect a native x86 HeyPlay build without executing its payload."""
import argparse
import hashlib
import io
import json
import re
import tarfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
DEFAULT = ROOT / "dist/heyplay-1.3.0-1-x86-debug.fpk"
HOOKS = {"cmd/main"} | {
    f"cmd/{action}_{phase}"
    for action in ("config", "install", "uninstall", "upgrade")
    for phase in ("init", "callback")
}
CONFIG = {"config/resource", "config/privilege"}
OUTER = HOOKS | CONFIG | {"ICON.PNG", "ICON_256.PNG", "manifest", "app.tgz"}
APP = CONFIG | {"ui/config", "ui/images/icon_64.png", "ui/images/icon_256.png",
                "COPYING", "LICENSE.ios27", "LICENSE.material", "heyplay"}
SENSITIVE = re.compile(
    r"(?:^|[./_-])(?:secret[s]?|credentials?|cookies?|passwords?|tokens?|"
    r"id_rsa|id_ed25519|known_hosts|identity|config\.env)(?:$|[./_-])"
    r"|\.(?:pem|key|p12|pfx|crt|csr|cer|env|log|fpk|sqlite3?|db)$", re.I
)
PRIVATE = re.compile(rb"-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----")


def check(ok, message):
    if not ok:
        raise SystemExit("HeyPlay verification failed: " + message)


def safe_path(name):
    parts = name.split("/")
    check(not any(not p or p.startswith(".") for p in parts)
          and "\\" not in name and not SENSITIVE.search(name),
          "forbidden path in package or runtime")


def inspect(name, data, mode):
    check(not mode & 0o6002, f"unsafe permissions on {name}")
    elf = data.startswith(b"\x7fELF")
    # Detect standalone key files and embedded text secrets in scripts/config.
    # ELF binaries can include the upstream public protocol constants and
    # diagnostic strings. A filename scan is not a binary provenance audit.
    if not elf:
        check(not PRIVATE.search(data), f"private key material in {name}")
    if elf or name == "heyplay" or ".so." in name or name.endswith((".so", ".real")):
        check(data[:6] == b"\x7fELF\x02\x01" and data[18:20] == b"\x3e\x00",
              f"expected x86-64 ELF in {name}")
    if name in {"heyplay", "runtime/bin/heyplay-group", "runtime/bin/heyplay-aac", "runtime/bin/ffmpeg", "runtime/bin/ffmpeg.real", "runtime/bin/nqptp", "runtime/bin/shairport-sync", "runtime/bin/shairport-sync.real"}:
        check(mode & 0o111, f"{name} is not executable")
    if name == "runtime/bin/nqptp":
        check(hashlib.sha256(data).hexdigest() in (HERE / "cmd/main").read_text(), "unrecognized clock")
    if name in {"runtime/bin/ffmpeg", "runtime/bin/shairport-sync"}:
        check(elf or data.startswith((b"#!/bin/sh", b"#!/usr/bin/env sh", b"#!/bin/bash")),
              "FFmpeg must be a shell launcher or a native binary")


def inputs(binary, runtime):
    check(binary.is_file() and not binary.is_symlink(), "invalid receiver program")
    check(runtime.is_dir() and not runtime.is_symlink(), "invalid runtime directory")
    inspect("heyplay", binary.read_bytes(), 0o755)
    for tool in ("heyplay-group", "heyplay-aac", "ffmpeg", "ffmpeg.real", "shairport-sync", "shairport-sync.real", "nqptp"):
        check((runtime / "bin" / tool).is_file(), f"missing runtime tool: {tool}")
    for record in ("Group-AGPL.txt", "HeyPlay-Group-source.tar.gz"):
        check((runtime / "licenses" / record).is_file(), "missing group license or source")
    for file in runtime.rglob("*"):
        name = "runtime/" + file.relative_to(runtime).as_posix()
        safe_path(name)
        check(not file.is_symlink() and (file.is_dir() or file.is_file()),
              "runtime must contain only regular files and directories")
        if file.is_file():
            inspect(name, file.read_bytes(), file.stat().st_mode)


def members(archive):
    files = set()
    seen = set()
    for entry in archive:
        safe_path(entry.name)
        check(entry.name not in seen and (entry.isfile() or entry.isdir()),
              "duplicate, special entry or link")
        seen.add(entry.name)
        if entry.isfile():
            files.add(entry.name)
    return files


def read(archive, name):
    return archive.extractfile(name).read()


def config(archive):
    check(json.loads(read(archive, "config/resource")) == {}, "unexpected resource")
    check(json.loads(read(archive, "config/privilege")) ==
          {"defaults": {"run-as": "root"}, "username": "heyplay", "groupname": "heyplay", "join-groups": ["audio"]},
          "unexpected package permissions")


def verify(path, compare=None):
    with tarfile.open(path) as outer:
        check(members(outer) == OUTER, "unexpected FPK contents")
        for name in HOOKS:
            check(outer.getmember(name).mode & 0o111, f"non-executable {name}")
            inspect(name, read(outer, name), outer.getmember(name).mode)
        check(read(outer, "cmd/main") == (HERE / "cmd/main").read_bytes(),
              "unexpected lifecycle script")
        lines = read(outer, "manifest").decode().splitlines()
        manifest = dict(map(str.strip, line.split("=", 1)) for line in lines)
        check(len(manifest) == len(lines), "duplicate manifest keys")
        # fnpack aligns keys, adds whitespace and writes the payload checksum.
        payload = read(outer, "app.tgz")
        # The fnpack payload checksum detects corruption, not publisher identity.
        check(manifest.pop("checksum", "") == hashlib.md5(payload, usedforsecurity=False).hexdigest(),
              "incorrect package checksum")
        expected = dict(line.split("=", 1) for line in (HERE / "manifest").read_text().splitlines())
        check(manifest == expected, "changed manifest")
        check((manifest["appname"], manifest["version"], manifest["platform"],
               manifest["display_name"], manifest["desktop_applaunchname"]) ==
              ("heyplay", "1.3.0-1", "x86", "HeyPlay", "heyplay.main"), "manifest")
        check("service_port" not in manifest, "management service port not permitted")
        config(outer)
        with tarfile.open(fileobj=io.BytesIO(payload), mode="r:gz") as app:
            names = members(app)
            check({n for n in names if not n.startswith("runtime/")} == APP, "unexpected app files")
            required = {"runtime/bin/heyplay-group", "runtime/bin/heyplay-aac", "runtime/bin/ffmpeg", "runtime/bin/ffmpeg.real", "runtime/bin/nqptp", "runtime/bin/shairport-sync", "runtime/bin/shairport-sync.real",
                        "runtime/licenses/Group-AGPL.txt", "runtime/licenses/HeyPlay-Group-source.tar.gz", "runtime/share/alsa/alsa.conf", "runtime/lib/libasound.so.2"}
            check(required <= names, "missing runtime files")
            if compare:
                binary, runtime = compare
                reference = {"runtime/" + f.relative_to(runtime).as_posix(): f
                             for f in runtime.rglob("*") if f.is_file()}
                check(names == APP | set(reference), "runtime inventory mismatch")
                for name, source in [("heyplay", binary), *reference.items()]:
                    check(read(app, name) == source.read_bytes(), f"payload mismatch for {name}")
            for name in names:
                inspect(name, read(app, name), app.getmember(name).mode)
            config(app)
            check(read(app, "COPYING") == (ROOT / "lab/miair/COPYING").read_bytes(),
                  "unexpected licence")
            check(read(app, "ui/config") == (HERE / "app/ui/config").read_bytes(), "UI entry")
            ui = json.loads(read(app, "ui/config"))[".url"]["heyplay.main"]
            check(ui["gatewayPrefix"] == ui["url"] == "/app/heyplay"
                  and ui["gatewaySocket"] == "heyplay.sock" and ui["allUsers"] is False
                  and ui["type"] == "iframe" and not ui.get("port"), "gateway")
            check(read(app, "LICENSE.material") == (HERE / "LICENSE.material").read_bytes(), "symbol license")
            check(read(app, "LICENSE.ios27") == (HERE / "LICENSE.ios27").read_bytes(), "UI license")
            mobile = ui["feature"]["app"]
            check(mobile["navigationStyle"] == "default" and mobile["statusBarStyle"] == "default"
                  and mobile["desktopMode"] == mobile["pageOrientation"] == "auto"
                  and ui["control"]["accessPerm"] == "readonly", "mobile admin entry")
            for size, icon in ((64, "ICON.PNG"), (256, "ICON_256.PNG")):
                logo = HERE / "icons" / icon
                check(logo.is_file(), f"missing reference icon for {size}")
                check(read(outer, icon) == read(app, f"ui/images/icon_{size}.png")
                          == logo.read_bytes(), f"icon mismatch for {size}")
    print(path.name, "verified x86-64 native package contents")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--inputs", type=Path, nargs=2, metavar=("PROGRAM", "RUNTIME"))
    parser.add_argument("fpk", type=Path, nargs="?", default=DEFAULT)
    parser.add_argument("--compare", type=Path, nargs=2, metavar=("PROGRAM", "RUNTIME"))
    args = parser.parse_args()
    if args.inputs:
        inputs(*args.inputs)
    else:
        verify(args.fpk, args.compare)
