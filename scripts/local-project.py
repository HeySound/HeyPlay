#!/usr/bin/env python3
"""Bundle a staged HeyPlay project for local packaging with official fnpack."""

import argparse
import gzip
import hashlib
import io
from pathlib import Path
import re
import runpy
import tarfile
import tempfile


ROOT = Path(__file__).resolve().parents[1]
PACKAGE = ROOT / "packaging/receiver"
VERIFY = runpy.run_path(str(PACKAGE / "verify.py"))
NOTICE = "THIRD-PARTY-GO.txt"
EXEC = VERIFY["HOOKS"] | {"app/heyplay", "app/runtime/bin/heyplay-group", "app/runtime/bin/heyplay-aac", "app/runtime/bin/ffmpeg", "app/runtime/bin/ffmpeg.real", "app/runtime/bin/nqptp", "app/runtime/bin/shairport-sync", "app/runtime/bin/shairport-sync.real"}

# This is the only helper in the archive. Only files in the verified inventory
# are copied to the temporary project. No private key or fnpack is bundled.
BUILD = r'''#!/usr/bin/env python3
"""在 macOS 或 Linux 上校验 HeyPlay 工程，使用官方 fnpack 本地打包。"""

import argparse
import hashlib
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile


ROOT = Path(__file__).resolve().parent
STEM = "@STEM@"


def verify(dest):
    inventory = (ROOT / "SHA256SUMS").read_bytes()
    if hashlib.sha256(inventory).hexdigest() != "@DIGEST@":
        raise SystemExit("清单与构建脚本不匹配。请从同一份归档重新解压。")
    expected = set()
    for line in inventory.decode("utf-8").splitlines():
        checksum, name = line.split("  ", 1)
        source = ROOT / name
        if source.resolve() != source or not source.is_file():
            raise SystemExit("文件缺失或包含符号链接：" + name)
        data = source.read_bytes()
        if hashlib.sha256(data).hexdigest() != checksum:
            raise SystemExit("文件校验失败：" + name)
        if name.startswith("heyplay/"):
            expected.add(source)
            if dest:
                target = dest / name
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_bytes(data)
                executable = name.startswith("heyplay/cmd/") or name in (
                    "heyplay/app/heyplay", "heyplay/app/runtime/bin/heyplay-group", "heyplay/app/runtime/bin/heyplay-aac", "heyplay/app/runtime/bin/ffmpeg", "heyplay/app/runtime/bin/ffmpeg.real",
                    "heyplay/app/runtime/bin/nqptp", "heyplay/app/runtime/bin/shairport-sync", "heyplay/app/runtime/bin/shairport-sync.real")
                target.chmod(0o755 if executable else 0o644)
    for path in (ROOT / "heyplay").rglob("*"):
        if path.is_symlink() or not (path.is_dir() or path in expected):
            raise SystemExit("工程中存在额外文件。请重新解压到空目录，避免混入本机配置。")
    print("HeyPlay 工程已校验，共 %d 个应用文件。" % len(expected), flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    flags = parser.add_mutually_exclusive_group()
    flags.add_argument("--check", action="store_true", help="只校验文件，不调用 fnpack")
    flags.add_argument("--debug", action="store_true", help="仅在开发机本地调试，生成未签名包，禁止分发或上架")
    parser.add_argument("--fnpack", default="fnpack", help="官方 fnpack 的路径，默认从 PATH 查找")
    args = parser.parse_args()
    if args.check:
        verify(None)
        return
    binary = shutil.which(args.fnpack)
    if not binary:
        raise SystemExit("找不到官方 fnpack。请阅读 README.md，或使用 --fnpack 指定路径。")
    tool = str(Path(binary).resolve())
    mode = "local-debug" if args.debug else "signed"
    out = ROOT / "out"
    if out.is_symlink():
        raise SystemExit("输出目录不能使用符号链接。")
    out.mkdir(exist_ok=True)
    result = out / (STEM + "-" + mode + ".fpk")
    digest = out / (result.name + ".sha256")
    if any(p.exists() or p.is_symlink() for p in (result, digest)):
        raise SystemExit("为保留已有文件，请先移走 out 目录中的同名包和校验文件。")
    with tempfile.TemporaryDirectory(dir=out) as tmp:
        verify(Path(tmp))
        project = Path(tmp) / "heyplay"
        for folder in ("wizard", "app/server", "app/www"):
            (project / folder).mkdir(exist_ok=True)
        cmd = [tool, "build"]
        if args.debug:
            print("仅限本地调试。此包未签名，请勿分发或上架。", flush=True)
            cmd.append("--nosign")
        else:
            status = subprocess.run([tool, "cert", "status"], cwd=project,
                                    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            if status.returncode:
                raise SystemExit("无法确认本机签名配置。请查看 fnpack cert status 与 README.md。")
        if subprocess.run(cmd, cwd=project).returncode:
            raise SystemExit("fnpack 打包失败。请检查工具版本和签名配置。")
        packages = list(project.glob("*.fpk"))
        if len(packages) != 1 or not packages[0].is_file() or packages[0].is_symlink():
            raise SystemExit("没有找到唯一的 fnpack 输出文件。")
        package = packages[0]
        if not args.debug:
            # Presence only. Trust, ownership and revocation checks belong to fnOS.
            with tarfile.open(package) as archive:
                files = {m.name for m in archive if m.isfile() and m.size > 0}
            required = {"META-INF/signature.json", "META-INF/checksums.json", "META-INF/developer.crt"}
            if not required <= files:
                raise SystemExit("缺少签名材料，未导出安装包。请检查官方 fnpack 和证书。")
        checksum = hashlib.sha256(package.read_bytes()).hexdigest()
        package.rename(result)
        digest.write_text(checksum + "  " + result.name + "\n", encoding="utf-8")
        print(result)
        print("SHA-256", checksum)


if __name__ == "__main__":
    main()
'''


