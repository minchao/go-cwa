package cwa

import (
	"context"
	"net/http"
)

const (
	// Climate30DayObsID is the 30-day surface station observation dataset ID.
	Climate30DayObsID = "C-B0024-001"

	// ClimateDailyRainfallID is the surface station daily rainfall dataset ID.
	ClimateDailyRainfallID = "C-B0025-001"

	// ClimateMonthlyAvgID is the surface station monthly climate normal dataset ID.
	ClimateMonthlyAvgID = "C-B0027-001"

	// ClimateMannedStationsID is the manned weather stations metadata dataset ID.
	ClimateMannedStationsID = "C-B0074-001"

	// ClimateUnmannedStationsID is the unmanned weather stations metadata dataset ID.
	ClimateUnmannedStationsID = "C-B0074-002"
)

// ClimateService handles communication with the climate and station metadata endpoints of the CWA API.
type ClimateService service

// ClimateStationInfo identifies a surface climate observation station.
type ClimateStationInfo struct {
	StationID        string `json:"StationID"`
	StationName      string `json:"StationName"`
	StationNameEN    string `json:"StationNameEN"`
	StationAttribute string `json:"StationAttribute"`
}

// Climate30DayObsOptions specifies query parameters for C-B0024-001.
type Climate30DayObsOptions struct {
	Limit             int      `url:"limit,omitempty"`
	Offset            int      `url:"offset,omitempty"`
	StationID         []string `url:"StationID,comma,omitempty"`
	StationName       []string `url:"StationName,comma,omitempty"`
	WeatherElement    []string `url:"WeatherElement,comma,omitempty"`
	StatisticsElement []string `url:"StatisticsElement,comma,omitempty"` // Maximum, Minimum, Mean
	DateTime          []string `url:"DateTime,comma,omitempty"`
	Date              []string `url:"Date,comma,omitempty"`
	DataType          string   `url:"DataType,omitempty"` // stationObsTimes, stationObsStatistics
	TimeFrom          string   `url:"timeFrom,omitempty"`
	TimeTo            string   `url:"timeTo,omitempty"`
	Sort              []string `url:"sort,comma,omitempty"` // DateTime
}

// Climate30DayObsResponse represents the response from C-B0024-001.
type Climate30DayObsResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Location []Climate30DayObsLocation `json:"location"`
	} `json:"records"`
}

// Climate30DayObsLocation holds a station's hourly observations and daily statistics in C-B0024-001.
type Climate30DayObsLocation struct {
	Station              ClimateStationInfo      `json:"station"`
	StationObsTimes      *Climate30DayObsTimes   `json:"stationObsTimes,omitempty"`
	StationObsStatistics *Climate30DayStatistics `json:"stationObsStatistics,omitempty"`
}

// Climate30DayObsTimes wraps hourly observation entries in C-B0024-001.
type Climate30DayObsTimes struct {
	StationObsTime []Climate30DayObsTime `json:"stationObsTime"`
}

// Climate30DayObsTime represents a single hourly surface observation in C-B0024-001.
type Climate30DayObsTime struct {
	DateTime        string                  `json:"DateTime"`
	WeatherElements Climate30DayObsElements `json:"weatherElements"`
}

// Climate30DayObsElements holds hourly surface weather element values.
type Climate30DayObsElements struct {
	AirPressure      string `json:"AirPressure,omitempty"`
	AirTemperature   string `json:"AirTemperature,omitempty"`
	RelativeHumidity string `json:"RelativeHumidity,omitempty"`
	WindSpeed        string `json:"WindSpeed,omitempty"`
	WindDirection    string `json:"WindDirection,omitempty"`
	Precipitation    string `json:"Precipitation,omitempty"`
	SunshineDuration string `json:"SunshineDuration,omitempty"`
}

// Climate30DayStatistics holds daily temperature statistics in C-B0024-001.
type Climate30DayStatistics struct {
	AirTemperature *ClimateDailyTempStats `json:"AirTemperature,omitempty"`
}

// ClimateDailyTempStats wraps daily temperature statistics entries.
type ClimateDailyTempStats struct {
	Daily []ClimateDailyTemp `json:"daily"`
}

// ClimateDailyTemp holds daily max/min/mean air temperature values.
type ClimateDailyTemp struct {
	Date    string `json:"Date"`
	Maximum string `json:"Maximum,omitempty"`
	Minimum string `json:"Minimum,omitempty"`
	Mean    string `json:"Mean,omitempty"`
}

