#!/usr/bin/env python3
"""Generate a small CycloneDX 1.5 SBOM for one LiveDock bundle."""

import hashlib
import json
import os
import re
import sys
from datetime import datetime, timezone
from pathlib import Path


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def go_components(go_mod: Path):
    components = []
    text = go_mod.read_text(encoding="utf-8")
    for block in re.findall(r"require\s*\((.*?)\)", text, re.S):
        for line in block.splitlines():
            line = line.split("//", 1)[0].strip()
            if not line:
                continue
            parts = line.split()
            if len(parts) >= 2:
                components.append((parts[0], parts[1]))
    for line in text.splitlines():
        match = re.match(r"^require\s+(\S+)\s+(\S+)$", line.strip())
        if match:
            components.append((match.group(1), match.group(2)))
    return components


def main() -> int:
    if len(sys.argv) != 10:
        print(
            "usage: generate-sbom.py OUTPUT ARCH VERSION SERVER_BINARY MEDIAMTX_BINARY GO_MOD "
            "VERIFY_RELEASE_BINARY ADMIN_BINARY WATCHDOG_BINARY",
            file=sys.stderr,
        )
        return 2
    output, arch, version, server, mediamtx, go_mod = sys.argv[1:7]
    extras = sys.argv[7:]
    components = []

    def add_binary(name, path, purl, component_version=version):
        binary = Path(path)
        components.append(
            {
                "type": "application",
                "bom-ref": f"{name}@{component_version}",
                "name": name,
                "version": component_version,
                "hashes": [{"alg": "SHA-256", "content": sha256(binary)}],
                "purl": purl,
            }
        )

    add_binary(
        "livedock-server",
        server,
        f"pkg:golang/github.com/livedock/livedock/server@{version}?arch={arch}",
    )
    add_binary(
        "mediamtx",
        mediamtx,
        "pkg:github/bluenviron/mediamtx@v1.21.4",
        "1.21.4",
    )
    components[-1]["licenses"] = [{"license": {"id": "MIT"}}]

    for name, path in zip(("livedock-verify-release", "livedock-admin", "livedock-watchdog"), extras):
        add_binary(
            name,
            path,
            f"pkg:golang/github.com/livedock/livedock/server/cmd/{name}@{version}?arch={arch}",
        )

    for module, module_version in go_components(Path(go_mod)):
        components.append(
            {
                "type": "library",
                "bom-ref": f"{module}@{module_version}",
                "name": module,
                "version": module_version,
                "purl": f"pkg:golang/{module}@{module_version}",
            }
        )

    bom = {
        "bomFormat": "CycloneDX",
        "specVersion": "1.5",
        "version": 1,
        "metadata": {
            "timestamp": datetime.fromtimestamp(int(os.environ.get("SOURCE_DATE_EPOCH", "0")) or datetime.now(timezone.utc).timestamp(), timezone.utc).isoformat(),
            "tools": [{"name": "deploy/generate-sbom.py"}],
            "component": {
                "type": "application",
                "name": "livedock-bundle",
                "version": version,
                "properties": [
                    {"name": "livedock:bundle:arch", "value": arch},
                    {"name": "livedock:bundle:version", "value": version},
                ],
            },
        },
        "components": components,
    }
    Path(output).write_text(json.dumps(bom, indent=2) + "\n", encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