def project_files(stage, arch):
    check = VERIFY["check"]
    check(not stage.is_symlink() and stage.is_dir(), "expected a fnpack project directory")
    required = (VERIFY["OUTER"] - {"app.tgz"}) | {
        "app/" + name for name in VERIFY["APP"] - VERIFY["CONFIG"]
    }
    refs = {name: PACKAGE / name for name in ("cmd/main", "app/ui/config", *VERIFY["CONFIG"])}
    refs.update({"app/COPYING": ROOT / "lab/miair/COPYING",
                 "app/LICENSE.material": PACKAGE / "LICENSE.material",
                 "app/LICENSE.ios27": PACKAGE / "LICENSE.ios27"})
    for size, icon in ((64, "ICON.PNG"), (256, "ICON_256.PNG")):
        refs[icon] = refs[f"app/ui/images/icon_{size}.png"] = PACKAGE / "icons" / icon
    files = {}
    for path in sorted(stage.rglob("*")):
        name = path.relative_to(stage).as_posix()
        VERIFY["safe_path"](name)
        check(not path.is_symlink() and (path.is_dir() or path.is_file()), "invalid project entry")
        if path.is_dir():
            continue
        check(name in required or re.fullmatch(
            r"app/runtime/(bin/(?:(?:ffmpeg|shairport-sync)(?:\.real)?|nqptp|heyplay-(?:group|aac))|lib/lib[\w.-]+\.so\.\d+|licenses/[\w.+-]+|share/alsa/[\w.+/-]+\.conf)",
            name), "unexpected project file " + name)
        data = path.read_bytes()
        if name == "manifest":
            check(data == VERIFY["manifest_for"](arch), "unexpected version or platform")
        VERIFY["inspect"](name[4:] if name.startswith("app/") else name, data, path.stat().st_mode, arch)
        if name in refs:
            check(data == refs[name].read_bytes(), "stale project file " + name)
        if name in EXEC:
            check(path.stat().st_mode & 0o111, "expected executable " + name)
        files["heyplay/" + name] = data
    for name in required | EXEC | {"app/runtime/share/alsa/alsa.conf", "app/runtime/licenses/README.txt","app/runtime/licenses/HeyPlay-Group-source.tar.gz","app/runtime/licenses/Group-AGPL.txt"}:
        check("heyplay/" + name in files, "missing project file " + name)
    check((stage / "wizard").is_dir(), "missing wizard directory")
    return files


