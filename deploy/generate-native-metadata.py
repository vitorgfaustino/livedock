"""Inventory of the files and compatibility policy inside a native bundle."""

import hashlib
import json
import sys
from pathlib import Path


def main():
    root, arch, version, commit = sys.argv[1:]
    root = Path(root)
    files = {}
    for file in sorted(root.rglob("*")):
        if file.is_file():
            with file.open("rb") as handle:
                files[file.relative_to(root).as_posix()] = {
                    "sha256": hashlib.file_digest(handle, "sha256").hexdigest(),
                    "size_bytes": file.stat().st_size,
                }
    metadata = {
        "format": 1,
        "architecture": arch,
        "version": version,
        "commit": commit,
        "server": version,
        "watchdog": version,
        "mediamtx": "1.21.4",
        "schema": 9,
        "files": files,
    }
    (root / "NATIVE.json").write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
