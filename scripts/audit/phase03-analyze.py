#!/usr/bin/env python3
"""Analisa os cenários da Fase 03 e gera summary.csv/json."""
import csv
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
BASE = ROOT / "reports" / "phase03" / "benchmarks"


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


def parse_mem(path):
    text = (path / "meminfo.txt").read_text(errors="replace")
    d = {}
    m = re.search(r"Total RAM:\s*([\d,]+)K", text)
    d["total_ram_kb"] = int(m.group(1).replace(",", "")) if m else None
    m = re.search(r"Used RAM:\s*([\d,]+)K\s*\(([\d,]+)K used pss", text)
    if m:
        d["used_ram_kb"] = int(m.group(1).replace(",", ""))
        d["used_pss_kb"] = int(m.group(2).replace(",", ""))
    m = re.search(r"ZRAM:\s*([\d,]+)K physical used for\s*([\d,]+)K in swap", text)
    if m:
        d["zram_physical_kb"] = int(m.group(1).replace(",", ""))
        d["swap_used_kb"] = int(m.group(2).replace(",", ""))
    pm = (path / "proc-meminfo.txt").read_text(errors="replace")
    for key in ("MemFree", "MemAvailable", "SwapTotal", "SwapFree"):
        m = re.search(rf"^{key}:\s*(\d+) kB", pm, re.M)
        d[key.lower() + "_kb"] = int(m.group(1)) if m else None
    return d


def parse_app(path):
    text = (path / "app-meminfo.txt").read_text(errors="replace")
    d = {}
    m = re.search(r"TOTAL PSS:\s*([\d,]+)\s+TOTAL RSS:\s*([\d,]+)", text)
    if m:
        d["app_pss_kb"] = int(m.group(1).replace(",", ""))
        d["app_rss_kb"] = int(m.group(2).replace(",", ""))
    else:
        d["app_pss_kb"] = 0
        d["app_rss_kb"] = 0
    st = (path / "app_state.txt").read_text(errors="replace")
    d["app_running"] = "net.homepanellite.app" in st
    return d


def parse_thermal(path):
    text = (path / "thermal.txt").read_text(errors="replace")
    d = {}
    for zone, key in (("cpu_thermal_zone", "cpu_c"), ("gpu_thermal_zone", "gpu_c")):
        vals = re.findall(rf"mValue=([\d.]+).*?mName={zone}", text)
        if vals:
            d[key] = round(float(vals[-1]), 1)
    b = (path / "identity.txt").read_text(errors="replace")
    m = re.search(r"battery_temp=(\d+)", b)
    d["battery_c"] = round(int(m.group(1)) / 10, 1) if m else None
    return d


def counts(path):
    ps = (path / "ps.txt").read_text(errors="replace").splitlines()
    return {"processes": max(0, len(ps) - 1)}


rows = []
for path in sorted(p for p in BASE.iterdir() if p.is_dir() and not p.name.startswith("_")):
    if not (path / "cpu-campaign.txt").exists():
        continue
    row = {"scenario": path.name}
    row["cpu_windows_pct"] = cpu_windows(path / "cpu-campaign.txt")
    row["cpu_mean_pct"] = round(sum(row["cpu_windows_pct"]) / len(row["cpu_windows_pct"]), 1) if row["cpu_windows_pct"] else None
    row["cpu_peak_pct"] = max(row["cpu_windows_pct"]) if row["cpu_windows_pct"] else None
    row.update(parse_mem(path))
    row.update(parse_app(path))
    row.update(parse_thermal(path))
    row.update(counts(path))
    rows.append(row)

out = BASE / "summary.json"
out.write_text(json.dumps(rows, indent=2, ensure_ascii=False))
with (BASE / "summary.csv").open("w", newline="") as fh:
    cols = ["scenario", "cpu_windows_pct", "cpu_mean_pct", "cpu_peak_pct",
            "used_pss_kb", "memavailable_kb", "swap_used_kb", "zram_physical_kb",
            "app_pss_kb", "app_rss_kb", "app_running", "cpu_c", "gpu_c", "battery_c", "processes"]
    w = csv.DictWriter(fh, fieldnames=cols)
    w.writeheader()
    for r in rows:
        w.writerow({c: r.get(c, "") for c in cols})

for r in rows:
    print(f"{r['scenario']:22} CPU={r.get('cpu_windows_pct')} mean={r.get('cpu_mean_pct')}% "
          f"peak={r.get('cpu_peak_pct')}% PSS_app={r.get('app_pss_kb')}kB "
          f"MemAvail={r.get('memavailable_kb')}kB swap={r.get('swap_used_kb')}kB "
          f"temp={r.get('cpu_c')}/{r.get('gpu_c')}/{r.get('battery_c')}C")
print(f"Saídas: {BASE/'summary.json'} e {BASE/'summary.csv'}")
