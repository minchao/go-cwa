package cwa

import (
	"context"
	"net/http"
)

const (
	// SunriseSunsetID is the annual daily sunrise and sunset dataset ID.
	SunriseSunsetID = "A-B0062-001"

	// MoonriseMoonsetID is the annual daily moonrise and moonset dataset ID.
	MoonriseMoonsetID = "A-B0063-001"
)

// AstronomyService handles communication with the astronomy endpoints of the CWA API.
type AstronomyService service

// SunriseSunsetOptions specifies query parameters for A-B0062-001.
// Date, TimeFrom, and TimeTo use yyyy-MM-dd format (maximum 180 days per request).
type SunriseSunsetOptions struct {
	Limit      int      `url:"limit,omitempty"`
	Offset     int      `url:"offset,omitempty"`
	CountyName []string `url:"CountyName,comma,omitempty"`
	Date       []string `url:"Date,comma,omitempty"`
	Parameter  []string `url:"parameter,comma,omitempty"`
	TimeFrom   string   `url:"timeFrom,omitempty"`
	TimeTo     string   `url:"timeTo,omitempty"`
	Sort       []string `url:"sort,comma,omitempty"` // CountyName, Date
}

// SunriseSunsetResponse represents the response from A-B0062-001.
type SunriseSunsetResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Dataid    string `json:"dataid"`
		Note      string `json:"note"`
		Locations struct {
			Location []SunriseSunsetLocation `json:"location"`
		} `json:"locations"`
	} `json:"records"`
}

// SunriseSunsetLocation holds daily sunrise/sunset records for a county/city.
type SunriseSunsetLocation struct {
	CountyName string              `json:"CountyName"`
	Time       []SunriseSunsetTime `json:"time"`
}

// SunriseSunsetTime represents a single day's sunrise, transit, sunset, and twilight data.
type SunriseSunsetTime struct {
	Date                   string `json:"Date"`
	BeginCivilTwilightTime string `json:"BeginCivilTwilightTime,omitempty"`
	SunRiseTime            string `json:"SunRiseTime,omitempty"`
	SunRiseAZ              string `json:"SunRiseAZ,omitempty"`
	SunTransitTime         string `json:"SunTransitTime,omitempty"`
	SunTransitAlt          string `json:"SunTransitAlt,omitempty"`
	SunSetTime             string `json:"SunSetTime,omitempty"`
	SunSetAZ               string `json:"SunSetAZ,omitempty"`
	EndCivilTwilightTime   string `json:"EndCivilTwilightTime,omitempty"`
}

// GetSunriseSunset gets daily sunrise and sunset times by county/city (A-B0062-001).
func (s *AstronomyService) GetSunriseSunset(ctx context.Context, opts *SunriseSunsetOptions) (*SunriseSunsetResponse, *http.Response, error) {
	res := new(SunriseSunsetResponse)
	resp, err := s.client.Datastore(ctx, SunriseSunsetID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}

// MoonriseMoonsetOptions specifies query parameters for A-B0063-001.
// Date, TimeFrom, and TimeTo use yyyy-MM-dd format (maximum 180 days per request).
type MoonriseMoonsetOptions struct {
	Limit      int      `url:"limit,omitempty"`
	Offset     int      `url:"offset,omitempty"`
	CountyName []string `url:"CountyName,comma,omitempty"`
	Date       []string `url:"Date,comma,omitempty"`
	Parameter  []string `url:"parameter,comma,omitempty"`
	TimeFrom   string   `url:"timeFrom,omitempty"`
	TimeTo     string   `url:"timeTo,omitempty"`
	Sort       []string `url:"sort,comma,omitempty"` // CountyName, Date
}

// MoonriseMoonsetResponse represents the response from A-B0063-001.
type MoonriseMoonsetResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Dataid    string `json:"dataid"`
		Note      string `json:"note"`
		Locations struct {
			Location []MoonriseMoonsetLocation `json:"location"`
		} `json:"locations"`
	} `json:"records"`
}

// MoonriseMoonsetLocation holds daily moonrise/moonset records for a county/city.
type MoonriseMoonsetLocation struct {
	CountyName string                `json:"CountyName"`
	Time       []MoonriseMoonsetTime `json:"time"`
}

// MoonriseMoonsetTime represents a single day's moonrise, transit, and moonset data.
type MoonriseMoonsetTime struct {
	Date            string `json:"Date"`
	MoonRiseTime    string `json:"MoonRiseTime,omitempty"`
	MoonRiseAZ      string `json:"MoonRiseAZ,omitempty"`
	MoonTransitTime string `json:"MoonTransitTime,omitempty"`
	MoonTransitAlt  string `json:"MoonTransitAlt,omitempty"`
	MoonSetTime     string `json:"MoonSetTime,omitempty"`
	MoonSetAZ       string `json:"MoonSetAZ,omitempty"`
}

// GetMoonriseMoonset gets daily moonrise and moonset times by county/city (A-B0063-001).
func (s *AstronomyService) GetMoonriseMoonset(ctx context.Context, opts *MoonriseMoonsetOptions) (*MoonriseMoonsetResponse, *http.Response, error) {
	res := new(MoonriseMoonsetResponse)
	resp, err := s.client.Datastore(ctx, MoonriseMoonsetID, opts, res)
	if err != nil {
		return nil, resp, err
	}
	return res, resp, nil
}
