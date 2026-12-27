"""Check both fnpack archives in memory. Do not execute packaged binaries."""
import argparse
import io
import json
import tarfile
from pathlib import Path

root = Path(__file__).resolve().parent.parent
hooks = {"cmd/main"} | {
    f"cmd/{op}_{stage}"
    for op in ("config", "install", "uninstall", "upgrade")
    for stage in ("init", "callback")
}
expected = hooks | {"manifest", "app.tgz", "ICON.PNG", "ICON_256.PNG",
                    "config/resource", "config/privilege"}
assets = {"ui/config", "ui/images/icon_64.png", "ui/images/icon_256.png",
          "heyplaycheck", "config/resource", "config/privilege"}


def members(archive):
    assert all(item.isfile() or item.isdir() for item in archive)
    names = [item.name for item in archive if item.isfile()]
    assert len(set(names)) == len(names)
    return set(names)


parser = argparse.ArgumentParser()
parser.add_argument("platform", nargs="?", choices=["x86", "arm", "both"], default="both")
parser.add_argument("--lab", action="store_true")
args = parser.parse_args()
if args.lab and args.platform != "x86":
    parser.error("the receiver lab targets x86 only")
version = "0.2.0" if args.lab else "0.1.0"
if args.lab:
    assets.update({"receiver-check", "COPYING"})

for platform, machine in [("x86", 62), ("arm", 183)]:
    if args.platform not in ("both", platform):
        continue
    path = root / "dist" / f"heyplaycheck-{version}-{platform}-debug.fpk"
    with tarfile.open(path) as outer:
        assert members(outer) == expected
        for hook in hooks:
            assert outer.getmember(hook).mode & 0o111
        manifest = dict(
            map(str.strip, line.split("=", 1))
            for line in outer.extractfile("manifest").read().decode().splitlines()
        )
        assert manifest["platform"] == platform
        assert manifest["appname"] == "heyplaycheck"
        assert manifest["version"] == version
        assert outer.extractfile("cmd/main").read() == (root / "packaging/cmd/main").read_bytes()
        content = io.BytesIO(outer.extractfile("app.tgz").read())
        with tarfile.open(fileobj=content, mode="r:gz") as app:
            assert members(app) == assets
            for archive in (outer, app):
                assert json.load(archive.extractfile("config/resource")) == {}
                assert json.load(archive.extractfile("config/privilege")) == {
                    "defaults": {"run-as": "package"}, "join-groups": ["audio"]}
            ui = json.load(app.extractfile("ui/config"))[".url"][manifest["desktop_applaunchname"]]
            assert ui["allUsers"] is False and ui["gatewaySocket"] == "check.sock"
            assert ui["gatewayPrefix"] == ui["url"] == "/app/heyplaycheck"
            header = app.extractfile("heyplaycheck").read(20)
            assert header[:6] == b"\x7fELF\x02\x01"
            assert int.from_bytes(header[18:20], "little") == machine
            assert app.getmember("heyplaycheck").mode & 0o111
            if args.lab:
                data = app.extractfile("receiver-check").read()
                assert data == (root / "dist/heyplay-lab-linux-amd64").read_bytes()
                assert data[:6] == b"\x7fELF\x02\x01"
                assert int.from_bytes(data[18:20], "little") == machine
                assert app.getmember("receiver-check").mode & 0o111
                assert app.extractfile("COPYING").read() == (root / "lab/miair/COPYING").read_bytes()
            print(path.name, "OK")
