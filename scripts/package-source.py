#!/usr/bin/env python3
"""Assemble receiver sources and notices. Verify clean builds against release binaries."""

import argparse
from datetime import date
import gzip
import hashlib
import io
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
LAB = ROOT / "lab/miair"
PACKAGE = ROOT / "packaging/receiver"
BINARY = "heyplay-receiver-linux-amd64"
ARM_BINARY = "heyplay-receiver-linux-arm64"
PIN = "78b830eb9e62003dfe1fe615a04c93cef807c2ae"
BASE = "https://github.com/BearHero520/miair-plus"
EXTERNAL = "internal/airplay/airport.go"
DIGEST = "2d7910f92ef0162df921c4be11553026290be5f022ed1304a5120799f08d75d7"
URL = f"https://raw.githubusercontent.com/BearHero520/miair-plus/{PIN}/{EXTERNAL}"
NOTICE = "THIRD-PARTY-GO.txt"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify(ok, reason):
    if not ok:
        raise ValueError(reason)


def run(folder, *cmd):
    return subprocess.check_output(cmd, cwd=folder).decode().strip()


def copy(src, dst):
    verify(src.is_file() and not src.is_symlink(), f"bad input {src}")
    dst.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(src, dst)


def assemble(upstream, temp, tree):
    # Only use the pinned commit. The working copy may contain unrelated changes.
    verify(run(upstream, "git", "rev-parse", "v2.2.0^{commit}") == PIN, "unexpected upstream tag")
    original = temp / "original"
    original.mkdir()
    snapshot = subprocess.check_output(["git", "archive", "--format=tar", PIN], cwd=upstream)
    with tarfile.open(fileobj=io.BytesIO(snapshot)) as archive:
        for item in archive:
            if not item.name.startswith("internal/") and item.name not in (
                    "LICENSE", "UPSTREAM.md", "go.mod", "go.sum"):
                continue
            verify(".." not in Path(item.name).parts and (item.isfile() or item.isdir()),
                   f"bad upstream entry {item.name}")
            if item.isfile():
                target = original / item.name
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_bytes(archive.extractfile(item).read())
    verify(sha(original / EXTERNAL) == DIGEST, "unexpected protocol file")
    verify(sha(original / "LICENSE") == sha(LAB / "COPYING"), "upstream license changed")
    for name in ("output", "bridge", "timing", "seek"):
        run(original, "git", "apply", str(LAB / f"{name}.patch"))
    for name in ("go.mod", "go.sum"):
        copy(original / name, tree / name)
    for name in ("airplay", "airplay2", "config", "diagnostics", "dlna", "localaudio", "media", "miplay"):
        shutil.copytree(original / "internal" / name, tree / "internal" / name)
    for name in ("flvaudio/extract.go", "output/port.go"):
        copy(ROOT / "internal" / name, tree / "internal" / name)
    for name in ("panel", "group", "group_stream", "group_test", "audio", "ap2", "handoff_test", "volume", "volume_test", "tone", "tone_test", "microphone", "stack", "preferences", "music", "bluetooth_probe", "bluetooth_probe_test",
                 "routing", "routing_test", "groupcheck_test", "multistack_test"):
        copy(LAB / f"{name}.go.txt", tree / "receiver" / f"{name}.go")
    for name in ("panel.html", "symbols.html"):
        copy(LAB / name, tree / "receiver" / name)
    copy(PACKAGE / "icons/heyplay.svg", tree / "receiver/heyplay.svg")
    for name, path in {
        "dlna_hook": "internal/dlna/heyplay_local",
        "audio_hook": "internal/localaudio/heyplay_output",
        "local_test": "internal/localaudio/heyplay_test",
        "position_test": "internal/localaudio/heyplay_position_test",
        "air2_test": "internal/airplay2/heyplay_test",
        "bridge_test": "internal/airplay2/bridge_test",
        "mi_bridge_test": "internal/miplay/heyplay_test",
        "receiver": "receiver/main",
        "receiver_test": "receiver/main_test",
        "music_test": "receiver/music_test",
    }.items():
        copy(LAB / f"{name}.go.txt", tree / f"{path}.go")
    for name in ("miplay", "wfd", "position", "music", "handoff"):
        run(tree, "git", "apply", str(LAB / f"{name}.patch"))
    verify(sha(tree / EXTERNAL) == DIGEST, "external protocol file must remain unmodified")
    with (tree / "go.sum").open("ab") as sums:
        sums.write((LAB / "microphone.sum").read_bytes())
    run(tree, "go", "mod", "edit", "-require=github.com/ebitengine/purego@v0.11.3")
    run(tree, "go", "mod", "download")
    run(tree, "go", "mod", "verify")
    run(tree, "go", "mod", "vendor")
    (tree / EXTERNAL).unlink()
    copy(original / "LICENSE", tree / "COPYING")
    copy(original / "UPSTREAM.md", tree / "UPSTREAM-MIAIR.md")
    for name in ("COPYING", "runtime.py"):
        copy(LAB / name, tree / "lab/miair" / name)
    for name in ("LICENSE.ios27", "LICENSE.material", "build.sh", "verify.py", "app/ui/config",
                 "config/privilege", "config/resource", "cmd/main", "manifest",
                 "icons/ICON.PNG", "icons/ICON_256.PNG", "icons/heyplay.svg", "icons/render.cjs"):
        copy(PACKAGE / name, tree / "packaging/receiver" / name)