// Get30DayObs gets 30-day surface station observation data (C-B0024-001).
func (s *ClimateService) Get30DayObs(ctx context.Context, opts *Climate30DayObsOptions) (*Climate30DayObsResponse, *http.Response, error) {
	res := new(Climate30DayObsResponse)
	resp, err := s.client.Datastore(ctx, Climate30DayObsID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// ClimateDailyRainfallOptions specifies query parameters for C-B0025-001.
type ClimateDailyRainfallOptions struct {
	Limit       int      `url:"limit,omitempty"`
	Offset      int      `url:"offset,omitempty"`
	StationID   []string `url:"StationID,comma,omitempty"`
	StationName []string `url:"StationName,comma,omitempty"`
	Sort        []string `url:"sort,comma,omitempty"` // YearMonth, Date
	Date        []string `url:"Date,comma,omitempty"`
	YearMonth   []string `url:"YearMonth,comma,omitempty"`
	TimeFrom    string   `url:"timeFrom,omitempty"`
	TimeTo      string   `url:"timeTo,omitempty"`
	DataType    string   `url:"DataType,omitempty"` // stationObsTimes, stationObsStatistics
}

// ClimateDailyRainfallResponse represents the response from C-B0025-001.
type ClimateDailyRainfallResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Location []ClimateDailyRainfallLocation `json:"location"`
	} `json:"records"`
}

// ClimateDailyRainfallLocation holds a station's daily rainfall and monthly totals in C-B0025-001.
type ClimateDailyRainfallLocation struct {
	Station              ClimateStationInfo         `json:"station"`
	StationObsTimes      *ClimateDailyRainfallTimes `json:"stationObsTimes,omitempty"`
	StationObsStatistics *ClimateDailyRainfallStats `json:"stationObsStatistics,omitempty"`
}

// ClimateDailyRainfallTimes wraps daily rainfall entries.
type ClimateDailyRainfallTimes struct {
	StationObsTime []ClimateDailyRainfallTime `json:"stationObsTime"`
}

// ClimateDailyRainfallTime represents one day's precipitation observation.
type ClimateDailyRainfallTime struct {
	Date            string               `json:"Date"`
	WeatherElements StationPrecipitation `json:"weatherElements"`
}

// ClimateDailyRainfallStats holds monthly precipitation totals in C-B0025-001.
type ClimateDailyRainfallStats struct {
	Precipitation *ClimateMonthlyPrecipStats `json:"Precipitation,omitempty"`
}

// ClimateMonthlyPrecipStats wraps monthly precipitation total entries.
type ClimateMonthlyPrecipStats struct {
	Monthly []ClimateMonthlyPrecipTotal `json:"monthly"`
}

// ClimateMonthlyPrecipTotal holds a single year-month precipitation total.
type ClimateMonthlyPrecipTotal struct {
	YearMonth string `json:"YearMonth"`
	Total     string `json:"Total"`
}

// GetDailyRainfall gets surface station daily rainfall data (C-B0025-001).
func (s *ClimateService) GetDailyRainfall(ctx context.Context, opts *ClimateDailyRainfallOptions) (*ClimateDailyRainfallResponse, *http.Response, error) {
	res := new(ClimateDailyRainfallResponse)
	resp, err := s.client.Datastore(ctx, ClimateDailyRainfallID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// ClimateMonthlyAvgOptions specifies query parameters for C-B0027-001.
type ClimateMonthlyAvgOptions struct {
	Limit          int      `url:"limit,omitempty"`
	Offset         int      `url:"offset,omitempty"`
	StationID      []string `url:"StationID,comma,omitempty"`
	WeatherElement []string `url:"weatherElement,comma,omitempty"`
	Month          []string `url:"Month,comma,omitempty"`
}

// ClimateMonthlyAvgResponse represents the response from C-B0027-001.
type ClimateMonthlyAvgResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Data struct {
			SurfaceObs struct {
				Location []ClimateMonthlyAvgLocation `json:"location"`
			} `json:"surfaceObs"`
		} `json:"data"`
	} `json:"records"`
}

// ClimateMonthlyAvgLocation holds a station's multi-year monthly climate normals in C-B0027-001.
type ClimateMonthlyAvgLocation struct {
	Station              ClimateStationInfo     `json:"station"`
	StationObsStatistics ClimateMonthlyAvgStats `json:"stationObsStatistics"`
}

