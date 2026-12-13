package cwa

import (
	"context"
	"net/http"
)

const (
	// EarthquakeSignificantID is the significant felt earthquake report dataset ID (Traditional Chinese).
	EarthquakeSignificantID = "E-A0015-001"

	// EarthquakeSignificantENID is the significant felt earthquake report dataset ID (English).
	EarthquakeSignificantENID = "E-A0015-002"

	// EarthquakeSmallAreaID is the small-area felt earthquake report dataset ID (Traditional Chinese).
	EarthquakeSmallAreaID = "E-A0016-001"

	// EarthquakeSmallAreaENID is the small-area felt earthquake report dataset ID (English).
	EarthquakeSmallAreaENID = "E-A0016-002"
)

// EarthquakesService handles communication with the earthquake report endpoints of the CWA API.
type EarthquakesService service

// EarthquakeOptions specifies query parameters for E-A0015-001/002 and E-A0016-001/002.
type EarthquakeOptions struct {
	Limit       int      `url:"limit,omitempty"`
	Offset      int      `url:"offset,omitempty"`
	AreaName    []string `url:"AreaName,comma,omitempty"`
	StationName []string `url:"StationName,comma,omitempty"`
	Sort        string   `url:"sort,omitempty"` // OriginTime
	OriginTime  []string `url:"OriginTime,comma,omitempty"`
	TimeFrom    string   `url:"timeFrom,omitempty"`
	TimeTo      string   `url:"timeTo,omitempty"`
}

// EarthquakeResponse represents the response from E-A0015-001/002 and E-A0016-001/002.
type EarthquakeResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		DatasetDescription string       `json:"datasetDescription"`
		Earthquake         []Earthquake `json:"Earthquake"`
	} `json:"records"`
}

// Earthquake represents a single earthquake report entry.
type Earthquake struct {
	IssueTime        string              `json:"IssueTime,omitempty"`
	ValidTime        *EarthquakeTime     `json:"ValidTime,omitempty"`
	EarthquakeNo     int                 `json:"EarthquakeNo"`
	ReportType       string              `json:"ReportType"`
	ReportColor      string              `json:"ReportColor"`
	ReportContent    string              `json:"ReportContent"`
	ReportImageURI   string              `json:"ReportImageURI"`
	ReportRemark     string              `json:"ReportRemark"`
	Web              string              `json:"Web"`
	ShakemapImageURI string              `json:"ShakemapImageURI,omitempty"`
	EarthquakeInfo   EarthquakeInfo      `json:"EarthquakeInfo"`
	Intensity        EarthquakeIntensity `json:"Intensity"`
}

// EarthquakeTime holds the validity end timestamp of a report.
type EarthquakeTime struct {
	EndTime string `json:"EndTime"`
}

// EarthquakeInfo holds origin time, depth, epicenter, and magnitude details.
type EarthquakeInfo struct {
	OriginTime          string              `json:"OriginTime"`
	Source              string              `json:"Source"`
	FocalDepth          float64             `json:"FocalDepth"`
	Epicenter           EarthquakeEpicenter `json:"Epicenter"`
	EarthquakeMagnitude EarthquakeMagnitude `json:"EarthquakeMagnitude"`
}

// EarthquakeEpicenter describes the location and coordinates of the epicenter.
type EarthquakeEpicenter struct {
	Location           string  `json:"Location"`
	EpicenterLatitude  float64 `json:"EpicenterLatitude"`
	EpicenterLongitude float64 `json:"EpicenterLongitude"`
}

// EarthquakeMagnitude holds the magnitude scale and value.
type EarthquakeMagnitude struct {
	MagnitudeType  string  `json:"MagnitudeType"`
	MagnitudeValue float64 `json:"MagnitudeValue"`
}

// EarthquakeIntensity wraps the shaking areas reported for an earthquake.
type EarthquakeIntensity struct {
	ShakingArea []ShakingArea `json:"ShakingArea"`
}

// ShakingArea represents seismic intensity observations for a county/area.
type ShakingArea struct {
	AreaDesc      string      `json:"AreaDesc"`
	CountyName    string      `json:"CountyName"`
	InfoStatus    string      `json:"InfoStatus,omitempty"`
	AreaIntensity string      `json:"AreaIntensity"`
	EqStation     []EqStation `json:"EqStation"`
}

// EqStation represents an individual seismic station observation.
type EqStation struct {
	StationName       string        `json:"StationName"`
	StationID         string        `json:"StationID"`
	InfoStatus        string        `json:"InfoStatus,omitempty"`
	BackAzimuth       float64       `json:"BackAzimuth"`
	EpicenterDistance float64       `json:"EpicenterDistance"`
	SeismicIntensity  string        `json:"SeismicIntensity"`
	StationLatitude   float64       `json:"StationLatitude"`
	StationLongitude  float64       `json:"StationLongitude"`
	WaveImageURI      string        `json:"WaveImageURI,omitempty"`
	PGA               *GroundMotion `json:"pga,omitempty"`
	PGV               *GroundMotion `json:"pgv,omitempty"`
}

// GroundMotion holds peak ground acceleration (PGA) or velocity (PGV) components.
type GroundMotion struct {
	Unit          string  `json:"unit"`
	VComponent    float64 `json:"VComponent"`
	NSComponent   float64 `json:"NSComponent"`
	EWComponent   float64 `json:"EWComponent"`
	IntScaleValue float64 `json:"IntScaleValue"`
}

// GetSignificantEarthquakes gets significant felt earthquake reports (E-A0015-001).
func (s *EarthquakesService) GetSignificantEarthquakes(ctx context.Context, opts *EarthquakeOptions) (*EarthquakeResponse, *http.Response, error) {
	eq := new(EarthquakeResponse)
	resp, err := s.client.Datastore(ctx, EarthquakeSignificantID, opts, eq)
	if err != nil {
		return nil, resp, err
	}
	return eq, resp, nil
}

// GetSmallAreaEarthquakes gets small-area felt earthquake reports (E-A0016-001).
func (s *EarthquakesService) GetSmallAreaEarthquakes(ctx context.Context, opts *EarthquakeOptions) (*EarthquakeResponse, *http.Response, error) {
	eq := new(EarthquakeResponse)
	resp, err := s.client.Datastore(ctx, EarthquakeSmallAreaID, opts, eq)
	if err != nil {
		return nil, resp, err
	}
	return eq, resp, nil
}
