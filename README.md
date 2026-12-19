# go-cwa

[![Tests](https://github.com/minchao/go-cwa/actions/workflows/tests.yaml/badge.svg)](https://github.com/minchao/go-cwa/actions/workflows/tests.yaml)
[![Go Report Card](https://goreportcard.com/badge/github.com/minchao/go-cwa)](https://goreportcard.com/report/github.com/minchao/go-cwa)
[![Go Reference](https://pkg.go.dev/badge/github.com/minchao/go-cwa.svg)](https://pkg.go.dev/github.com/minchao/go-cwa)
[![codecov](https://codecov.io/gh/minchao/go-cwa/branch/master/graph/badge.svg)](https://codecov.io/gh/minchao/go-cwa)

An unofficial Taiwan [Central Weather Administration (CWA) Open Data RESTful API](https://opendata.cwa.gov.tw/) library for Go.

This package is inspired by [go-github](https://github.com/google/go-github).

## Installation

```bash
go get github.com/minchao/go-cwa
```

## Usage

```go
import cwa "github.com/minchao/go-cwa"
```

You will need an account on [opendata.cwa.gov.tw](https://opendata.cwa.gov.tw/) to get a member authorization key (`CWA-...`).

Construct a new CWA client, then use the services to access the API:

```go
client := cwa.NewClient("CWA-YOUR-API-KEY", nil)
```

Get the 36-hour general weather forecasts (`F-C0032-001`):

```go
forecast, _, err := client.Forecasts.Get36HourWeather(context.Background(), &cwa.Forecast36HourOptions{
	LocationName: []string{"臺北市", "宜蘭縣"},
	ElementName:  []string{"Wx", "PoP", "MinT", "MaxT"},
})
if err != nil {
	log.Fatal(err)
}
```

Get the 3-day township weather forecasts for a specific county (`F-D0047-001` ~ `F-D0047-089`):

```go
forecast, _, err := client.Forecasts.GetTownshipsWeatherByDataID(context.Background(),
	cwa.FTW3DayTaipeiCity,
	nil,
)
```

Get the 1-week township weather forecasts by specific locations and elements:

```go
forecast, _, err := client.Forecasts.GetTownshipsWeatherByDataID(context.Background(),
	cwa.FTW7DayChiayiCounty,
	&cwa.TownshipForecastOptions{
		LocationName: []string{"阿里山鄉"},
		ElementName:  []string{"最低溫度", "最高溫度", "天氣預報綜合描述"},
	},
)
```

Query any datastore endpoint directly with `Client.Datastore`:

```go
var raw map[string]any
_, err := client.Datastore(context.Background(), "A-B0063-001", &cwa.SunriseSunsetOptions{
	CountyName: []string{"臺北市"},
	Date:       []string{"2026-12-13"},
}, &raw)
```

Timestamps in responses are strings. Parse them with `cwa.ParseTime`, which accepts both RFC 3339 (`2024-01-02T15:04:05+08:00`) and the offset-less forms (`2024-01-02 15:04:05`, `2024-01-02`) as Taipei time. `cwa.Taipei` is the fixed UTC+8 zone, independent of the system tz database:

```go
t, err := cwa.ParseTime("2024-01-02 15:04:05")
```

API errors are returned as `*cwa.ErrorResponse`. `Message` holds the `message` field of a JSON error body (or the plain-text body), `RawBody` holds the body itself (up to 64 KiB), and `Error()` truncates long messages:

```go
var errResp *cwa.ErrorResponse
if errors.As(err, &errResp) {
	log.Println(errResp.StatusCode, errResp.Message)
}
```

## Implemented APIs (82 / 82 OpenAPI Endpoints)

### 預報（Forecasts & TideForecasts）
* 一般天氣預報 - 今明 36 小時天氣預報 (`F-C0032-001`)
* 鄉鎮天氣預報 - 單一縣市未來 3 天 / 1 週預報資料 (`F-D0047-001` ~ `F-D0047-091`)
* 鄉鎮天氣預報 - 全臺灣各鄉鎮市區預報資料 (`F-D0047-093`)
* 潮汐預報 - 未來 1 個月潮汐預報 (`F-A0021-001`)

### 觀測（StationObs）
* 自動氣象站 - 氣象觀測資料 (`O-A0001-001`)
* 自動雨量站 - 雨量觀測資料 (`O-A0002-001`)
* 氣象觀測站 - 10 分鐘綜觀氣象資料 (`O-A0003-001`)
* 紫外線指數 - 每日紫外線指數最大值 (`O-A0005-001`)
* 臭氧總量觀測資料 - 台北站 (`O-A0006-002`)
* 海象監測資料 - 48 小時 / 30 天浮標站與潮位站海況監測資料 (`O-B0075-001`, `O-B0075-002`)

### 天氣警特報（Warnings）
* 天氣特報 - 各別縣市地區目前之天氣警特報情形 (`W-C0033-001`)
* 天氣特報 - 各別天氣警特報之內容及所影響之區域 (`W-C0033-002`)
* 天氣特報 - 豪大雨 (`W-C0033-003`)、低溫 (`W-C0033-004`)、高溫 (`W-C0033-005`)、陸上強風 (`W-C0033-006`)、濃霧 (`W-C0033-010`)

### 颱風（Typhoons）
* 颱風消息與警報 - 颱風警報 (`W-C0034-001`)
* 颱風消息與警報 - 熱帶氣旋路徑 (`W-C0034-005`)

### 地震海嘯（Earthquakes）
* 海嘯資訊資料 (`E-A0014-001`)
* 顯著有感地震報告 - 中文 / 英文 (`E-A0015-001`, `E-A0015-002`)
* 小區域有感地震報告 - 中文 / 英文 (`E-A0016-001`, `E-A0016-002`)

### 氣候（Climate）
* 30 天觀測資料 - 地面測站觀測資料 (`C-B0024-001`)
* 每日雨量 - 地面測站每日雨量資料 (`C-B0025-001`)
* 月平均 - 地面測站資料 (`C-B0027-001`)
* 氣象測站基本資料 - 有人 / 無人氣象測站基本資料 (`C-B0074-001`, `C-B0074-002`)

### 健康氣象（Health）
* 冷傷害指數及警示 - 五日 / 未來 72 小時逐 3 小時 (`F-A0085-002`, `F-A0085-003`)
* 溫差提醒指數及警示 - 五日 / 未來 72 小時逐 3 小時 (`F-A0085-004`, `F-A0085-005`)
* 熱傷害指數及警示 - 五日逐 3 小時 (`M-A0085-001`)

### 天文（Astronomy）
* 日出日沒時刻 (`A-B0062-001`)
* 月出月沒時刻 (`A-B0063-001`)

### 通用查詢
* 透過 `Client.Datastore(ctx, dataID, opts, &out)` 可存取任意 `/api/v1/rest/datastore/{dataID}` 端點

[CWA Open Data API documentation](https://opendata.cwa.gov.tw/dist/opendata-swagger.html) | [Developer Manual](https://opendata.cwa.gov.tw/devManual/instruction)

## Development

Requirements: Go (see `go.mod`), GNU Make, and [golangci-lint](https://golangci-lint.run/welcome/install/). actionlint runs through `go run`; `make actions-lock` needs the [gh-actions-lock](https://github.com/github/gh-actions-lock) extension.

```console
make help        # list all targets
make test        # unit tests with race detector and coverage
make lint        # golangci-lint
make actionlint  # lint GitHub Actions workflows
make check       # vet, lint, actionlint, and test
```

After changing anything under `.github/workflows/`, run `make actions-lock` to update `actions.lock`.

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/) and are checked by commitlint in CI. When a pull request is squash merged, its title (or, for a single-commit PR, the commit title) becomes the commit message on `master`, so PR titles must follow the same format too.

### Releasing

Pushing a `v*` tag runs [GoReleaser](https://goreleaser.com/), which creates a GitHub Release with a changelog grouped by commit type since the previous tag. Choose the version from the commits since the last release: a breaking change (`!`) or `feat` bumps the minor version (before 1.0), and only `fix` bumps the patch version. Update `libraryVersion` in `cwa.go` (sent in the User-Agent) before tagging.

```console
git tag v0.3.0
git push origin v0.3.0
```

See [GitHub Releases](https://github.com/minchao/go-cwa/releases) for the changelog.

## License

See the [LICENSE](LICENSE.md) file for license rights and limitations (MIT).
