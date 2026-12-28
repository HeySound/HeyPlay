#!/usr/bin/env python3
"""Prepare a package-user fnOS project from an already verified local build."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys

BASE = Path(__file__).resolve().parents[1] / "packaging/receiver"
DESCRIPTION = ("原生适配飞牛 fnOS，无需 Docker。将手机音乐投送至 NAS 的 USB 音箱、USB DAC 或 3.5 mm 有源音箱。"
               "支持 AirPlay、DLNA 和小米妙播。AirPlay 2 及小爱音箱组合需要系统允许时钟端口，"
               "时钟不可用时默认回退到 AirPlay 1。仅用于可信局域网。")
CHANGES = ("新增小爱音箱组合与同步校准（实验性），优化原有配置恢复、AirPlay 兼容模式提示和音箱占用排查。")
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
    # Use only the isolated, unprivileged service body. Do not grant the
    # clock helper capabilities or change the system's low port settings.
    body = original.split("<<'HEYPLAY_SERVICE'\n", 1)[1].split("\nHEYPLAY_SERVICE\n", 1)[0]
    insertion = '        [ -x "$bin" ]'
    if body.count(insertion) != 1 or any(s in body for s in ("chown ", "setcap ", "setpriv ", "runuser ")):
        sys.exit("Review changes to cmd/main before building")
    main = "#!/bin/sh\nPATH=/usr/sbin:/usr/bin:/sbin:/bin\nexport PATH\n" + body.replace(insertion, GATEWAY + insertion)
    shutil.copytree(src, dest)
    (dest / "cmd/main").write_text(main)
    subprocess.run(["sh", "-n", str(dest / "cmd/main")], check=True)
    privilege = {"defaults": {"run-as": "package"}, "join-groups": ["audio"]}
    (dest / "config/privilege").write_text(json.dumps(privilege) + "\n")
    lines = ["desc=" + DESCRIPTION if line.startswith("desc=") else line for line in manifest.splitlines()]
    # The fnOS unified gateway used by the management UI needs 1.1.3100.
    # Preserve stricter requirements inherited from future community builds.
    minimum = (1, 1, 3100)
    for i, line in enumerate(lines):
        if line.startswith("os_min_version="):
            if tuple(map(int, line.split("=", 1)[1].split("."))) < minimum:
                lines[i] = "os_min_version=1.1.3100"
            break
    else:
        lines.append("os_min_version=1.1.3100")
    (dest / "manifest").write_text("\n".join(lines + ["changelog=" + CHANGES]) + "\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path)
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    prepare(args.project, args.out)