def notices(tree, goversion):
    goroot = Path(run(tree, "go", "env", "GOROOT"))
    lines = ["HeyPlay / Go receiver", f"MiAir Plus v2.2.0 · {BASE}/tree/{PIN}",
             "Receiver and modifications by HeySound contributors, GPL-3.0. See COPYING.",
             "Panel artwork and styles: see packaging/receiver/LICENSE.material and LICENSE.ios27.",
             "Separate native runtime notices travel with the FFmpeg / ALSA / Shairport Sync / NQPTP distribution.", ""]

    def add(directory, title):
        lines.append(f"--- {title} ---")
        verify((directory / "LICENSE").is_file(), f"missing license for {title}")
        for name in ("LICENSE", "COPYRIGHT", "NOTICE", "PATENTS"):
            path = directory / name
            if path.is_file():
                lines.extend((name, path.read_text(encoding="utf-8").rstrip(), ""))

    add(goroot, f"Go runtime and standard library {goversion} · https://go.dev/")
    for path, label in [(goroot / "src/vendor", "Go standard library"), (tree / "vendor", "receiver")]:
        for line in (path / "modules.txt").read_text().splitlines():
            if line.startswith("# "):
                module = path / line.split()[1]
                if module.is_dir():  # go.mod can also list unused modules
                    add(module, f"{label} · {line[2:]}")
    (tree / NOTICE).write_text("\n".join(lines), encoding="utf-8")


RESTORE = f'''#!/usr/bin/env python3
"""Recover the pinned, unmodified AirPort protocol file. Never print its contents."""
import hashlib
from pathlib import Path
import subprocess
import sys

target = Path(__file__).resolve().parent / "{EXTERNAL}"
if len(sys.argv) > 2:
    sys.exit("usage: python3 restore.py [path-to-miair-plus]")
if target.is_symlink():
    sys.exit("unexpected symlink at " + str(target))
if target.exists():
    data = target.read_bytes()
elif len(sys.argv) == 2:
    source = Path(sys.argv[1]).resolve()
    local = source / "{EXTERNAL}"
    if (source / ".git").exists() or (source / "HEAD").is_file():
        data = subprocess.check_output(["git", "show", "{PIN}:{EXTERNAL}"], cwd=source)
    else:
        data = local.read_bytes()
else:
    data = subprocess.check_output(["curl", "--fail", "--silent", "--show-error",
                                   "--max-time", "60", "--proto", "=https", "{URL}"])
if hashlib.sha256(data).hexdigest() != "{DIGEST}":
    sys.exit("SHA-256 mismatch for {EXTERNAL}. No changes made.")
if not target.exists():
    with target.open("xb") as stream:
        stream.write(data)
'''

