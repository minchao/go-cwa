package cwa

// ForecastsService handles communication with the weather forecast endpoints of the CWA API.
type ForecastsService service

// Parameter represents a weather element parameter value in F-C0032-001 responses.
type Parameter struct {
	ParameterName  string  `json:"parameterName"`
	ParameterValue *string `json:"parameterValue,omitempty"`
	ParameterUnit  *string `json:"parameterUnit,omitempty"`
}
