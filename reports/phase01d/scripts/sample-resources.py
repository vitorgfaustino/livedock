#!/usr/bin/env python3
"""CamDeck Phase 01D resource sampler (benchmark instrumentation).

Collects process CPU from /proc/<pid>/stat, system CPU from /proc/stat, PSS and
RSS from dumpsys meminfo, temperatures from dumpsys thermalservice, and battery
state. One adb shell round trip per second for CPU; PSS/temperature at lower
rates to limit overhead.

CPU is reported as percent of one core: 100% means one core fully busy. The
total-SoC-normalized value divides that by the four cores. This matches the
Phase 01B sampler, which is the comparison baseline.
"""

import argparse
import csv
import re
import statistics
import subprocess
import time

DEFAULT_PACKAGE = "net.homepanellite.app"


def adb(serial, cmd, timeout=20):
    return subprocess.check_output(
        ["adb", "-s", serial, "shell", cmd], text=True,
        stderr=subprocess.DEVNULL, timeout=timeout
    )


def pid_of(serial, package):
    out = adb(serial, f"pidof {package}").strip()
    return out.split()[0] if out else None


def proc_ticks(serial, pid):
    stat = adb(serial, f"cat /proc/{pid}/stat")
    tail = stat.split(")", 1)[1].split()
    return int(tail[11]) + int(tail[12])


def system_cpu(serial):
    out = adb(serial, "cat /proc/stat")
    line = next(l for l in out.splitlines() if l.startswith("cpu "))
    parts = [int(x) for x in line.split()[1:]]
    idle = parts[3] + (parts[4] if len(parts) > 4 else 0)
    return sum(parts), idle


def meminfo(serial, package):
    out = adb(serial, f"dumpsys meminfo {package}", timeout=30)
    def grab(key):
        m = re.search(rf"{re.escape(key)}:\s+(\d+)", out)
        return int(m.group(1)) if m else None
    def grab_total(point):
        m = re.search(rf"TOTAL {point}:\s+(\d+)", out)
        return int(m.group(1)) if m else None
    return {
        "pss_kib": grab_total("PSS"),
        "rss_kib": grab_total("RSS"),
        "swap_pss_kib": int(m.group(1)) if (m := re.search(r"TOTAL SWAP \\(KB\\):\s+(\d+)", out)) else None,
        "java_heap_kib": grab("Java Heap"),
        "native_heap_kib": grab("Native Heap"),
        "graphics_kib": grab("Graphics"),
        "views": grab("Views"),
    }


def meminfo_system(serial):
    out = adb(serial, "cat /proc/meminfo")
    vals = {}
    for key in ("MemTotal", "MemAvailable", "SwapTotal", "SwapFree"):
        m = re.search(rf"^{key}:\s+(\d+)", out, re.M)
        vals[key] = int(m.group(1)) if m else None
    return vals


def temperatures(serial):
    out = adb(serial, "dumpsys thermalservice")
    block = ""
    m = re.search(r"Current temperatures from HAL:(.*?)(?:\n\S|\Z)", out, re.S)
    if m:
        block = m.group(1)
    cpu = re.search(r"mValue=([\d.]+).*?cpu_thermal_zone", block)
    gpu = re.search(r"mValue=([\d.]+).*?gpu_thermal_zone", block)
    status = re.search(r"Thermal Status:\s*(-?\d+)", out)
    cooling = re.search(r"CoolingDevice\{mValue=(-?\d+).*?thermal-cpufreq", out)
    return {
        "cpu_c": float(cpu.group(1)) if cpu else None,
        "gpu_c": float(gpu.group(1)) if gpu else None,
        "thermal_status": int(status.group(1)) if status else None,
        "cpu_cooling": int(cooling.group(1)) if cooling else None,
    }


