#!/usr/bin/env python3
"""Check a signed community/store pair without installing or running either app."""

import argparse
import io
import json
from pathlib import Path
import runpy
import tarfile

SCRIPTS = Path(__file__).resolve().parent
COMMUNITY = runpy.run_path(str(SCRIPTS.parent / "packaging/receiver/verify.py"))
STORE = runpy.run_path(str(SCRIPTS / "store-project.py"))
check, read = COMMUNITY["check"], COMMUNITY["read"]


def compare(left, right, names, exceptions):
    for name in sorted(names):
        check(left.getmember(name).mode == right.getmember(name).mode,
              f"file mode differs between channels: {name}")
        if name not in exceptions:
            check(read(left, name) == read(right, name), f"channel mismatch: {name}")


def check_pair(community, store, arch):
    # Verify the community reference before comparing the two distributions.
    COMMUNITY["verify"](community, arch=arch, signed=True)
    with tarfile.open(community) as left, tarfile.open(store) as right:
        names = COMMUNITY["OUTER"] | COMMUNITY["SIGNATURE"]
        check(COMMUNITY["members"](right, signed=True) == names, "unexpected store FPK contents")
        COMMUNITY["signed_inventory"](right)
        # Compare developer.crt as well. fnOS itself checks trust and revocation.
        compare(left, right, names, {"manifest", "cmd/main", "config/privilege", "app.tgz",
                                    "META-INF/checksums.json", "META-INF/signature.json"})
        fields, payload = COMMUNITY["checked_manifest"](right)
        expected = STORE["store_manifest"](COMMUNITY["manifest_for"](arch).decode())
        check(fields == dict(line.split("=", 1) for line in expected.splitlines()),
              "unexpected store manifest or architecture")
        script = STORE["service_script"](read(left, "cmd/main").decode())
        check(read(right, "cmd/main") == script.encode(), "unexpected store service script")
        privilege = read(right, "config/privilege")
        check(json.loads(privilege) == STORE["PRIVILEGE"], "unexpected store permissions")

        with tarfile.open(fileobj=io.BytesIO(read(left, "app.tgz")), mode="r:gz") as a, \
                tarfile.open(fileobj=io.BytesIO(payload), mode="r:gz") as b:
            app = COMMUNITY["members"](a)
            check(COMMUNITY["members"](b) == app, "store app inventory differs")
            check(read(b, "config/privilege") == privilege, "permissions differ inside store app")
            compare(a, b, app, {"config/privilege"})
    print("HeyPlay", COMMUNITY["VERSION"], arch, "paired channels verified:",
          len(app) - 1, "identical app files, only declared channel differences")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--arch", required=True, choices=COMMUNITY["TARGETS"])
    parser.add_argument("community", type=Path)
    parser.add_argument("store", type=Path)
    args = parser.parse_args()
    check_pair(args.community, args.store, args.arch)
