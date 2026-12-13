package cwa

import (
	"context"
	"net/http"
)

const (
	// HealthColdInjury5DayID is the 5-day township cold injury index forecast dataset ID.
	HealthColdInjury5DayID = "F-A0085-002"

	// HealthColdInjury72HourID is the 72-hour (3-hourly) township cold injury index forecast dataset ID.
	HealthColdInjury72HourID = "F-A0085-003"

	// HealthTempDiff5DayID is the 5-day township temperature difference reminder dataset ID.
	HealthTempDiff5DayID = "F-A0085-004"

	// HealthTempDiff72HourID is the 72-hour (3-hourly) township temperature difference reminder dataset ID.
	HealthTempDiff72HourID = "F-A0085-005"

	// HealthHeatInjury5DayID is the 5-day (3-hourly) township heat injury index forecast dataset ID.
	HealthHeatInjury5DayID = "M-A0085-001"
)

// HealthService handles communication with the health weather index endpoints of the CWA API.
type HealthService service

// HealthDailyOptions specifies query parameters for 5-day health weather endpoints
// (F-A0085-002 and F-A0085-004).
type HealthDailyOptions struct {
	Limit           int      `url:"limit,omitempty"`
	Offset          int      `url:"offset,omitempty"`
	CountyName      []string `url:"CountyName,comma,omitempty"`
	TownName        []string `url:"TownName,comma,omitempty"`
	WeatherElements []string `url:"WeatherElements,comma,omitempty"`
	StartTime       []string `url:"StartTime,comma,omitempty"`
	TimeFrom        string   `url:"timeFrom,omitempty"`
	TimeTo          string   `url:"timeTo,omitempty"`
	Sort            []string `url:"sort,comma,omitempty"` // StartTime
}

// HealthHourlyOptions specifies query parameters for 3-hourly health weather endpoints
// (F-A0085-003, F-A0085-005, and M-A0085-001).
type HealthHourlyOptions struct {
	Limit           int      `url:"limit,omitempty"`
	Offset          int      `url:"offset,omitempty"`
	CountyName      []string `url:"CountyName,comma,omitempty"`
	TownName        []string `url:"TownName,comma,omitempty"`
	WeatherElements []string `url:"WeatherElements,comma,omitempty"`
	IssueTime       []string `url:"IssueTime,comma,omitempty"`
	TimeFrom        string   `url:"timeFrom,omitempty"`
	TimeTo          string   `url:"timeTo,omitempty"`
	Sort            []string `url:"sort,comma,omitempty"` // IssueTime
}

// HealthForecastResponse represents the response from F-A0085-002..005 and M-A0085-001.
type HealthForecastResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		DatasetDescription string                 `json:"datasetDescription"`
		DatasetID          string                 `json:"DatasetId"`
		Locations          []HealthCountyLocation `json:"Locations"`
	} `json:"records"`
}

// HealthCountyLocation groups township health weather forecasts by county/city.
type HealthCountyLocation struct {
	CountyName string               `json:"CountyName"`
	Location   []HealthTownLocation `json:"Location"`
}

// HealthTownLocation holds health weather forecast time entries for a single township.
type HealthTownLocation struct {
	TownName  string       `json:"TownName"`
	Geocode   string       `json:"Geocode"`
	Latitude  string       `json:"Latitude"`
	Longitude string       `json:"Longitude"`
	Time      []HealthTime `json:"Time"`
}

// HealthTime represents a single forecast timestamp or time interval for health indices.
type HealthTime struct {
	StartTime       string                `json:"StartTime,omitempty"`
	EndTime         string                `json:"EndTime,omitempty"`
	IssueTime       string                `json:"IssueTime,omitempty"`
	WeatherElements HealthWeatherElements `json:"WeatherElements"`
}

// HealthWeatherElements holds the index and warning values returned by health weather endpoints.
// Pointer fields distinguish omitted elements from explicit zero or empty-string values.
type HealthWeatherElements struct {
	ColdInjuryIndex              *int    `json:"ColdInjuryIndex,omitempty"`
	ColdInjuryWarning            *string `json:"ColdInjuryWarning,omitempty"`
	MaxTemperature               *int    `json:"MaxTemperature,omitempty"`
	MinTemperature               *int    `json:"MinTemperature,omitempty"`
	TemperatureDifferenceIndex   *int    `json:"TemperatureDifferenceIndex,omitempty"`
	TemperatureDifferenceWarning *string `json:"TemperatureDifferenceWarning,omitempty"`
	HeatInjuryIndex              *int    `json:"HeatInjuryIndex,omitempty"`
	HeatInjuryWarning            *string `json:"HeatInjuryWarning,omitempty"`
}

// GetColdInjury5Day gets 5-day township cold injury index forecasts (F-A0085-002).
func (s *HealthService) GetColdInjury5Day(ctx context.Context, opts *HealthDailyOptions) (*HealthForecastResponse, *http.Response, error) {
	res := new(HealthForecastResponse)
	resp, err := s.client.Datastore(ctx, HealthColdInjury5DayID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// GetColdInjury72Hour gets 72-hour (3-hourly) township cold injury index forecasts (F-A0085-003).
func (s *HealthService) GetColdInjury72Hour(ctx context.Context, opts *HealthHourlyOptions) (*HealthForecastResponse, *http.Response, error) {
	res := new(HealthForecastResponse)
	resp, err := s.client.Datastore(ctx, HealthColdInjury72HourID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// GetTempDiff5Day gets 5-day township temperature difference reminders (F-A0085-004).
func (s *HealthService) GetTempDiff5Day(ctx context.Context, opts *HealthDailyOptions) (*HealthForecastResponse, *http.Response, error) {
	res := new(HealthForecastResponse)
	resp, err := s.client.Datastore(ctx, HealthTempDiff5DayID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// GetTempDiff72Hour gets 72-hour (3-hourly) township temperature difference reminders (F-A0085-005).
func (s *HealthService) GetTempDiff72Hour(ctx context.Context, opts *HealthHourlyOptions) (*HealthForecastResponse, *http.Response, error) {
	res := new(HealthForecastResponse)
	resp, err := s.client.Datastore(ctx, HealthTempDiff72HourID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// GetHeatInjury5Day gets 5-day (3-hourly) township heat injury index forecasts (M-A0085-001).
func (s *HealthService) GetHeatInjury5Day(ctx context.Context, opts *HealthHourlyOptions) (*HealthForecastResponse, *http.Response, error) {
	res := new(HealthForecastResponse)
	resp, err := s.client.Datastore(ctx, HealthHeatInjury5DayID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}