def pack(archive, folder, files):
    dirs = {"heyplay/wizard", "heyplay/app/server", "heyplay/app/www"}
    for name in files:
        dirs.update(p.as_posix() for p in Path(name).parents if p != Path("."))
    with archive.open("wb") as raw, gzip.GzipFile(fileobj=raw, filename="", mode="wb", mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as bundle:
            for name in sorted(dirs | files.keys()):
                entry = tarfile.TarInfo(folder + "/" + name)
                if name in dirs:
                    entry.type = tarfile.DIRTYPE
                    entry.mode = 0o755
                    bundle.addfile(entry)
                else:
                    entry.mode = 0o755 if name == "build.py" or name[8:] in EXEC else 0o644
                    entry.size = len(files[name])
                    bundle.addfile(entry, io.BytesIO(files[name]))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("stage", type=Path, help="clean fnpack project before running fnpack build")
    parser.add_argument("destination", type=Path)
    parser.add_argument("--notices", required=True, type=Path, help=NOTICE)
    args = parser.parse_args()
    manifest = args.stage / "manifest"
    if manifest.is_symlink() or not manifest.is_file():
        parser.error("expected a project manifest")
    arch = next((a for a in VERIFY["TARGETS"] if manifest.read_bytes() == VERIFY["manifest_for"](a)), None)
    if not arch:
        parser.error("unexpected project metadata")
    files = project_files(args.stage, arch)
    stem = f'HeyPlay-{VERIFY["VERSION"]}-{VERIFY["TARGETS"][arch][1]}'
    folder = stem + "-fnpack-project"
    instructions = (ROOT / "docs/local-build.md").read_text(encoding="utf-8")
    version = VERIFY["VERSION"]
    VERIFY["check"](instructions.startswith(f"# HeyPlay {version} ·") and
                    f'project="HeyPlay-{version}-${{arch}}-fnpack-project"' in instructions,
                    "packaging guide version differs from manifest")
    files["README.md"] = instructions.encode()
    if args.notices.is_symlink() or not args.notices.is_file() or args.notices.name != NOTICE:
        parser.error("expected a regular " + NOTICE)
    files[NOTICE] = args.notices.read_bytes()
    VERIFY["inspect"](NOTICE, files[NOTICE], 0o644)
    VERIFY["check"](files[NOTICE].startswith(b"HeyPlay / Go receiver\n"), "unexpected notices file")
    inventory = "".join(f"{hashlib.sha256(files[name]).hexdigest()}  {name}\n" for name in sorted(files))
    files["SHA256SUMS"] = inventory.encode()
    manifest_hash = hashlib.sha256(files["SHA256SUMS"]).hexdigest()
    files["build.py"] = BUILD.replace("@STEM@", stem).replace("@DIGEST@", manifest_hash).encode()
    args.destination.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=args.destination) as tmp:
        archive = Path(tmp) / (folder + ".tar.gz")
        pack(archive, folder, files)
        checksum = hashlib.sha256(archive.read_bytes()).hexdigest()
        summary = Path(tmp) / (archive.name + ".sha256")
        summary.write_text(f"{checksum}  {archive.name}\n", encoding="utf-8")
        for item in (archive, summary):
            item.replace(args.destination / item.name)
        print(checksum, archive.name)


if __name__ == "__main__":
    main()