// ClimateMonthlyAvgStats holds per-element monthly climate statistics.
type ClimateMonthlyAvgStats struct {
	AirPressure      *ClimateMonthlyStatSeries `json:"AirPressure,omitempty"`
	AirTemperature   *ClimateMonthlyStatSeries `json:"AirTemperature,omitempty"`
	RelativeHumidity *ClimateMonthlyStatSeries `json:"RelativeHumidity,omitempty"`
	CloudAmount      *ClimateMonthlyStatSeries `json:"CloudAmount,omitempty"`
	SunshineDuration *ClimateMonthlyStatSeries `json:"SunshineDuration,omitempty"`
	Precipitation    *ClimateMonthlyStatSeries `json:"Precipitation,omitempty"`
	WindSpeed        *ClimateMonthlyStatSeries `json:"WindSpeed,omitempty"`
}

// ClimateMonthlyStatSeries holds the reference year range and monthly entries for a climate element.
type ClimateMonthlyStatSeries struct {
	StationStartYear int                     `json:"StationStartYear"`
	StationEndYear   int                     `json:"StationEndYear"`
	Monthly          []ClimateMonthlyStatRow `json:"monthly"`
}

// ClimateMonthlyStatRow represents one month's normal statistics for a climate element.
type ClimateMonthlyStatRow struct {
	Month        string `json:"Month"`
	Mean         string `json:"Mean,omitempty"`
	Maximum      string `json:"Maximum,omitempty"`
	Minimum      string `json:"Minimum,omitempty"`
	MaxGE30Days  string `json:"maxGE30Days,omitempty"`
	MeanGE25Days string `json:"meanGE25Days,omitempty"`
	MinLE10Days  string `json:"minLE10Days,omitempty"`
	Total        string `json:"Total,omitempty"`
	Accumulation string `json:"Accumulation,omitempty"`
	GE01Days     string `json:"GE01Days,omitempty"`
}

// GetMonthlyAverage gets surface station monthly climate normals (C-B0027-001).
func (s *ClimateService) GetMonthlyAverage(ctx context.Context, opts *ClimateMonthlyAvgOptions) (*ClimateMonthlyAvgResponse, *http.Response, error) {
	res := new(ClimateMonthlyAvgResponse)
	resp, err := s.client.Datastore(ctx, ClimateMonthlyAvgID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// ClimateStationsOptions specifies query parameters for C-B0074-001 and C-B0074-002.
type ClimateStationsOptions struct {
	Limit     int      `url:"limit,omitempty"`
	Offset    int      `url:"offset,omitempty"`
	StationID []string `url:"StationID,comma,omitempty"`
	Status    []string `url:"status,comma,omitempty"` // 現存測站, 已撤銷
}

// ClimateStationsResponse represents the response from C-B0074-001 and C-B0074-002.
type ClimateStationsResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Data struct {
			StationStatus struct {
				Station []ClimateStationMetadata `json:"station"`
			} `json:"stationStatus"`
		} `json:"data"`
	} `json:"records"`
}

// ClimateStationMetadata represents a manned or unmanned weather station's basic metadata.
type ClimateStationMetadata struct {
	StationID         string `json:"StationID"`
	StationName       string `json:"StationName"`
	StationNameEN     string `json:"StationNameEN"`
	StationAltitude   string `json:"StationAltitude"`
	StationLongitude  string `json:"StationLongitude"`
	StationLatitude   string `json:"StationLatitude"`
	CountyName        string `json:"CountyName"`
	Location          string `json:"Location"`
	StationStartDate  string `json:"StationStartDate"`
	StationEndDate    string `json:"StationEndDate"`
	Status            string `json:"status"`
	Notes             string `json:"Notes"`
	OriginalStationID string `json:"OriginalStationID"`
	NewStationID      string `json:"NewStationID"`
}

// GetMannedStations gets manned weather station metadata (C-B0074-001).
func (s *ClimateService) GetMannedStations(ctx context.Context, opts *ClimateStationsOptions) (*ClimateStationsResponse, *http.Response, error) {
	res := new(ClimateStationsResponse)
	resp, err := s.client.Datastore(ctx, ClimateMannedStationsID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// GetUnmannedStations gets unmanned weather station metadata (C-B0074-002).
func (s *ClimateService) GetUnmannedStations(ctx context.Context, opts *ClimateStationsOptions) (*ClimateStationsResponse, *http.Response, error) {
	res := new(ClimateStationsResponse)
	resp, err := s.client.Datastore(ctx, ClimateUnmannedStationsID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}
