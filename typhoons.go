package cwa

import (
	"context"
	"net/http"
)

const (
	// TyphoonWarningID is the typhoon warning CAP dataset ID.
	TyphoonWarningID = "W-C0034-001"

	// TropicalCycloneTrackID is the tropical cyclone track dataset ID.
	TropicalCycloneTrackID = "W-C0034-005"
)

// TyphoonsService handles communication with the typhoon warning and track endpoints of the CWA API.
type TyphoonsService service

// TyphoonWarningOptions specifies query parameters for W-C0034-001.
type TyphoonWarningOptions struct {
	Limit          int      `url:"limit,omitempty"`
	Offset         int      `url:"offset,omitempty"`
	Info           []string `url:"info,comma,omitempty"`
	Parameter      []string `url:"parameter,comma,omitempty"`
	AreaDesc       []string `url:"areaDesc,comma,omitempty"`
	Geocode        []string `url:"geocode,comma,omitempty"`
	Headline       string   `url:"headline,omitempty"`
	Expires        []bool   `url:"expires,comma,omitempty"`
	Description    []string `url:"description,comma,omitempty"`
	CwaTyNo        int      `url:"cwaTyNo,omitempty"`
	TyphoonName    []string `url:"typhoonName,comma,omitempty"`
	CwaTyphoonName []string `url:"cwaTyphoonName,comma,omitempty"`
}

// TyphoonWarningResponse represents the response from W-C0034-001.
type TyphoonWarningResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Info []TyphoonWarningInfo `json:"info"`
	} `json:"records"`
}

// TyphoonWarningInfo represents a CAP alert info block for a typhoon warning.
type TyphoonWarningInfo struct {
	Language     string                `json:"language,omitempty"`
	Category     string                `json:"category,omitempty"`
	Event        string                `json:"event,omitempty"`
	ResponseType string                `json:"responseType,omitempty"`
	Urgency      string                `json:"urgency,omitempty"`
	Severity     string                `json:"severity,omitempty"`
	Certainty    string                `json:"certainty,omitempty"`
	EventCode    *CAPNameValue         `json:"eventCode,omitempty"`
	Effective    string                `json:"effective,omitempty"`
	Onset        string                `json:"onset,omitempty"`
	Expires      string                `json:"expires,omitempty"`
	SenderName   string                `json:"senderName,omitempty"`
	Headline     string                `json:"headline,omitempty"`
	Description  *TyphoonWarningDetail `json:"description,omitempty"`
	Instruction  string                `json:"instruction,omitempty"`
	Web          string                `json:"web,omitempty"`
	Parameter    []CAPNameValue        `json:"parameter,omitempty"`
	Area         []CAPArea             `json:"area,omitempty"`
}

// TyphoonWarningDetail holds structured text sections and typhoon-info metadata.
type TyphoonWarningDetail struct {
	Section     []TyphoonTextSection `json:"section,omitempty"`
	TyphoonInfo []TyphoonInfoGroup   `json:"typhoon-info,omitempty"`
}

// TyphoonTextSection holds a titled text section in a typhoon warning.
type TyphoonTextSection struct {
	Title string `json:"title"`
	Value string `json:"value"`
}

// TyphoonInfoGroup wraps structured sections inside typhoon-info.
type TyphoonInfoGroup struct {
	Section []TyphoonInfoSection `json:"section,omitempty"`
}

// TyphoonInfoSection holds either a simple title/value pair or structured analysis/prediction data.
type TyphoonInfoSection struct {
	Title          string             `json:"title"`
	Value          string             `json:"value,omitempty"`
	TyphoonName    string             `json:"typhoon_name,omitempty"`
	CwaTyphoonName string             `json:"cwa_typhoon_name,omitempty"`
	Analysis       *TyphoonWarningFix `json:"analysis,omitempty"`
	Prediction     *TyphoonWarningFix `json:"prediction,omitempty"`
}

// TyphoonWarningFix holds observed (analysis) or forecasted (prediction) typhoon parameters.
type TyphoonWarningFix struct {
	Time          string             `json:"time,omitempty"`
	Position      string             `json:"position,omitempty"`
	Gust          *TyphoonUnitValue  `json:"gust,omitempty"`
	Pressure      *TyphoonUnitValue  `json:"pressure,omitempty"`
	Scale         []TyphoonLangValue `json:"scale,omitempty"`
	MaxWinds      *TyphoonUnitValue  `json:"max_winds,omitempty"`
	RadiusOf15mps *TyphoonUnitValue  `json:"radius_of_15mps,omitempty"`
	RadiusOf25mps *TyphoonUnitValue  `json:"radius_of_25mps,omitempty"`
}

// TyphoonUnitValue holds a numeric string and its unit.
type TyphoonUnitValue struct {
	Value string `json:"value"`
	Unit  string `json:"unit"`
}

// TyphoonLangValue holds a localized string value.
type TyphoonLangValue struct {
	Value string `json:"value"`
	Lang  string `json:"lang"`
}

