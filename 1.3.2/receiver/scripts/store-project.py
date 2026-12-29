#!/usr/bin/env python3
"""Prepare a package-user fnOS project from an already verified local build."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys

BASE = Path(__file__).resolve().parents[1] / "packaging/receiver"
STORE_NOTE = ("商店版以应用用户运行。AirPlay 2 及小爱音箱组合需要系统允许时钟端口，"
              "时钟不可用时默认回退到 AirPlay 1。")
GATEWAY = """        (
            cd -P "$TRIM_APPDEST" || exit 1
            [ "$PWD" != / ] && [ ! -L gateway ] || exit 1
            mkdir -p gateway && chmod 755 gateway || exit 1
            if [ ! -L heyplay.sock ]; then
                ln -s gateway/heyplay.sock heyplay.sock || exit 1
            fi
            [ "$(readlink heyplay.sock)" = gateway/heyplay.sock ] || exit 1
        ) || fail "无法创建飞牛网关入口"
"""


PRIVILEGE = {"defaults": {"run-as": "package"}, "join-groups": ["audio"]}


def service_script(original):
    # Use only the isolated, unprivileged service body. Do not grant the
    # clock helper capabilities or change the system's low port settings.
    body = original.split("<<'HEYPLAY_SERVICE'\n", 1)[1].split("\nHEYPLAY_SERVICE\n", 1)[0]
    insertion = '        [ -x "$bin" ]'
    if body.count(insertion) != 1 or any(s in body for s in ("chown ", "setcap ", "setpriv ", "runuser ")):
        sys.exit("Review changes to cmd/main before building")
    return "#!/bin/sh\nPATH=/usr/sbin:/usr/bin:/sbin:/bin\nexport PATH\n" + body.replace(insertion, GATEWAY + insertion)


def store_manifest(manifest):
    # One manifest owns the version, fnOS minimum and release notes. Only
    # the channel-specific permission disclosure differs between builds.
    lines = manifest.splitlines()
    fields = dict(line.split("=", 1) for line in lines)
    common, marker, _ = fields["desc"].partition("社区版")
    if (not marker or not fields.get("changelog") or
            tuple(map(int, fields["os_min_version"].split("."))) < (1, 1, 3100)):
        sys.exit("Review the shared manifest and gateway requirement")
    lines[lines.index("desc=" + fields["desc"])] = "desc=" + common + STORE_NOTE
    return "\n".join(lines) + "\n"


def prepare(src, dest):
    src, dest = src.resolve(), dest.resolve()
    if dest.exists() or src in dest.parents:
        sys.exit("Use a new output directory outside the input project")
    if any(p.is_symlink() or p.name == "META-INF" or p.suffix == ".fpk" for p in src.rglob("*")):
        sys.exit("Expected an unpacked project without signing material or links")
    manifest = (src / "manifest").read_text()
    if manifest not in [(BASE / "manifest").read_text().replace("platform=x86", "platform=" + a)
                        for a in ("x86", "arm")]:
        sys.exit("Unexpected project version or platform")
    original = (BASE / "cmd/main").read_text()
    if (src / "cmd/main").read_text() != original:
        sys.exit("Unexpected service script")
    main = service_script(original)
    metadata = store_manifest(manifest)
    shutil.copytree(src, dest)
    (dest / "cmd/main").write_text(main)
    subprocess.run(["sh", "-n", str(dest / "cmd/main")], check=True)
    (dest / "config/privilege").write_text(json.dumps(PRIVILEGE) + "\n")
    (dest / "manifest").write_text(metadata)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path)
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    prepare(args.project, args.out)
