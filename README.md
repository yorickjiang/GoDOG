# ![GoDOG — Golang Downloader Of GNSS](docs/godog.svg)

<p align="center">
  <strong>English</strong> · <a href="README_ZN.md">简体中文</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#daily-observations">Daily observations</a> ·
  <a href="https://yorickjiang.github.io/2026/12/09/godog-documentation">User guide (中文)</a>
</p>

<p align="center">
  <a href="https://go.dev/doc/install"><img alt="Go 1.21 or later" src="https://img.shields.io/badge/Go-1.21%2B-007d9c?logo=go&amp;logoColor=white"></a>
  <a href="LICENSE"><img alt="License: GPL v3" src="https://img.shields.io/badge/License-GPLv3-276749"></a>
</p>

**GoDOG** is a command-line tool for downloading GNSS observations and data products in batches. Specify the stations, time range and products in JSON. GoDOG downloads files in parallel, extracts `.gz` and `.Z` archives, and converts compact RINEX (CRINEX) observations to RINEX.

GoDOG and its station metadata tool, **ToDOG**, use only the Go standard library. You don't need `wget`, `curl` or a separate CRINEX converter.

## Quick start

Install [Go 1.21 or later](https://go.dev/doc/install). The first download uses a public IGS file and requires **no account**.

```sh
git clone https://github.com/yorickjiang/GoDOG.git
cd GoDOG/src
go build -o ../GoDOG ./cmd/godog
go build -o ../ToDOG ./cmd/todog
cd ..
./GoDOG -rs input/resource.json -cfg input/quickstart.json
```

On Windows, append `.exe` to both output filenames and run `.\GoDOG.exe` from the repository root.

The [sample task](input/quickstart.json) downloads `igs20_sat.atx2.gz` from `files.igs.org` and extracts it to **`disk/igs20_sat.atx2`**. Run the command again to see GoDOG skip the existing file.

## Available data

The [resource catalog](input/resource.json) includes 40 download types. Use the exact key as the task's `type`.

| Data | Example keys |
| --- | --- |
| Daily and hourly IGS/MGEX observations | `rnx_igs_daily`, `rnx_igs_hourly` |
| Broadcast ephemerides | `brdc3_mgex`, `brdc4_dlr`, `brdc_tarc_bds` |
| Precise orbits, clocks and signal biases | `sp3_code_mgex_final`, `clk_gfz_ops_rapid`, `osb_whu_mgex_final` |
| Station coordinates and satellite metadata | `crd_snx_igs_weekly`, `metadata_snx_igs` |
| Antenna calibrations and ionosphere maps | `atx_igs`, `atx2_sat_igs`, `gim_code` |
| Satellite laser ranging | `np2_ilrs_monthly`, `une_snx_ilrs` |

## Daily observations

This example requests **four RINEX files**: one each for BRUX and GRAZ on 1 and 2 January 2025 (GPS time). Save it as `godog.json` in your home directory.

```json
{
  "start time": "GPST 2025 1 1 0 0 0",
  "end time": "GPST 2025 1 2 0 0 0",
  "goroutine num": 4,
  "retry num": 2,
  "accounts": {
    "cddis.nasa.gov": {
      "username": "YOUR_EARTHDATA_USERNAME",
      "password": "YOUR_EARTHDATA_PASSWORD"
    }
  },
  "tasks": [
    {
      "type": "rnx_igs_daily",
      "information": "input/SiteInfoIGS.json",
      "targets": ["BRUX", "GRAZ"],
      "path": "disk/rnx/{04y}/{03O}/{+9.9R}.rnx"
    }
  ]
}
```

For CDDIS, replace the placeholders with your [NASA Earthdata Login](https://urs.earthdata.nasa.gov/) credentials. Keep this file private and outside the repository. If you omit `accounts`, GoDOG skips CDDIS and tries the remaining sources.

Run from the repository root. Relative paths in the configuration resolve from the working directory.

```sh
./GoDOG -rs input/resource.json -cfg "$HOME/godog.json"
```

The [station list](input/SiteInfoIGS.json) maps `BRUX` to `BRUX00BEL`, so the first day's file is saved as `disk/rnx/2025/001/BRUX00BEL.rnx`. To refresh the list, run `./ToDOG -igs-site-info input/SiteInfoIGS.json`.

> [!TIP]
> With `information` set, omitting `targets` or leaving it empty selects **every station** in the file. Start with a short list and check the `job num` log entry.

## Configuration

`-rs` selects the [resource catalog](input/resource.json) (where to download). `-cfg` selects the [job configuration](input/config.json) (what to download and where to save it).

| Setting | Behavior |
| --- | --- |
| `start time`, `end time` | GoDOG steps from the start by the resource interval, **including the end** if a step lands on it. Set both times equal for a single epoch. |
| `goroutine num` | Maximum concurrent downloads, from 1 to 999. |
| `retry num` | Additional attempts after all sources fail, from 1 to 99. A value of `2` allows up to three passes through the URL list. |
| `accounts` | Optional credentials keyed by hostname, without the scheme or port. FTP and FTPS default to anonymous login. |
| `tasks` | Each task requires a unique `type` and an output `path`. Use a distinct path for each file. |
| `backward`, `forward` | Extend an individual task's time range by this many seconds before or after the requested period. |
| `force` | Set to `true` to download again when the output exists. Defaults to `false`. |

<details>
<summary>Time formats and filename templates</summary>

These three timestamps describe the same instant:

| Format | Example |
| --- | --- |
| Calendar date and time | `GPST 2025 1 1 0 0 0` |
| Year, day of year, seconds of day | `GPST 2025 001 0` |
| Week, seconds of week | `GPST 2347 259200` |

GoDOG converts the requested times to each resource's `time system`: `GPST`, `UTC`, `BDT`, `GST`, `GLONASST`, `TAI` or `TT`. Both `URLs` and `path` accept the same placeholders.

| Placeholder | Meaning | Example |
| --- | --- | --- |
| `{04y}`, `{02Y}`, `{03O}` | Year, two-digit year, day of year | `2025`, `25`, `001` |
| `{02m}`, `{02d}`, `{02H}` | Month, day, hour | `01`, `01`, `00` |
| `{04W}`, `{w}` | Week, day of week | `2347`, `3` |
| `{+9.9R}`, `{-4.4R}` | Uppercase station ID, lowercase short code | `BRUX00BEL`, `brux` |

</details>

<details>
<summary>Adding a data source</summary>

Add a key to a local copy of `resource.json` and reference it in `tasks`. Set `time system`, `interval` (a positive number of seconds) and `URLs` (an ordered list of FTP, FTPS, HTTP or HTTPS templates). To add a mirror for an existing type, add its URL to that type's list in priority order. No rebuild is needed.

</details>

## Documentation and license

See [Yorick Jiang's GoDOG user guide](https://yorickjiang.github.io/2026/12/09/godog-documentation) for more examples and template syntax. GoDOG is distributed under the [GNU General Public License v3.0](LICENSE).
