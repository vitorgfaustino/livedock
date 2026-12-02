#!/usr/bin/env python3
"""Create a deterministic transfer tarball for an owner-signed release set."""

from __future__ import annotations

import gzip
import sys
import tarfile
from pathlib import Path


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: pack-release-set.py RELEASE_SET_DIR OUTPUT.tar.gz", file=sys.stderr)
        return 2
    source = Path(sys.argv[1]).resolve()
    output = Path(sys.argv[2]).resolve()
    if not source.is_dir():
        print(f"release set not found: {source}", file=sys.stderr)
        return 2
    if output == source or source in output.parents:
        print("output must be outside the release set", file=sys.stderr)
        return 2
    output.parent.mkdir(parents=True, exist_ok=True)
    files = sorted(path for path in source.rglob("*") if path.is_file() and not path.is_symlink())
    with output.open("wb") as raw:
        with gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w", format=tarfile.GNU_FORMAT) as archive:
                for path in files:
                    relative = path.relative_to(source)
                    info = archive.gettarinfo(str(path), arcname=f"{source.name}/{relative.as_posix()}")
                    info.uid = 0
                    info.gid = 0
                    info.uname = ""
                    info.gname = ""
                    info.mtime = 0
                    info.mode = 0o755 if path.stat().st_mode & 0o111 else 0o644
                    with path.open("rb") as handle:
                        archive.addfile(info, handle)
    print(output)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
