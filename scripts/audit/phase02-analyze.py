#!/usr/bin/env python3
"""Analisa os snapshots da Fase 02 e gera CSV/JSON/Markdown.

Uso: python3 scripts/audit/phase02-analyze.py
Le reports/phase02/{pre-state,tests/after-A,tests/after-B,benchmark/T+*}
"""
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PHASE = ROOT / "reports" / "phase02"
SAMPLES = [
    ("pre", PHASE / "pre-state"),
    ("after-A", PHASE / "tests" / "after-A"),
    ("after-B", PHASE / "tests" / "after-B"),
    ("T+2min", PHASE / "benchmark" / "T+2min"),
    ("T+5min", PHASE / "benchmark" / "T+5min"),
    ("T+15min", PHASE / "benchmark" / "T+15min"),
]


def kb(value):
    return int(value.replace(",", "").replace("K", "").strip())


def cpu_windows(path):
    text = path.read_text(errors="replace")
    samples = []
    for m in re.finditer(r"===== amostra \d+.*?\ncpu\s+([0-9 ]+)\n", text, re.S):
        samples.append([int(x) for x in m.group(1).split()])
    out = []
    for i in range(len(samples) - 1):
        d = [y - x for x, y in zip(samples[i], samples[i + 1])]
        total = sum(d)
        busy = total - d[3] - d[4]
        out.append(round(100 * busy / total, 1))
    return out


def mem(path):
    text = (path / "meminfo.txt").read_text(errors="replace")
    d = {}
    m = re.search(r"Total RAM:\s*([\d,]+)K", text)
    d["total_ram_kb"] = kb(m.group(1)) if m else None
    m = re.search(r"Used RAM:\s*([\d,]+)K\s*\(([\d,]+)K used pss", text)
    if m:
        d["used_ram_kb"] = kb(m.group(1))
        d["used_pss_kb"] = kb(m.group(2))
    m = re.search(r"ZRAM:\s*([\d,]+)K physical used for\s*([\d,]+)K in swap", text)
    if m:
        d["zram_physical_kb"] = kb(m.group(1))
        d["swap_used_kb"] = kb(m.group(2))
    pm = (path / "proc-meminfo.txt").read_text(errors="replace")
    for key in ("MemFree", "MemAvailable", "SwapTotal", "SwapFree"):
        m = re.search(rf"^{key}:\s*(\d+) kB", pm, re.M)
        d[key.lower() + "_kb"] = int(m.group(1)) if m else None
    if d.get("swaptotal_kb") and d.get("swapfree_kb"):
        d["swap_used_calc_kb"] = d["swaptotal_kb"] - d["swapfree_kb"]
    # top PSS
    lines = text.splitlines()
    try:
        start = lines.index("Total PSS by process:")
    except ValueError:
        start = -1
    top = []
    if start >= 0:
        for line in lines[start + 1:start + 11]:
            m = re.match(r"\s*([\d,]+)K:\s+(.+?)\s+\(pid", line)
            if m:
                top.append((m.group(2), kb(m.group(1))))
            elif line.strip() and not line.startswith(" "):
                break
    d["top_pss"] = top
    return d


def thermal(path):
    text = (path / "thermal.txt").read_text(errors="replace")
    d = {}
    for zone, key in (("cpu_thermal_zone", "cpu_c"), ("gpu_thermal_zone", "gpu_c")):
        vals = re.findall(rf"mValue=([\d.]+).*?mName={zone}", text)
        if vals:
            d[key] = round(float(vals[-1]), 1)
    b = (path / "battery.txt").read_text(errors="replace")
    m = re.search(r"temperature:\s*(\d+)", b)
    d["battery_c"] = round(int(m.group(1)) / 10, 1) if m else None
    m = re.search(r"level:\s*(\d+)", b)
    d["battery_pct"] = int(m.group(1)) if m else None
    return d


def counts(path):
    d = {}
    ps = (path / "ps.txt").read_text(errors="replace").splitlines()
    d["processes"] = max(0, len(ps) - 1)
    pc = (path / "packages-count.txt").read_text(errors="replace")
    m = re.search(r"(\d+) habilitados", pc)
    d["enabled_packages"] = int(m.group(1)) if m else None
    m = re.search(r"(\d+) desabilitados", pc)
    d["disabled_packages"] = int(m.group(1)) if m else None
    return d


rows = []
for label, path in SAMPLES:
    if not path.exists():
        continue
    row = {"sample": label, "path": str(path.relative_to(ROOT))}
    row["cpu_windows_pct"] = cpu_windows(path / "cpu-campaign.txt")
    row["cpu_mean_pct"] = round(sum(row["cpu_windows_pct"]) / len(row["cpu_windows_pct"]), 1) if row["cpu_windows_pct"] else None
    row.update(mem(path))
    row.update(thermal(path))
    row.update(counts(path))
    rows.append(row)

outdir = PHASE / "benchmark"
outdir.mkdir(parents=True, exist_ok=True)
with (outdir / "summary.json").open("w") as fh:
    json.dump(rows, fh, indent=2, ensure_ascii=False)

with (outdir / "summary.csv").open("w") as fh:
    cols = ["sample", "cpu_windows_pct", "cpu_mean_pct", "used_pss_kb", "memavailable_kb",
            "swap_used_calc_kb", "zram_physical_kb", "cpu_c", "gpu_c", "battery_c",
            "processes", "enabled_packages", "disabled_packages"]
    fh.write(",".join(cols) + "\n")
    for r in rows:
        fh.write(",".join('"' + str(r.get(c, "")) + '"' for c in cols) + "\n")

print("Resumo:")
for r in rows:
    print(f"{r['sample']:8} CPU={r.get('cpu_windows_pct')} mean={r.get('cpu_mean_pct')}% "
          f"PSS={r.get('used_pss_kb')}kB MemAvail={r.get('memavailable_kb')}kB "
          f"swap={r.get('swap_used_calc_kb')}kB zram={r.get('zram_physical_kb')}kB "
          f"temp={r.get('cpu_c')}/{r.get('gpu_c')}/{r.get('battery_c')}C "
          f"proc={r.get('processes')} pkgs={r.get('enabled_packages')}/{r.get('disabled_packages')}")
print(f"Saidas: {outdir/'summary.json'} e {outdir/'summary.csv'}")