def battery(serial):
    out = adb(serial, "dumpsys battery")
    def grab(key):
        m = re.search(rf"{key}:\s+(\d+)", out)
        return int(m.group(1)) if m else None
    temp = grab("temperature")
    return {
        "battery_c": temp / 10.0 if temp is not None else None,
        "battery_level": grab("level"),
        "battery_status": grab("status"),
        "ac_powered": grab("AC powered"),
        "usb_powered": grab("USB powered"),
    }


def pct(values, q):
    if not values:
        return None
    values = sorted(values)
    idx = min(len(values) - 1, max(0, int(round((len(values) - 1) * q))))
    return values[idx]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--serial", required=True)
    ap.add_argument("--package", default=DEFAULT_PACKAGE)
    ap.add_argument("--duration", type=int, required=True)
    ap.add_argument("--label", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--pss-period", type=float, default=10.0)
    ap.add_argument("--temp-period", type=float, default=5.0)
    args = ap.parse_args()

    pid = pid_of(args.serial, args.package)
    if not pid:
        raise SystemExit("app process not found")

    start = time.monotonic()
    last_tick = proc_ticks(args.serial, pid)
    last_total, last_idle = system_cpu(args.serial)
    last_time = start
    cpu_samples, system_samples = [], []
    pss_samples, rss_samples, java_samples, native_samples, graphics_samples = [], [], [], [], []
    cpu_temp, gpu_temp, thermal_statuses = [], [], []
    battery_temps = []
    rows = []

    mem_before = meminfo_system(args.serial)
    battery_before = battery(args.serial)
    thermo_before = temperatures(args.serial)

    next_pss = 0.0
    next_temp = 0.0
    next_mem = 0.0
    mem_samples = []
    next_battery = 0.0

    with open(args.out, "w", newline="", encoding="utf-8") as fh:
        writer = csv.writer(fh)
        writer.writerow([
            "t_s", "cpu_core_pct", "cpu_soc_pct", "system_busy_pct",
            "pss_kib", "rss_kib", "java_heap_kib", "native_heap_kib",
            "graphics_kib", "cpu_c", "gpu_c", "thermal_status",
            "battery_c", "mem_available_kib", "swap_free_kib",
        ])
        while True:
            now = time.monotonic()
            elapsed = now - start
            if elapsed >= args.duration:
                break
            time.sleep(1.0)
            now = time.monotonic()
            elapsed = now - start
            current_pid = pid_of(args.serial, args.package)
            if current_pid != pid:
                writer.writerow([f"{elapsed:.1f}", "PID_CHANGED", "", "", "", "", "", "", "", "", "", "", "", "", ""])
                pid = current_pid
                if not pid:
                    break
                last_tick = proc_ticks(args.serial, pid)
                last_time = now
                continue

            tick = proc_ticks(args.serial, pid)
            total, idle = system_cpu(args.serial)
            dt = now - last_time
            # Android reports jiffies at 100 Hz.
            cpu_core = (tick - last_tick) / 100.0 / dt * 100.0
            cpu_soc = cpu_core / 4.0
            dtotal = max(1, total - last_total)
            system_busy = (dtotal - (idle - last_idle)) / dtotal * 100.0
            last_tick, last_total, last_idle, last_time = tick, total, idle, now
            cpu_samples.append(cpu_core)
            system_samples.append(system_busy)

            pss = rss = java = native = graphics = None
            if elapsed >= next_pss:
                mi = meminfo(args.serial, args.package)
                pss, rss, java, native, graphics = (
                    mi["pss_kib"], mi["rss_kib"], mi["java_heap_kib"],
                    mi["native_heap_kib"], mi["graphics_kib"],
                )
                for value, bucket in (
                    (pss, pss_samples), (rss, rss_samples), (java, java_samples),
                    (native, native_samples), (graphics, graphics_samples),
                ):
                    if value is not None:
                        bucket.append(value)
                next_pss = elapsed + args.pss_period

            temps = None
            if elapsed >= next_temp:
                temps = temperatures(args.serial)
                if temps["cpu_c"] is not None:
                    cpu_temp.append(temps["cpu_c"])
                if temps["gpu_c"] is not None:
                    gpu_temp.append(temps["gpu_c"])
                if temps["thermal_status"] is not None:
                    thermal_statuses.append(temps["thermal_status"])
                next_temp = elapsed + args.temp_period

            mem = None
            if elapsed >= next_mem:
                mem = meminfo_system(args.serial)
                mem_samples.append(mem)
                next_mem = elapsed + 10.0

            bat = None
            if elapsed >= next_battery:
                bat = battery(args.serial)
                if bat["battery_c"] is not None:
                    battery_temps.append(bat["battery_c"])
                next_battery = elapsed + 10.0

            writer.writerow([
                f"{elapsed:.1f}",
                f"{cpu_core:.2f}", f"{cpu_soc:.2f}", f"{system_busy:.2f}",
                pss if pss is not None else "",
                rss if rss is not None else "",
                java if java is not None else "",
                native if native is not None else "",
                graphics if graphics is not None else "",
                f"{temps['cpu_c']:.3f}" if temps and temps["cpu_c"] is not None else "",
                f"{temps['gpu_c']:.3f}" if temps and temps["gpu_c"] is not None else "",
                temps["thermal_status"] if temps and temps["thermal_status"] is not None else "",
                f"{bat['battery_c']:.1f}" if bat and bat["battery_c"] is not None else "",
                mem["MemAvailable"] if mem else "",
                mem["SwapFree"] if mem else "",
            ])
            fh.flush()

    mem_after = meminfo_system(args.serial)
    battery_after = battery(args.serial)
    thermo_after = temperatures(args.serial)

    print(f"label={args.label}")
    print(f"duration={args.duration}s pid={pid}")
    print(f"cpu_core_mean={statistics.mean(cpu_samples):.2f}% cpu_core_median={statistics.median(cpu_samples):.2f}%")
    print(f"cpu_core_peak={max(cpu_samples):.2f}% cpu_core_p95={pct(cpu_samples, 0.95):.2f}%")
    print(f"cpu_soc_mean={statistics.mean(cpu_samples)/4:.2f}% cpu_soc_peak={max(cpu_samples)/4:.2f}%")
    print(f"system_busy_mean={statistics.mean(system_samples):.2f}% system_busy_peak={max(system_samples):.2f}%")
    if pss_samples:
        print(f"pss_first={pss_samples[0]}KiB pss_last={pss_samples[-1]}KiB pss_mean={statistics.mean(pss_samples):.0f}KiB pss_max={max(pss_samples)}KiB")
        print(f"rss_last={rss_samples[-1]}KiB java_last={java_samples[-1]}KiB native_last={native_samples[-1]}KiB graphics_last={graphics_samples[-1]}KiB")
    if cpu_temp:
        print(f"cpu_temp_first={cpu_temp[0]:.1f}C cpu_temp_mean={statistics.mean(cpu_temp):.1f}C cpu_temp_max={max(cpu_temp):.1f}C cpu_temp_last={cpu_temp[-1]:.1f}C")
    if gpu_temp:
        print(f"gpu_temp_first={gpu_temp[0]:.1f}C gpu_temp_mean={statistics.mean(gpu_temp):.1f}C gpu_temp_max={max(gpu_temp):.1f}C gpu_temp_last={gpu_temp[-1]:.1f}C")
    print(f"thermal_status_values={sorted(set(thermal_statuses))}")
    print(f"battery_c_first={battery_temps[0] if battery_temps else None} battery_c_last={battery_temps[-1] if battery_temps else None}")
    print(f"mem_available_before={mem_before['MemAvailable']}KiB after={mem_after['MemAvailable']}KiB")
    print(f"swap_before={mem_before['SwapFree']}KiB after={mem_after['SwapFree']}KiB")
    print(f"battery_before={battery_before} battery_after={battery_after}")
    print(f"thermo_before={thermo_before} thermo_after={thermo_after}")


if __name__ == "__main__":
    main()