// GetTyphoonWarnings gets typhoon warning bulletins (W-C0034-001).
func (s *TyphoonsService) GetTyphoonWarnings(ctx context.Context, opts *TyphoonWarningOptions) (*TyphoonWarningResponse, *http.Response, error) {
	warnings := new(TyphoonWarningResponse)
	resp, err := s.client.Datastore(ctx, TyphoonWarningID, opts, warnings)
	if err != nil {
		return nil, resp, err
	}
	return warnings, resp, nil
}

// TropicalCycloneTrackOptions specifies query parameters for W-C0034-005.
type TropicalCycloneTrackOptions struct {
	Limit        int      `url:"limit,omitempty"`
	Offset       int      `url:"offset,omitempty"`
	CwaTdNo      int      `url:"CwaTdNo,omitempty"`
	Dataset      []string `url:"Dataset,comma,omitempty"` // AnalysisData, ForecastData
	DateTime     []string `url:"DateTime,comma,omitempty"`
	ForecastHour []string `url:"ForecastHour,comma,omitempty"`
	TimeFrom     string   `url:"timeFrom,omitempty"`
	TimeTo       string   `url:"timeTo,omitempty"`
	Sort         []string `url:"sort,comma,omitempty"` // CwaTdNo
}

// TropicalCycloneTrackResponse represents the response from W-C0034-005.
type TropicalCycloneTrackResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Dataid           string `json:"dataid"`
		Note             string `json:"note"`
		TropicalCyclones struct {
			TropicalCyclone []TropicalCyclone `json:"TropicalCyclone"`
		} `json:"TropicalCyclones"`
	} `json:"records"`
}

// TropicalCyclone holds analysis and forecast track fixes for a single cyclone.
type TropicalCyclone struct {
	Year           string                  `json:"Year,omitempty"`
	TyphoonName    string                  `json:"TyphoonName,omitempty"`
	CwaTyphoonName string                  `json:"CwaTyphoonName,omitempty"`
	CwaTdNo        string                  `json:"CwaTdNo,omitempty"`
	CwaTyNo        string                  `json:"CwaTyNo,omitempty"`
	AnalysisData   *TropicalCycloneFixList `json:"AnalysisData,omitempty"`
	ForecastData   *TropicalCycloneFixList `json:"ForecastData,omitempty"`
}

// TropicalCycloneFixList wraps a list of cyclone track fixes.
type TropicalCycloneFixList struct {
	Fix []TropicalCycloneFix `json:"Fix"`
}

// TropicalCycloneFix represents a single analysis or forecast position fix.
type TropicalCycloneFix struct {
	DateTime                   string                 `json:"DateTime,omitempty"`
	InitialTime                string                 `json:"InitialTime,omitempty"`
	ForecastHour               string                 `json:"ForecastHour,omitempty"`
	CoordinateLongitude        string                 `json:"CoordinateLongitude,omitempty"`
	CoordinateLatitude         string                 `json:"CoordinateLatitude,omitempty"`
	MaxWindSpeed               string                 `json:"MaxWindSpeed,omitempty"`
	MaxGustSpeed               string                 `json:"MaxGustSpeed,omitempty"`
	Pressure                   string                 `json:"Pressure,omitempty"`
	MovingSpeed                string                 `json:"MovingSpeed,omitempty"`
	MovingDirection            string                 `json:"MovingDirection,omitempty"`
	MovingPrediction           []TyphoonLangValue     `json:"MovingPrediction,omitempty"`
	StateTransfer              []TyphoonLangValue     `json:"StateTransfer,omitempty"`
	Circle15ms                 *TropicalCycloneCircle `json:"Circle15ms,omitempty"`
	Circle25ms                 *TropicalCycloneCircle `json:"Circle25ms,omitempty"`
	Radius70PercentProbability string                 `json:"Radius70PercentProbability,omitempty"`
}

// TropicalCycloneCircle holds a storm wind radius and optional quadrant breakdown.
type TropicalCycloneCircle struct {
	Radius        string                        `json:"Radius,omitempty"`
	QuadrantRadii *TropicalCycloneQuadrantRadii `json:"QuadrantRadii,omitempty"`
}

// TropicalCycloneQuadrantRadii wraps quadrant-specific wind radii.
type TropicalCycloneQuadrantRadii struct {
	Radius []TropicalCycloneDirRadius `json:"Radius"`
}

// TropicalCycloneDirRadius holds a directional wind radius entry.
type TropicalCycloneDirRadius struct {
	Dir   string `json:"dir"`
	Value string `json:"value"`
}

// GetTropicalCycloneTracks gets tropical cyclone analysis and forecast tracks (W-C0034-005).
func (s *TyphoonsService) GetTropicalCycloneTracks(ctx context.Context, opts *TropicalCycloneTrackOptions) (*TropicalCycloneTrackResponse, *http.Response, error) {
	tracks := new(TropicalCycloneTrackResponse)
	resp, err := s.client.Datastore(ctx, TropicalCycloneTrackID, opts, tracks)
	if err != nil {
		return nil, resp, err
	}
	return tracks, resp, nil
}
