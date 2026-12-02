#!/usr/bin/env python3
"""Analyze a CamDeck soak CSV/logcat and print a sanitized summary."""
import csv, json, re, statistics, sys
from pathlib import Path


def pct(vals, q):
    vals = sorted(vals)
    return vals[min(len(vals) - 1, int(round((len(vals) - 1) * q)))] if vals else None


def main():
    csv_path = Path(sys.argv[1])
    log_path = csv_path.with_suffix(".logcat")
    rows = list(csv.DictReader(open(csv_path, encoding="utf-8")))
    cpu, pss, tc, tg, battery, statuses = [], [], [], [], [], []
    for r in rows:
        try:
            if r.get("cpu_core_pct"): cpu.append(float(r["cpu_core_pct"]))
            if r.get("pss_kib"): pss.append((float(r["t_s"]), int(r["pss_kib"])))
            if r.get("cpu_c"): tc.append(float(r["cpu_c"]))
            if r.get("gpu_c"): tg.append(float(r["gpu_c"]))
            if r.get("battery_c"): battery.append(float(r["battery_c"]))
            if r.get("thermal_status"): statuses.append(int(r["thermal_status"]))
        except (ValueError, TypeError):
            pass
    pss_vals = [v for _, v in pss]
    # Linear trend of PSS after the first 120 s, in KiB/min.
    late = [(t, v) for t, v in pss if t >= 120]
    slope = None
    if len(late) >= 3:
        n = len(late)
        mt = sum(t for t, _ in late) / n
        mv = sum(v for _, v in late) / n
        den = sum((t - mt) ** 2 for t, _ in late)
        if den:
            slope = sum((t - mt) * (v - mv) for t, v in late) / den * 60
    windows = {}
    if pss:
        end = max(t for t, _ in pss)
        for start in range(0, int(end) + 1, 300):
            vals = [v for t, v in pss if start <= t < start + 300]
            if vals:
                windows[start] = {"mean_kib": round(statistics.mean(vals)), "max_kib": max(vals), "min_kib": min(vals)}
    stats = {}
    firsts = {}
    if log_path.exists():
        text = log_path.read_text(encoding="utf-8", errors="replace")
        for m in re.finditer(r"MSTATS C(\d+) dec=(\S+) coded=(\d+)x(\d+) display=(\d+)x(\d+) "
                             r"fpsAvg=([\d.]+) rendered=(\d+) dropped=(\d+) firstFrameMs=(-?\d+) "
                             r"reconnects=(\d+) errors=(\d+)", text):
            stats[int(m.group(1))] = (m.group(2), m.group(3), m.group(4), float(m.group(7)),
                                      int(m.group(8)), int(m.group(9)), int(m.group(10)),
                                      int(m.group(11)), int(m.group(12)))
        for m in re.finditer(r"C(\d+) primeiro frame em (\d+) ms", text):
            firsts.setdefault(int(m.group(1)), int(m.group(2)))
    decoded = []
    for c, v in stats.items():
        decoded.append(dict(slot=c, decoder=v[0], coded=f"{v[1]}x{v[2]}", fps=v[3],
                            rendered=v[4], dropped=v[5], first_ms=v[6], reconnects=v[7], errors=v[8]))
    out = {
        "file": csv_path.name,
        "samples": len(rows),
        "duration_s": round(max((float(r["t_s"]) for r in rows), default=0), 1),
        "cpu": {"mean": round(statistics.mean(cpu), 2), "median": round(statistics.median(cpu), 2),
                "p95": round(pct(cpu, 0.95), 2), "peak": round(max(cpu), 2)},
        "pss_kib": {"first": pss_vals[0] if pss_vals else None, "last": pss_vals[-1] if pss_vals else None,
                    "mean": round(statistics.mean(pss_vals)) if pss_vals else None,
                    "max": max(pss_vals) if pss_vals else None,
                    "min": min(pss_vals) if pss_vals else None,
                    "trend_kib_per_min_after_120s": round(slope, 2) if slope is not None else None,
                    "windows_5min": windows},
        "temperature_c": {"cpu_first": tc[0] if tc else None, "cpu_mean": round(statistics.mean(tc), 2) if tc else None,
                          "cpu_max": max(tc) if tc else None, "cpu_last": tc[-1] if tc else None,
                          "gpu_first": tg[0] if tg else None, "gpu_mean": round(statistics.mean(tg), 2) if tg else None,
                          "gpu_max": max(tg) if tg else None, "gpu_last": tg[-1] if tg else None},
        "battery_c": {"first": battery[0] if battery else None, "last": battery[-1] if battery else None},
        "thermal_status": sorted(set(statuses)),
        "slots": decoded,
        "first_frame_ms": firsts,
        "rendered_total": sum(v[4] for v in stats.values()),
        "dropped_total": sum(v[5] for v in stats.values()),
        "reconnects_total": sum(v[7] for v in stats.values()),
        "errors_total": sum(v[8] for v in stats.values()),
    }
    print(json.dumps(out, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
