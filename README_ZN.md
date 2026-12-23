# ![GoDOG — Golang Downloader Of GNSS](docs/godog.svg)

<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#批量下载日观测文件">批量下载日观测文件</a> ·
  <a href="https://yorickjiang.github.io/2026/12/09/godog-documentation">使用说明</a>
</p>

<p align="center">
  <a href="https://go.dev/doc/install"><img alt="Go 1.21 及以上" src="https://img.shields.io/badge/Go-1.21%2B-007d9c?logo=go&amp;logoColor=white"></a>
  <a href="LICENSE"><img alt="许可证：GPL v3" src="https://img.shields.io/badge/License-GPLv3-276749"></a>
</p>

**GoDOG** 是一款批量下载 GNSS 观测数据和产品的命令行工具。在 JSON 文件中指定测站、时间范围和产品类型，GoDOG 即可并发下载文件，自动解压 `.gz` 和 `.Z` 压缩包，并将 CRINEX 观测文件转换为 RINEX 格式。

GoDOG 和配套的测站信息工具 **ToDOG** 都只使用 Go 标准库，无需安装 `wget`、`curl` 或独立的 CRINEX 转换工具。

## 快速开始

请先安装 [Go 1.21 或更高版本](https://go.dev/doc/install)。首次运行使用 IGS 公开文件，**无需注册账号**。

```sh
git clone https://github.com/yorickjiang/GoDOG.git
cd GoDOG/src
go build -o ../GoDOG ./cmd/godog
go build -o ../ToDOG ./cmd/todog
cd ..
./GoDOG -rs input/resource.json -cfg input/quickstart.json
```

Windows 用户请在两个编译输出文件名后加上 `.exe`，并在仓库根目录使用 `.\GoDOG.exe` 运行程序。

[示例任务](input/quickstart.json) 会从 `files.igs.org` 下载卫星天线校准文件 `igs20_sat.atx2.gz`，并解压到 **`disk/igs20_sat.atx2`**。再次执行最后一条命令，GoDOG 会跳过已存在的文件。

## 支持的数据

[资源文件](input/resource.json) 预设了 40 种下载类型。配置任务时，`type` 的值须与资源文件中的键名完全一致。

| 数据类别 | 下载类型示例 |
| --- | --- |
| IGS/MGEX 日观测文件、小时观测文件 | `rnx_igs_daily`、`rnx_igs_hourly` |
| 广播星历 | `brdc3_mgex`、`brdc4_dlr`、`brdc_tarc_bds` |
| 精密轨道、精密钟差、观测值偏差 | `sp3_code_mgex_final`、`clk_gfz_ops_rapid`、`osb_whu_mgex_final` |
| 测站坐标、卫星元数据 | `crd_snx_igs_weekly`、`metadata_snx_igs` |
| 天线校准文件、全球电离层图 | `atx_igs`、`atx2_sat_igs`、`gim_code` |
| 卫星激光测距数据 | `np2_ilrs_monthly`、`une_snx_ilrs` |

## 批量下载日观测文件

以下示例下载 BRUX 和 GRAZ 两个测站在 2025 年 1 月 1 日、2 日（GPS 时）的日观测数据，共 **4 个 RINEX 文件**。请将配置保存为用户主目录下的 `godog.json`。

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

如需从 CDDIS 下载，请将占位符替换为 [NASA Earthdata Login](https://urs.earthdata.nasa.gov/) 的用户名和密码。含真实账号的文件请保存在仓库外，不要提交到 Git。若省略 `accounts`，GoDOG 会跳过 CDDIS，尝试其余数据源。

在仓库根目录执行以下命令。配置中的相对路径以运行命令时的工作目录为准。

```sh
./GoDOG -rs input/resource.json -cfg "$HOME/godog.json"
```

GoDOG 根据[测站信息文件](input/SiteInfoIGS.json) 将四字符站名 `BRUX` 映射为九字符站名 `BRUX00BEL`，因此该站第一天的文件会保存为 `disk/rnx/2025/001/BRUX00BEL.rnx`。如需更新测站信息，可运行 `./ToDOG -igs-site-info input/SiteInfoIGS.json`。

> [!TIP]
> 指定 `information` 后，如果省略 `targets` 或将其设为空列表，GoDOG 会选取文件中的**全部测站**。首次使用建议先指定少量测站，并核对日志中的任务总数 `job num`。

## 配置说明

`-rs` 指定[资源文件](input/resource.json)，定义从哪里下载；`-cfg` 指定[任务配置文件](input/config.json)，定义下载哪些文件以及保存到哪里。

| 参数 | 说明 |
| --- | --- |
| `start time`、`end time` | 从开始时刻起，按资源的 `interval` 生成任务。**若最后一次恰好落在结束时刻，也会下载该文件**。只需一个时刻时，将两者设为相同值。 |
| `goroutine num` | 最大并发下载数，取值为 1–999。 |
| `retry num` | 所有数据源均失败后的额外重试次数，取值为 1–99。设为 `2` 时，最多尝试三轮。 |
| `accounts` | 可选。以主机名为键，不含协议和端口。未配置账号时，FTP 和 FTPS 默认使用匿名登录。 |
| `tasks` | 每个任务须指定 `type` 和保存路径 `path`。同一配置中 `type` 不能重复，不同文件应使用不同的保存路径。 |
| `backward`、`forward` | 为单个任务向前、向后扩展下载时间范围，单位为秒。例如，给精密轨道任务各设 `86400`，即可在观测时段前后各多下载一天。 |
| `force` | 目标文件已存在时是否重新下载，默认为 `false`。 |

<details>
<summary>时间格式与文件名模板</summary>

以下三种写法表示同一时刻：

| 格式 | 示例 |
| --- | --- |
| 年、月、日、时、分、秒 | `GPST 2025 1 1 0 0 0` |
| 年、年积日、天内秒 | `GPST 2025 001 0` |
| 周、周内秒 | `GPST 2347 259200` |

GoDOG 会将任务时间转换到资源指定的 `time system`，支持 `GPST`、`UTC`、`BDT`、`GST`、`GLONASST`、`TAI` 和 `TT`。下载链接 `URLs` 和保存路径 `path` 使用相同的格式描述符。

| 格式描述符 | 含义 | 示例 |
| --- | --- | --- |
| `{04y}`、`{02Y}`、`{03O}` | 四位年份、两位年份、年积日 | `2025`、`25`、`001` |
| `{02m}`、`{02d}`、`{02H}` | 月、日、小时 | `01`、`01`、`00` |
| `{04W}`、`{w}` | 周、周内天 | `2347`、`3` |
| `{+9.9R}`、`{-4.4R}` | 大写九字符站名、小写四字符站名 | `BRUX00BEL`、`brux` |

</details>

<details>
<summary>添加下载类型或镜像地址</summary>

在本地的 `resource.json` 副本中新增一个键，设置 `time system`、`interval`（更新周期，单位为秒，须为正整数）和 `URLs`（按优先级排列的 FTP、FTPS、HTTP 或 HTTPS 链接模板），再将新键名填入任务的 `type`。若只需添加镜像地址，按优先级插入现有类型的 `URLs` 列表即可，无需重新编译。

</details>

## 文档与许可证

更多示例和格式描述符用法见 Yorick Jiang 的 [GoDOG 使用说明](https://yorickjiang.github.io/2026/12/09/godog-documentation)。本项目采用 [GNU 通用公共许可证第 3 版](LICENSE)。
