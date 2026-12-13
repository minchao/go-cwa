package cwa

import (
	"context"
	"net/http"
)

const (
	// WarningCountyID is the county/city weather warnings status dataset ID.
	WarningCountyID = "W-C0033-001"

	// WarningContentID is the detailed weather warnings and affected areas dataset ID.
	WarningContentID = "W-C0033-002"
)

// WarningsService handles communication with the weather warning endpoints of the CWA API.
type WarningsService service

// WarningOptions specifies query parameters for W-C0033-001 and W-C0033-002.
type WarningOptions struct {
	Limit        int      `url:"limit,omitempty"`
	Offset       int      `url:"offset,omitempty"`
	LocationName []string `url:"locationName,comma,omitempty"`
	Phenomena    []string `url:"phenomena,comma,omitempty"`
}

// CountyWarningsResponse represents the response from W-C0033-001.
type CountyWarningsResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Location []CountyWarningLocation `json:"location"`
	} `json:"records"`
}

// CountyWarningLocation represents a county/city and its active weather hazards in W-C0033-001.
type CountyWarningLocation struct {
	LocationName     string                 `json:"locationName"`
	Geocode          float64                `json:"geocode"`
	HazardConditions CountyHazardConditions `json:"hazardConditions"`
}

// CountyHazardConditions wraps the list of hazards for a county/city.
type CountyHazardConditions struct {
	Hazards []CountyHazard `json:"hazards"`
}

// CountyHazard represents a single active hazard warning and its valid period.
type CountyHazard struct {
	Info      HazardInfo      `json:"info"`
	ValidTime HazardValidTime `json:"validTime"`
}

// HazardInfo describes the warning phenomena and significance.
type HazardInfo struct {
	Language     string `json:"language"`
	Phenomena    string `json:"phenomena"`
	Significance string `json:"significance"`
}

// HazardValidTime represents the start and end time of a warning.
type HazardValidTime struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

// GetCountyWarnings gets current weather warnings by county/city (W-C0033-001).
func (s *WarningsService) GetCountyWarnings(ctx context.Context, opts *WarningOptions) (*CountyWarningsResponse, *http.Response, error) {
	warnings := new(CountyWarningsResponse)
	resp, err := s.client.Datastore(ctx, WarningCountyID, opts, warnings)
	if err != nil {
		return nil, resp, err
	}
	return warnings, resp, nil
}

// WarningContentsResponse represents the response from W-C0033-002.
type WarningContentsResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Record []WarningRecord `json:"record"`
	} `json:"records"`
}

// WarningRecord represents a detailed weather warning bulletin in W-C0033-002.
type WarningRecord struct {
	DatasetInfo      WarningDatasetInfo      `json:"datasetInfo"`
	Contents         WarningContents         `json:"contents"`
	HazardConditions WarningHazardConditions `json:"hazardConditions"`
}

// WarningDatasetInfo holds metadata and timestamps for a warning bulletin.
type WarningDatasetInfo struct {
	DatasetDescription string          `json:"datasetDescription"`
	DatasetLanguage    string          `json:"datasetLanguage"`
	ValidTime          HazardValidTime `json:"validTime"`
	IssueTime          string          `json:"issueTime"`
	Update             string          `json:"update"`
}

// WarningContents wraps the warning bulletin text.
type WarningContents struct {
	Content WarningContent `json:"content"`
}

// WarningContent holds the language and body text of a warning bulletin.
type WarningContent struct {
	ContentLanguage string `json:"contentLanguage"`
	ContentText     string `json:"contentText"`
}

// WarningHazardConditions wraps the hazards list in W-C0033-002.
type WarningHazardConditions struct {
	Hazards WarningHazards `json:"hazards"`
}

// WarningHazards wraps the hazard slice in W-C0033-002.
type WarningHazards struct {
	Hazard []WarningHazard `json:"hazard"`
}

// WarningHazard holds hazard info and affected areas.
type WarningHazard struct {
	Info WarningHazardInfo `json:"info"`
}

// WarningHazardInfo extends HazardInfo with affected areas.
type WarningHazardInfo struct {
	Language      string               `json:"language"`
	Phenomena     string               `json:"phenomena"`
	Significance  string               `json:"significance"`
	AffectedAreas WarningAffectedAreas `json:"affectedAreas"`
}

// WarningAffectedAreas lists the areas affected by a weather warning.
type WarningAffectedAreas struct {
	Location []WarningAffectedLocation `json:"location"`
}

// WarningAffectedLocation names a single affected area.
type WarningAffectedLocation struct {
	LocationName string `json:"locationName"`
}

// GetWarningContents gets detailed weather warning bulletins and affected areas (W-C0033-002).
func (s *WarningsService) GetWarningContents(ctx context.Context, opts *WarningOptions) (*WarningContentsResponse, *http.Response, error) {
	warnings := new(WarningContentsResponse)
	resp, err := s.client.Datastore(ctx, WarningContentID, opts, warnings)
	if err != nil {
		return nil, resp, err
	}
	return warnings, resp, nil
}