BUILD = f'''#!/bin/sh
set -eu
if [ "$#" -gt 0 ]; then
    mirror=$(cd "$1" && pwd)
    shift
    set -- "$mirror" "$@"
fi
cd "$(dirname "$0")"
python3 restore.py "$@"
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' GOENV=off
case "${{HEYPLAY_ARCH:-amd64}}" in
    amd64) export GOARCH=amd64 GOAMD64=v1 ;;
    arm64) export GOARCH=arm64 GOARM64=v8.0 ;;
    *) echo 'HEYPLAY_ARCH must be amd64 or arm64' >&2; exit 2 ;;
esac
GOOS=linux CGO_ENABLED=0 go build \\
    -mod=vendor -trimpath -buildvcs=false -ldflags="-s -w" -o "heyplay-receiver-linux-$GOARCH" ./receiver
'''


def describe(tree, version, goversion, binary_hash, arm_hash, changed):
    arm_digest = f"ARM64 接收器 SHA-256 为 `{arm_hash}`。" if arm_hash else ""
    readme = f"""# HeyPlay {version} · x86_64 与 ARM64 接收器源码

HeySound contributors 于 {changed} 修改 MiAir Plus v2.2.0。接收器及本次修改按
[GPL-3.0](COPYING) 发布。第三方库、图标和界面样式保留各自许可。
本包为实际参与构建的裁剪源码树，附 Go vendor 依赖、面板、安装与打包脚本。
需要单独取回的唯一 Go 源文件是 [{EXTERNAL}]({URL})。

## 编译

使用 {goversion}、Python 3 和 curl。在解压后的根目录执行以下命令。
首次构建自动下载并校验上述文件，Go 依赖直接取自 vendor。

```sh
./build.sh
shasum -a 256 {BINARY}
```

x86_64 接收器 SHA-256 为 `{binary_hash}`。{arm_digest}
如需 ARM64，执行 `HEYPLAY_ARCH=arm64 ./build.sh`，再校验 `{ARM_BINARY}`。这些值只校验接收器程序。

离线构建时，将包含固定提交的 MiAir Plus Git 镜像或 v2.2.0 归档解压目录传给构建脚本。

```sh
./build.sh /path/to/miair-plus
```

上游固定提交为 [{PIN}]({BASE}/tree/{PIN})。
[未改动的协议文件]({URL})含上游公开的 AirPort 协议互操作常量，
见 [MiAir Plus 原始说明](UPSTREAM-MIAIR.md)。该文件未内嵌在此压缩包中。
可从[固定版本归档]({BASE}/archive/{PIN}.tar.gz)中取得。
无论来源，restore.py 均会核对 SHA-256 `{DIGEST}`，不覆盖已有改动。
若要修改此文件，先通过 restore.py 恢复原版，再自行执行 build.sh 中的 go build 命令。

在支持 race 的宿主机上完成恢复后，可运行本地检查。

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
go test -mod=vendor -race ./receiver
go run -mod=vendor ./receiver -mode check-all
```

## 来源和改动

* [MiAir Plus v2.2.0]({BASE}/tree/{PIN}) 的 internal 包提供接收协议与媒体处理。
  MiAir Next 与 MiAir 的来源说明、UPnP SCPD 文件来历见 UPSTREAM-MIAIR.md。
  该文件描述原始上游整体发行物。HeyPlay 未打包上游服务器、云端账号、原始网页。
* HeyPlay 添加 receiver 入口、面板、权限与偏好管理、协议开关、蓝牙环境检测、
  internal/output、internal/flvaudio，并修改媒体输出、流转接、进度处理和协议集成。
* [Go 依赖与许可]({NOTICE})、[图形许可](packaging/receiver/LICENSE.material)、
  [界面样式许可](packaging/receiver/LICENSE.ios27)。各依赖版本见 vendor/modules.txt。
* FFmpeg、ALSA 和 AirPlay 2 运行库资料见[构建目录](https://github.com/HeySound/HeyPlay/tree/sources/{version}/runtime)。FPK 打包需安装 fnpack，
  准备与本版匹配的 x86 运行库目录，再运行
  `bash packaging/receiver/build.sh ./{BINARY} /path/to/runtime`。
  ARM64 需准备对应架构的运行库，执行
  `HEYPLAY_ARCH=arm64 bash packaging/receiver/build.sh ./{ARM_BINARY} /path/to/runtime`。
"""
    for name, data in (("README.md", readme), ("restore.py", RESTORE), ("build.sh", BUILD)):
        (tree / name).write_text(data, encoding="utf-8")


