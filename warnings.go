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

	// WarningHeavyRainID is the heavy rain advisory dataset ID.
	WarningHeavyRainID = "W-C0033-003"

	// WarningLowTempID is the low temperature advisory dataset ID.
	WarningLowTempID = "W-C0033-004"

	// WarningHighTempID is the high temperature advisory dataset ID.
	WarningHighTempID = "W-C0033-005"

	// WarningStrongWindID is the strong wind advisory dataset ID.
	WarningStrongWindID = "W-C0033-006"

	// WarningDenseFogID is the dense fog advisory dataset ID.
	WarningDenseFogID = "W-C0033-010"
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

// CAPWarningOptions specifies query parameters for CAP-format weather warnings
// (W-C0033-003, W-C0033-004, W-C0033-005, W-C0033-006, and W-C0033-010).
// Note: TownName and SeverityLevel are not applicable to W-C0033-010 (dense fog).
type CAPWarningOptions struct {
	Limit         int      `url:"limit,omitempty"`
	Offset        int      `url:"offset,omitempty"`
	Info          []string `url:"info,comma,omitempty"`
	Parameter     []string `url:"parameter,comma,omitempty"`
	Geocode       []string `url:"geocode,comma,omitempty"`
	CountyName    []string `url:"CountyName,comma,omitempty"`
	TownName      []string `url:"TownName,comma,omitempty"`
	SeverityLevel []string `url:"severity_level,comma,omitempty"`
	Expires       []bool   `url:"expires,comma,omitempty"`
}

// CAPWarningResponse represents the CAP-format response from W-C0033-003, 004, 005, 006, and 010.
type CAPWarningResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Info []CAPWarningInfo `json:"info"`
	} `json:"records"`
}

// CAPWarningInfo represents a single CAP alert info block.
type CAPWarningInfo struct {
	Language     string         `json:"language,omitempty"`
	Category     string         `json:"category,omitempty"`
	Event        string         `json:"event,omitempty"`
	ResponseType string         `json:"responseType,omitempty"`
	Urgency      string         `json:"urgency,omitempty"`
	Severity     string         `json:"severity,omitempty"`
	Certainty    string         `json:"certainty,omitempty"`
	EventCode    *CAPNameValue  `json:"eventCode,omitempty"`
	Effective    string         `json:"effective,omitempty"`
	Onset        string         `json:"onset,omitempty"`
	Expires      string         `json:"expires,omitempty"`
	SenderName   string         `json:"senderName,omitempty"`
	Headline     string         `json:"headline,omitempty"`
	Description  string         `json:"description,omitempty"`
	Instruction  string         `json:"instruction,omitempty"`
	Web          string         `json:"web,omitempty"`
	Parameter    []CAPNameValue `json:"parameter,omitempty"`
	Area         []CAPArea      `json:"area,omitempty"`
}

// CAPNameValue holds a valueName/value pair used in CAP eventCode, parameter, and geocode fields.
type CAPNameValue struct {
	ValueName string `json:"valueName"`
	Value     string `json:"value"`
}

// CAPArea describes a geographic area affected by a CAP warning.
type CAPArea struct {
	AreaDesc string        `json:"areaDesc"`
	Geocode  *CAPNameValue `json:"geocode,omitempty"`
}

func (s *WarningsService) getCAPWarning(ctx context.Context, dataID string, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error) {
	warnings := new(CAPWarningResponse)
	resp, err := s.client.Datastore(ctx, dataID, opts, warnings)
	if err != nil {
		return nil, resp, err
	}
	return warnings, resp, nil
}

// GetHeavyRainWarnings gets heavy rain advisories (W-C0033-003).
func (s *WarningsService) GetHeavyRainWarnings(ctx context.Context, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error) {
	return s.getCAPWarning(ctx, WarningHeavyRainID, opts)
}

// GetLowTempWarnings gets low temperature advisories (W-C0033-004).
func (s *WarningsService) GetLowTempWarnings(ctx context.Context, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error) {
	return s.getCAPWarning(ctx, WarningLowTempID, opts)
}

// GetHighTempWarnings gets high temperature advisories (W-C0033-005).
func (s *WarningsService) GetHighTempWarnings(ctx context.Context, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error) {
	return s.getCAPWarning(ctx, WarningHighTempID, opts)
}

// GetStrongWindWarnings gets strong wind advisories (W-C0033-006).
func (s *WarningsService) GetStrongWindWarnings(ctx context.Context, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error) {
	return s.getCAPWarning(ctx, WarningStrongWindID, opts)
}

// GetDenseFogWarnings gets dense fog advisories (W-C0033-010).
func (s *WarningsService) GetDenseFogWarnings(ctx context.Context, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error) {
	return s.getCAPWarning(ctx, WarningDenseFogID, opts)
}
