# Phase 01E benchmark evidence

Sanitized summaries and time series from the prolonged stability campaign.

## Files

| File | Content |
|---|---|
| `soaks.csv` | E01/E02/E03 consolidated metrics |
| `E01-2x720p6-30min.csv` | 1 s samples, E01 |
| `E02-4x720p6-30min.csv` | 1 s samples, E02 |
| `E03-6x360p6-30min.csv` | 1 s samples, E03 |
| `restore.csv` | E10 maximize/restore metrics |
| `e10-2cam-cycle*.csv`, `e10-4cam-cycle*.csv` | 30 s samples around restore |
| `artifacts.csv` | APK hashes, test and lint counts |
| `../scripts/analyze-soak.py` | Reproducible soak analysis |

## Units and definitions

- CPU: percent of one core. The reference Android tablet has four cores; 100% of one core is
  mathematically 25% of the nominal aggregate capacity, not real availability
  or total system usage.
- PSS: KiB in the raw CSVs, MiB in prose when stated.
- Temperature: HAL `cpu_thermal_zone` / `gpu_thermal_zone`, °C.
- Drops: Media3 `DecoderCounters`; percentages are `dropped / rendered`.
- `rendered_frames` and `dropped_frames` are cumulative from player creation:
  they include the initial connection, the 60 s warm-up and the 1800 s window.
  They are captured before the final Stop and are not isolated 30-minute
  counters; post-soak events are excluded.
- Duration: effective measurement window after warm-up, seconds. A tolerance of
  ±1 s around 1800 s is accepted; measured values are preserved.
- `thermal_status 0` means the Android thermal service reported nominal status;
  it is not a universal safety guarantee.

The soaks were untouched: no maximize, restore, navigation or manual reconnect
was performed during the measurement windows. A passive ADB sampler read
`/proc`, `dumpsys meminfo`, `dumpsys thermalservice` and `dumpsys battery`.

The isolated E04/E05 package was `net.homepanellite.app.phase01e`, built from
the same source with a disposable applicationId. Its PSS is not comparable to
the release APK.

Raw logs, screenshots, APKs and device identifiers are not versioned.
