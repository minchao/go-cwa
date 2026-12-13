package cwa

import (
	"context"
	"net/http"
)

const (
	// MarineObs48HourID is the 48-hour buoy and tide station marine observation dataset ID.
	MarineObs48HourID = "O-B0075-001"

	// MarineObs30DayID is the 30-day buoy and tide station marine observation dataset ID.
	MarineObs30DayID = "O-B0075-002"
)

// MarineObsOptions specifies query parameters for O-B0075-001 and O-B0075-002.
type MarineObsOptions struct {
	Limit          int      `url:"limit,omitempty"`
	Offset         int      `url:"offset,omitempty"`
	StationID      []string `url:"StationID,comma,omitempty"`
	WeatherElement []string `url:"WeatherElement,comma,omitempty"`
	Sort           string   `url:"sort,omitempty"` // StationID, DataTime
	DataTime       []string `url:"DataTime,comma,omitempty"`
	TimeFrom       string   `url:"timeFrom,omitempty"`
	TimeTo         string   `url:"timeTo,omitempty"`
}

// MarineResult represents the PascalCase Result metadata returned by O-B0075-001 and O-B0075-002.
type MarineResult struct {
	ResourceID string        `json:"ResourceId"`
	Fields     []MarineField `json:"Fields"`
}

// MarineField describes a single field in MarineResult.Fields.
type MarineField struct {
	ID   string `json:"Id"`
	Type string `json:"Type"`
}

// MarineObsResponse represents the response from O-B0075-001 and O-B0075-002.
// Note: Unlike other CWA datastore endpoints, O-B0075 uses PascalCase top-level JSON keys
// (Success, Result, Records).
type MarineObsResponse struct {
	Success string       `json:"Success"`
	Result  MarineResult `json:"Result"`
	Records struct {
		SeaSurfaceObs struct {
			Location []MarineLocation `json:"Location"`
		} `json:"SeaSurfaceObs"`
	} `json:"Records"`
}

// MarineLocation represents a buoy or tide observation station and its time series.
type MarineLocation struct {
	Station         MarineStation     `json:"Station"`
	StationObsTimes MarineObsTimeList `json:"StationObsTimes"`
}

// MarineStation identifies a marine observation station.
type MarineStation struct {
	StationID string `json:"StationID"`
}

// MarineObsTimeList wraps the list of marine observation timestamps.
type MarineObsTimeList struct {
	StationObsTime []MarineObsTime `json:"StationObsTime"`
}

// MarineObsTime represents a single marine observation timestamp and measurements.
type MarineObsTime struct {
	DateTime        string                `json:"DateTime"`
	WeatherElements MarineWeatherElements `json:"WeatherElements"`
}

// MarineWeatherElements holds buoy and/or tide station measurements.
type MarineWeatherElements struct {
	TideHeight               string             `json:"TideHeight,omitempty"`
	TideLevel                string             `json:"TideLevel,omitempty"`
	SeaTemperature           string             `json:"SeaTemperature,omitempty"`
	Temperature              string             `json:"Temperature,omitempty"`
	StationPressure          string             `json:"StationPressure,omitempty"`
	WaveHeight               string             `json:"WaveHeight,omitempty"`
	WaveDirection            string             `json:"WaveDirection,omitempty"`
	WaveDirectionDescription string             `json:"WaveDirectionDescription,omitempty"`
	WavePeriod               string             `json:"WavePeriod,omitempty"`
	PrimaryAnemometer        *MarineAnemometer  `json:"PrimaryAnemometer,omitempty"`
	SeaCurrents              *MarineSeaCurrents `json:"SeaCurrents,omitempty"`
}

// MarineAnemometer holds wind measurements from a marine station's primary anemometer.
type MarineAnemometer struct {
	WindSpeed                string `json:"WindSpeed,omitempty"`
	WindScale                string `json:"WindScale,omitempty"`
	WindDirection            string `json:"WindDirection,omitempty"`
	WindDirectionDescription string `json:"WindDirectionDescription,omitempty"`
	MaximumWindSpeed         string `json:"MaximumWindSpeed,omitempty"`
	MaximumWindScale         string `json:"MaximumWindScale,omitempty"`
}

// MarineSeaCurrents wraps multi-layer ocean current measurements.
type MarineSeaCurrents struct {
	Layer []MarineCurrentLayer `json:"Layer"`
}

// MarineCurrentLayer represents ocean current measurements at a single depth layer.
type MarineCurrentLayer struct {
	LayerNumber                 string `json:"LayerNumber,omitempty"`
	CurrentDirection            string `json:"CurrentDirection,omitempty"`
	CurrentDirectionDescription string `json:"CurrentDirectionDescription,omitempty"`
	CurrentSpeed                string `json:"CurrentSpeed,omitempty"`
	CurrentSpeedInKnots         string `json:"CurrentSpeedInKnots,omitempty"`
}

// GetMarine48Hour gets 48-hour buoy and tide station marine observations (O-B0075-001).
func (s *StationObsService) GetMarine48Hour(ctx context.Context, opts *MarineObsOptions) (*MarineObsResponse, *http.Response, error) {
	obs := new(MarineObsResponse)
	resp, err := s.client.Datastore(ctx, MarineObs48HourID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}

// GetMarine30Day gets 30-day buoy and tide station marine observations (O-B0075-002).
func (s *StationObsService) GetMarine30Day(ctx context.Context, opts *MarineObsOptions) (*MarineObsResponse, *http.Response, error) {
	obs := new(MarineObsResponse)
	resp, err := s.client.Datastore(ctx, MarineObs30DayID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}
