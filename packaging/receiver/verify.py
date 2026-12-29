#!/usr/bin/env python3
"""Inspect a native HeyPlay community build without executing its payload."""
import argparse
import hashlib
import io
import json
import re
import tarfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
MANIFEST = (HERE / "manifest").read_text(encoding="utf-8")
VERSION = re.search(r"^version=(\d+\.\d+\.\d+(?:-\d+)?)$", MANIFEST, re.M)[1]
TARGETS = {"amd64": ("x86", "x86_64", b"\x3e\x00"), "arm64": ("arm", "arm64", b"\xb7\x00")}
SIGNATURE = {"META-INF/signature.json", "META-INF/checksums.json", "META-INF/developer.crt"}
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


def manifest_for(arch):
    check(MANIFEST.splitlines().count("platform=x86") == 1, "unknown base platform")
    return MANIFEST.replace("platform=x86", "platform=" + TARGETS[arch][0]).encode()


def safe_path(name):
    parts = name.split("/")
    check(not any(not p or p.startswith(".") for p in parts)
          and "\\" not in name and not SENSITIVE.search(name),
          "forbidden path in package or runtime")


def inspect(name, data, mode, arch="amd64"):
    check(not mode & 0o6002, f"unsafe permissions on {name}")
    elf = data.startswith(b"\x7fELF")
    # Detect standalone key files and embedded text secrets in scripts/config.
    # ELF binaries can include the upstream public protocol constants and
    # diagnostic strings. A filename scan is not a binary provenance audit.
    if not elf:
        check(not PRIVATE.search(data), f"private key material in {name}")
    if elf or name == "heyplay" or ".so." in name or name.endswith((".so", ".real")):
        check(data[:6] == b"\x7fELF\x02\x01" and data[18:20] == TARGETS[arch][2],
              f"expected {TARGETS[arch][1]} ELF in {name}")
    if name == "heyplay":
        # Catch a stale panel or a mismatched renderer even in an otherwise
        # correctly named project. These are embedded by the Go build.
        for marker in (f"HeyPlay {VERSION}</span>", f"HeyPlay/{VERSION}", f"<modelNumber>{VERSION}</modelNumber>"):
            check(marker.encode() in data, "panel or DLNA version differs from manifest")
    if name in {"heyplay", "runtime/bin/heyplay-group", "runtime/bin/heyplay-aac", "runtime/bin/ffmpeg", "runtime/bin/ffmpeg.real", "runtime/bin/nqptp", "runtime/bin/shairport-sync", "runtime/bin/shairport-sync.real"}:
        check(mode & 0o111, f"{name} is not executable")
    if name == "runtime/bin/nqptp":
        check(hashlib.sha256(data).hexdigest() in (HERE / "cmd/main").read_text(), "unrecognized clock")
    if name in {"runtime/bin/ffmpeg", "runtime/bin/shairport-sync"}:
        check(elf or data.startswith((b"#!/bin/sh", b"#!/usr/bin/env sh", b"#!/bin/bash")),
              "FFmpeg must be a shell launcher or a native binary")


def inputs(binary, runtime, arch="amd64"):
    check(binary.is_file() and not binary.is_symlink(), "invalid receiver program")
    check(runtime.is_dir() and not runtime.is_symlink(), "invalid runtime directory")
    inspect("heyplay", binary.read_bytes(), 0o755, arch)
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
            inspect(name, file.read_bytes(), file.stat().st_mode, arch)


def members(archive, signed=False):
    files = set()
    seen = set()
    for entry in archive:
        if not (signed and entry.name in SIGNATURE):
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


def signed_inventory(outer):
    # Developer identity, trust and revocation are checked by fnOS. Locally
    # verify the exact payload inventory and reject missing signing metadata.
    meta = json.loads(read(outer, "META-INF/signature.json"))
    cert = read(outer, "META-INF/developer.crt")
    check(meta["algorithm"] == "RSA-SHA256" and meta["signature"]
          and cert.startswith(b"-----BEGIN CERTIFICATE-----") and not PRIVATE.search(cert),
          "invalid signature metadata")
    data = json.loads(read(outer, "META-INF/checksums.json"))
    digests = {name: hashlib.sha256(read(outer, name)).hexdigest() for name in OUTER}
    check(data["hash"] == "sha256" and len(data["files"]) == len(digests) and
          {f["path"]: f["sha256"] for f in data["files"]} == digests, "signed inventory mismatch")


def checked_manifest(outer):
    lines = read(outer, "manifest").decode().splitlines()
    manifest = dict(map(str.strip, line.split("=", 1)) for line in lines)
    check(len(manifest) == len(lines), "duplicate manifest keys")
    # fnpack aligns keys, adds whitespace and writes the payload checksum.
    payload = read(outer, "app.tgz")
    # The fnpack payload checksum detects corruption, not publisher identity.
    check(manifest.pop("checksum", "") == hashlib.md5(payload, usedforsecurity=False).hexdigest(),
          "incorrect package checksum")
    return manifest, payload


def verify(path, compare=None, arch="amd64", signed=False):
    with tarfile.open(path) as outer:
        expected_files = OUTER | SIGNATURE if signed else OUTER
        check(members(outer, signed) == expected_files, "unexpected FPK contents")
        if signed:
            signed_inventory(outer)
        for name in HOOKS:
            check(outer.getmember(name).mode & 0o111, f"non-executable {name}")
            inspect(name, read(outer, name), outer.getmember(name).mode, arch)
        check(read(outer, "cmd/main") == (HERE / "cmd/main").read_bytes(),
              "unexpected lifecycle script")
        manifest, payload = checked_manifest(outer)
        expected = dict(line.split("=", 1) for line in manifest_for(arch).decode().splitlines())
        check(manifest == expected, "changed manifest")
        check((manifest["appname"], manifest["version"], manifest["platform"],
               manifest["display_name"], manifest["desktop_applaunchname"]) ==
              ("heyplay", VERSION, TARGETS[arch][0], "HeyPlay", "heyplay.main"), "manifest")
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
                inspect(name, read(app, name), app.getmember(name).mode, arch)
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
    print(path.name, "verified", TARGETS[arch][1], "native package contents")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--inputs", type=Path, nargs=2, metavar=("PROGRAM", "RUNTIME"))
    parser.add_argument("--arch", choices=TARGETS, default="amd64")
    parser.add_argument("--signed", action="store_true")
    parser.add_argument("fpk", type=Path, nargs="?")
    parser.add_argument("--compare", type=Path, nargs=2, metavar=("PROGRAM", "RUNTIME"))
    args = parser.parse_args()
    if args.inputs:
        inputs(*args.inputs, arch=args.arch)
    else:
        suffix = "" if args.signed else "-debug"
        default = ROOT / f"dist/heyplay-{VERSION}-{TARGETS[args.arch][0]}{suffix}.fpk"
        verify(args.fpk or default, args.compare, args.arch, args.signed)
