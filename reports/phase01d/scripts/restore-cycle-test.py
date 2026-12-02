#!/usr/bin/env python3
"""Phase 01D maximize/restore cycle test for the CamDeck grid.

Assumes the grid is already playing. Each cycle maximizes slot 1, then restores
the grid, sampling CPU/PSS/temperature around the re-creation burst. Captures
per-cycle logcat for first-frame and reconnection timing.
"""

import argparse
import csv
import re
import statistics
import subprocess
import time

PACKAGE = "net.homepanellite.app"


class Sampler:
    def __init__(self, serial, pid):
        self.serial = serial
        self.pid = pid
        self.rows = []

    def adb(self, cmd, timeout=20):
        return subprocess.check_output(
            ["adb", "-s", self.serial, "shell", cmd], text=True,
            stderr=subprocess.DEVNULL, timeout=timeout
        )

    def ticks(self):
        stat = self.adb(f"cat /proc/{self.pid}/stat")
        tail = stat.split(")", 1)[1].split()
        return int(tail[11]) + int(tail[12])

    def system(self):
        line = next(l for l in self.adb("cat /proc/stat").splitlines() if l.startswith("cpu "))
        parts = [int(x) for x in line.split()[1:]]
        return sum(parts), parts[3] + (parts[4] if len(parts) > 4 else 0)

    def temp(self):
        out = self.adb("dumpsys thermalservice")
        m = re.search(r"Current temperatures from HAL:(.*?)(?:\n\S|\Z)", out, re.S)
        block = m.group(1) if m else ""
        cpu = re.search(r"mValue=([\d.]+).*?cpu_thermal_zone", block)
        gpu = re.search(r"mValue=([\d.]+).*?gpu_thermal_zone", block)
        return (float(cpu.group(1)) if cpu else None,
                float(gpu.group(1)) if gpu else None)

    def pss(self):
        out = self.adb(f"dumpsys meminfo {PACKAGE}", timeout=30)
        m = re.search(r"TOTAL PSS:\s+(\d+)", out)
        return int(m.group(1)) if m else None

    def sample(self, duration, csv_path):
        start = time.monotonic()
        last_tick = self.ticks()
        last_total, last_idle = self.system()
        last_time = start
        with open(csv_path, "w", newline="", encoding="utf-8") as fh:
            writer = csv.writer(fh)
            writer.writerow(["t_s", "cpu_core_pct", "system_busy_pct", "pss_kib", "cpu_c", "gpu_c"])
            next_pss = 0.0
            next_temp = 0.0
            while True:
                now = time.monotonic()
                elapsed = now - start
                if elapsed >= duration:
                    break
                time.sleep(1.0)
                now = time.monotonic()
                elapsed = now - start
                tick = self.ticks()
                total, idle = self.system()
                dt = now - last_time
                cpu = (tick - last_tick) / 100.0 / dt * 100.0
                busy = ((total - last_total) - (idle - last_idle)) / max(1, total - last_total) * 100.0
                last_tick, last_total, last_idle, last_time = tick, total, idle, now
                pss = None
                if elapsed >= next_pss:
                    pss = self.pss()
                    next_pss = elapsed + 5.0
                tc = tg = None
                if elapsed >= next_temp:
                    tc, tg = self.temp()
                    next_temp = elapsed + 2.0
                self.rows.append((elapsed, cpu, busy, pss, tc, tg))
                writer.writerow([
                    f"{elapsed:.1f}", f"{cpu:.2f}", f"{busy:.2f}",
                    pss if pss is not None else "",
                    f"{tc:.2f}" if tc is not None else "",
                    f"{tg:.2f}" if tg is not None else "",
                ])
                fh.flush()


def adb(serial, cmd):
    return subprocess.check_output(["adb", "-s", serial, "shell", cmd],
                                   text=True, stderr=subprocess.DEVNULL, timeout=20)


def summary(rows, restore_t, stop_t):
    cpu = [r[1] for r in rows]
    after = [r for r in rows if r[0] >= restore_t]
    peak_window = [r[1] for r in rows if restore_t <= r[0] <= restore_t + 15]
    print(f"cpu_mean={statistics.mean(cpu):.2f}% cpu_peak={max(cpu):.2f}%")
    print(f"restore_cpu_peak_15s={max(peak_window) if peak_window else float('nan'):.2f}%")
    print(f"pss_max={max(r[3] for r in rows if r[3])}KiB")
    print(f"cpu_temp_max={max(r[4] for r in rows if r[4] is not None):.1f}C")
    print(f"gpu_temp_max={max(r[5] for r in rows if r[5] is not None):.1f}C")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--serial", required=True)
    ap.add_argument("--cycles", type=int, default=3)
    ap.add_argument("--max-x", type=int, required=True)
    ap.add_argument("--max-y", type=int, required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    pid = subprocess.check_output(["adb", "-s", args.serial, "shell", f"pidof {PACKAGE}"], text=True).strip()
    if not pid:
        raise SystemExit("app not running")
    pid = pid.split()[0]

    for cycle in range(1, args.cycles + 1):
        adb(args.serial, "logcat -c")
        sampler = Sampler(args.serial, pid)
        csv_path = f"{args.out}-cycle{cycle}.csv"
        log_path = f"{args.out}-cycle{cycle}.logcat"

        import threading
        thread = threading.Thread(target=sampler.sample, args=(30, csv_path))
        thread.start()
        time.sleep(3.0)
        # Maximize slot 1 (grid area, away from the top panel).
        adb(args.serial, f"input tap {args.max_x} {args.max_y}")
        print(f"cycle={cycle} maximize_at=3.0")
        time.sleep(7.0)
        adb(args.serial, "input tap 640 400")
        restore_t = 10.0
        print(f"cycle={cycle} restore_at={restore_t}")
        thread.join()
        with open(log_path, "w", encoding="utf-8") as lf:
            subprocess.run(["adb", "-s", args.serial, "logcat", "-d", "-v", "threadtime", "-s", "CamDeckApp:I"], stdout=lf, stderr=subprocess.DEVNULL, timeout=30)
        print(f"cycle={cycle} rows={len(sampler.rows)}")
        summary(sampler.rows, restore_t, restore_t + 15)
        time.sleep(5)


if __name__ == "__main__":
    main()
