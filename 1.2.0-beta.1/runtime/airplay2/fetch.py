#!/usr/bin/env python3
"""Download the listed source archives into a new local directory, verifying every digest."""
import csv, hashlib, pathlib, sys, urllib.request
dest = pathlib.Path(sys.argv[1])
dest.mkdir(exist_ok=False)
with pathlib.Path(__file__).with_name("ORIGINS.tsv").open() as data:
    for row in csv.DictReader(data, delimiter="\t"):
        name = row["File"]
        if pathlib.Path(name).name != name or not row["URL"].startswith(("https://codeload.github.com/", "https://snapshot.debian.org/file/")):
            raise ValueError(name)
        with urllib.request.urlopen(row["URL"], timeout=180) as response:
            blob = response.read()
        if hashlib.sha256(blob).hexdigest() != row["SHA256"]:
            raise ValueError("Incorrect SHA-256 for " + name)
        with (dest / name).open("xb") as output:
            output.write(blob)
        print(name)
