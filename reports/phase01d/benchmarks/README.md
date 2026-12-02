# Phase 01D benchmark data

## `summary.csv`

One row per measured scenario. Values are sanitized metrics only.

| Column | Unit / meaning |
|---|---|
| `test_id` | Scenario identifier used in the audit report |
| `evidence` | `current` for the measured 01C APK, `current-final` for the installed rebuild; historical rows live in `historical-comparison.csv` |
| `apk_sha256` | APK used for that row |
| `app_version` | CamDeck version and versionCode |
| `device_model` | Sanitized device model and hardware revision |
| `codec` | Codec and profile of the source |
| `decoder` | Decoder selected by Media3 |
| `resolution` | Coded resolution reported by the decoder |
| `fps` | Source frame rate |
| `bitrate_kbps` | Encoded fixture average; not a packet capture |
| `active_streams` | Number of players simultaneously active |
| `sample_time` | Sanitized local start time |
| `duration_s` | Measurement window, excluding warm-up |
| `cpu_percent` | Process CPU mean, percent of one core (100% = one core) |
| `cpu_peak_percent` | Maximum 1 s sample, percent of one core |
| `cpu_p95_percent` | 95th percentile of 1 s samples |
| `pss_kib` | Mean app PSS in KiB |
| `temperature_c` | Maximum `cpu_thermal_zone` in °C |
| `rendered_frames` | Sum of final per-slot counters; includes warm-up |
| `dropped_frames` | Sum of final per-slot dropped counters |
| `reconnections` | Sum of per-slot reconnection counters |
| `classification` | VALIDATED, FUNCTIONAL, DEGRADED, UNSUPPORTED, BLOCKED or NOT TESTED |
| `notes` | Short context |

4x720p6 has 0 dropped frames in the 120 s row and 2 in the 600 s soak; both have
0 errors/reconnections. 6x720p6 is the maximum observed and tested, not a
proven physical limit. Its PSS rise is not a proven leak. 6x360p6 is functional
in the short test and a candidate for continuous operation only after a
30-minute soak.

To convert CPU to the four-core SoC share, divide by four. That arithmetic
conversion means 100% of one core equals 25% of the nominal four-core capacity;
it does not represent real CPU availability or total system usage. Decoders,
drivers, frequency and temperature can limit capacity independently.

The benchmark matrix was executed on APK `281f27cc...`. The final installed APK
is `b1a790ec...`; its 357 entries are identical, but the APKs are not
binary-identical because the signature/packaging block differs. The final APK
repeated 4x720p6, 6x720p6 and one 6-camera restore cycle.

## `timeseries/`

One CSV per scenario with 1 s samples:

| Column | Unit |
|---|---|
| `t_s` | Seconds since sampling start |
| `cpu_core_pct` | Process CPU, percent of one core |
| `cpu_soc_pct` | Process CPU divided by four |
| `system_busy_pct` | Whole-system non-idle CPU, percent |
| `pss_kib`, `rss_kib` | App memory in KiB |
| `java_heap_kib`, `native_heap_kib`, `graphics_kib` | App memory breakdown in KiB |
| `cpu_c`, `gpu_c` | HAL thermal zones in °C |
| `thermal_status` | Android thermal status |
| `battery_c` | Battery temperature in °C |
| `mem_available_kib`, `swap_free_kib` | System memory in KiB |

PSS and temperature are sampled at lower rates; blank cells mean “not sampled
on that second”, not zero.

## `restore/`

CPU, PSS and temperature around maximize/restore cycles. `t_s` is relative to
the cycle sampler; the restore happened at t=10 s in each run.

## `historical-comparison.csv`

Preserved values from Phases 03C and 01B. They used other artifacts and methods
and are not directly comparable to Phase 01D. Empty cells were not reported in
the source.
