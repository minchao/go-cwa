package cwa

import (
	"context"
	"net/http"
)

const (
	// Tide1MonthID is the 1-month tide forecast dataset ID.
	Tide1MonthID = "F-A0021-001"
)

// TideForecastsService handles communication with the tide forecast endpoints of the CWA API.
type TideForecastsService service

// TideForecast1MonthOptions specifies query parameters for F-A0021-001.
// See https://opendata.cwa.gov.tw/opendatadoc/Forecast/F-A0021-001.pdf for valid LocationName/LocationID values.
// If LocationID is specified, LocationName is ignored by the API.
// If Date or HHMMSS is specified, TimeFrom and TimeTo are ignored by the API.
type TideForecast1MonthOptions struct {
	Limit          int      `url:"limit,omitempty"`
	Offset         int      `url:"offset,omitempty"`
	LocationName   []string `url:"LocationName,comma,omitempty"`
	LocationID     []string `url:"LocationId,comma,omitempty"`
	WeatherElement []string `url:"WeatherElement,comma,omitempty"` // LunarDate, TideRange, Tide, TideHeights
	TideRange      []string `url:"TideRange,comma,omitempty"`      // 大, 中, 小
	Sort           []string `url:"sort,comma,omitempty"`           // Date, DateTime
	Date           []string `url:"Date,comma,omitempty"`           // yyyy-MM-dd
	HHMMSS         []string `url:"hhmmss,comma,omitempty"`         // hh:mm:ss
	TimeFrom       string   `url:"timeFrom,omitempty"`             // yyyy-MM-ddThh:mm:ss
	TimeTo         string   `url:"timeTo,omitempty"`               // yyyy-MM-ddThh:mm:ss
}

// TideForecast1MonthResponse represents the response from F-A0021-001.
type TideForecast1MonthResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Dataid        string         `json:"dataid"`
		Note          string         `json:"note"`
		TideForecasts []TideForecast `json:"TideForecasts"`
	} `json:"records"`
}

// TideForecast wraps a single location's tide forecast.
type TideForecast struct {
	Location TideForecastLocation `json:"Location"`
}

// TideForecastLocation represents a tide station location and its daily forecast periods.
type TideForecastLocation struct {
	LocationID   string                  `json:"LocationId"`
	LocationName string                  `json:"LocationName"`
	Latitude     string                  `json:"Latitude"`
	Longitude    string                  `json:"Longitude"`
	TimePeriods  TideForecastTimePeriods `json:"TimePeriods"`
}

// TideForecastTimePeriods holds the daily tide forecast list.
type TideForecastTimePeriods struct {
	Daily []TideForecastDaily `json:"Daily"`
}

// TideForecastDaily represents one day's tide forecast.
type TideForecastDaily struct {
	Date      string             `json:"Date"`
	LunarDate string             `json:"LunarDate,omitempty"`
	TideRange string             `json:"TideRange,omitempty"`
	Time      []TideForecastTime `json:"Time,omitempty"`
}

// TideForecastTime represents a single high/low tide event.
type TideForecastTime struct {
	DateTime    string       `json:"DateTime"`
	Tide        string       `json:"Tide,omitempty"`
	TideHeights *TideHeights `json:"TideHeights,omitempty"`
}

// TideHeights holds tide height values relative to different vertical datums.
// Note: AboveTWVD is returned as a JSON string by CWA, whereas AboveLocalMSL and AboveChartDatum are JSON integers.
type TideHeights struct {
	AboveTWVD       string `json:"AboveTWVD"`
	AboveLocalMSL   int    `json:"AboveLocalMSL"`
	AboveChartDatum int    `json:"AboveChartDatum"`
}

// Get1MonthTide gets 1-month tide forecasts (F-A0021-001).
// See https://opendata.cwa.gov.tw/dist/opendata-swagger.html#/%E9%A0%90%E5%A0%B1/get_v1_rest_datastore_F_A0021_001
func (s *TideForecastsService) Get1MonthTide(ctx context.Context, opts *TideForecast1MonthOptions) (*TideForecast1MonthResponse, *http.Response, error) {
	forecast := new(TideForecast1MonthResponse)
	resp, err := s.client.Datastore(ctx, Tide1MonthID, opts, forecast)
	if err != nil {
		return nil, resp, err
	}
	return forecast, resp, nil
}
