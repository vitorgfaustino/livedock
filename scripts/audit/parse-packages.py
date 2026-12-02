#!/usr/bin/env python3
"""Gera inventario CSV a partir das saidas de pm/dumpsys package da Fase 01.

Somente leitura local; nao acessa o tablet.
"""
import csv
import re
import sys
from pathlib import Path

RAW = Path(sys.argv[1] if len(sys.argv) > 1 else "reports/baseline/raw")
OUT = Path(sys.argv[2] if len(sys.argv) > 2 else "reports/baseline/inventario-pacotes.csv")


def read_lines(name):
    return (RAW / name).read_text(errors="replace").splitlines()


def pkg_set(name):
    out = set()
    for line in read_lines(name):
        line = line.strip()
        if line.startswith("package:"):
            out.add(line.split(":", 1)[1])
    return out


system = pkg_set("40-pacotes-sistema.txt")
third = pkg_set("41-pacotes-terceiros.txt")
disabled = pkg_set("42-pacotes-desabilitados.txt")
enabled = pkg_set("43-pacotes-habilitados.txt")
paths = {}
for line in read_lines("44-pacotes-todos.txt"):
    line = line.strip()
    if line.startswith("package:"):
        body = line.split(":", 1)[1]
        if "=" in body:
            apk, name = body.rsplit("=", 1)
            paths[name] = apk

# Parse do dumpsys package
text = (RAW / "47-dumpsys-package.txt").read_text(errors="replace")
blocks = re.split(r"\n  Package \[", text)
info = {}
for b in blocks[1:]:
    name = b.split("]", 1)[0]
    if name in info:
        continue
    def grab(pattern):
        m = re.search(pattern, b)
        return m.group(1) if m else ""
    info[name] = {
        "version": grab(r"versionName=(\S+)"),
        "codePath": grab(r"codePath=(\S+)"),
        "userId": grab(r"userId=(\d+)"),
        "flags": grab(r"\n    flags=\[([^\]]*)\]"),
        "userLine": grab(r"\n    User 0: ([^\n]*)"),
    }

allpkgs = sorted(system | third | enabled | disabled)
with OUT.open("w", newline="") as fh:
    w = csv.writer(fh)
    w.writerow([
        "package", "origem", "habilitado_user0", "versao", "uid",
        "apk_path", "flags", "user0_state",
    ])
    for p in allpkgs:
        i = info.get(p, {})
        w.writerow([
            p,
            "sistema" if p in system else ("usuario" if p in third else "?"),
            "nao" if p in disabled else ("sim" if p in enabled else "?"),
            i.get("version", ""),
            i.get("userId", ""),
            paths.get(p, i.get("codePath", "")),
            i.get("flags", ""),
            i.get("userLine", ""),
        ])

print(f"{len(allpkgs)} pacotes -> {OUT}")
print(f"sistema={len(system)} usuario={len(third)} desabilitados={len(disabled)}")