def pack(tree, archive):
    # Reproducible headers with no user name, host paths, local Git metadata or credentials.
    sensitive = re.compile(rb"-----BEGIN [^-\n]*PRIVATE KEY|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_|"
                           rb"/Users/|\.fnos\.net|AKIA[A-Z0-9]{16}")
    with archive.open("wb") as raw, gzip.GzipFile(fileobj=raw, filename="", mode="wb", mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as bundle:
            for path in sorted(tree.rglob("*")):
                verify(not path.is_symlink(), f"unexpected link {path}")
                if path.is_dir():
                    continue
                name = path.relative_to(tree)
                if name.parts[0] == "vendor" and name.name in {".gitignore", ".travis.yml", ".codecov.yml"}:
                    continue
                verify(path.is_file() and not any(p.startswith(".") for p in name.parts)
                       and path.suffix.lower() not in {".pem", ".key", ".log", ".pfx", ".p12"}
                       and str(name) != EXTERNAL, f"unexpected source entry {name}")
                data = path.read_bytes()
                verify(not sensitive.search(data), f"review possible private information in {name}")
                member = tarfile.TarInfo(f"{tree.name}/{name.as_posix()}")
                member.mode = 0o755 if path.suffix in {".sh", ".py"} or name.name == "main" else 0o644
                member.size = len(data)
                bundle.addfile(member, io.BytesIO(data))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("upstream", type=Path, help="MiAir Plus Git clone containing v2.2.0")
    parser.add_argument("destination", type=Path, help="directory for source archive and notices")
    parser.add_argument("--binary", type=Path, default=ROOT / "dist" / BINARY)
    parser.add_argument("--arm-binary", type=Path, help="also verify the ARM64 receiver from app-both")
    parser.add_argument("--date", type=date.fromisoformat, default=date.today(), help="modification date (YYYY-MM-DD)")
    args = parser.parse_args()
    os.environ.update(GOWORK="off", GOTOOLCHAIN="local", GOENV="off", GOFLAGS="", GIT_NO_REPLACE_OBJECTS="1")
    verify(args.binary.is_file(), "first build the receiver with lab/miair/run.sh <upstream> app-x86")
    version = re.search(r"^version=(\d+\.\d+\.\d+(?:-\d+)?)$", (PACKAGE / "manifest").read_text(), re.M)[1]
    # The fnOS revision orders upgrades from Beta 1. The GitHub tag uses SemVer.
    target = args.destination.resolve()
    target.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=target) as work:
        temp = Path(work)
        tree = temp / f"HeyPlay-{version}-source"
        goversion = run(ROOT, "go", "env", "GOVERSION")
        assemble(args.upstream.resolve(), temp, tree)
        notices(tree, goversion)
        # A concurrent build may replace dist/ while the archive is verified.
        # Use the same digest in the README and the clean rebuild check.
        binary_hash = sha(args.binary)
        arm_hash = sha(args.arm_binary) if args.arm_binary else None
        describe(tree, version, goversion, binary_hash, arm_hash, args.date)
        archive = temp / f"{tree.name}.tar.gz"
        pack(tree, archive)
        check = temp / "replay"
        check.mkdir()
        run(check, "tar", "xzf", str(archive))
        replay = check / tree.name
        run(replay, "env", "HEYPLAY_ARCH=amd64", "sh", "build.sh", str(args.upstream.resolve()))
        verify(sha(replay / BINARY) == binary_hash == sha(args.binary),
               "binary mismatch. Build app-x86 using the same Go version, sources and -mod=vendor.")
        print("Verified linux/amd64 receiver SHA-256", binary_hash)
        if args.arm_binary:
            run(replay, "env", "HEYPLAY_ARCH=arm64", "sh", "build.sh", str(args.upstream.resolve()))
            verify(sha(replay / ARM_BINARY) == arm_hash == sha(args.arm_binary),
                   "ARM64 binary mismatch. Rebuild with app-both before packaging.")
            print("Verified linux/arm64 receiver SHA-256", arm_hash)
        for path in (tree / NOTICE, archive):
            print(sha(path), path.name)
            path.replace(target / path.name)


if __name__ == "__main__":
    main()
