package cwa

import (
	"context"
	"net/http"
)

const (
	// StationObsWeatherID is the hourly weather station observation dataset ID.
	StationObsWeatherID = "O-A0001-001"

	// StationObsRainfallID is the rainfall station observation dataset ID.
	StationObsRainfallID = "O-A0002-001"

	// StationObsSynopticID is the 10-minute synoptic weather station observation dataset ID.
	StationObsSynopticID = "O-A0003-001"

	// StationObsUVIndexID is the daily maximum UV index dataset ID.
	StationObsUVIndexID = "O-A0005-001"

	// StationObsOzoneID is the Taipei station total ozone observation dataset ID.
	StationObsOzoneID = "O-A0006-002"
)

// StationObsService handles communication with observation station endpoints of the CWA API.
type StationObsService service

// ObsTime represents the observation timestamp object.
type ObsTime struct {
	DateTime string `json:"DateTime"`
}

// GeoInfo represents geographic metadata for an observation station.
type GeoInfo struct {
	Coordinates     []Coordinate `json:"Coordinates,omitempty"`
	StationAltitude string       `json:"StationAltitude,omitempty"`
	CountyName      string       `json:"CountyName,omitempty"`
	TownName        string       `json:"TownName,omitempty"`
	CountyCode      string       `json:"CountyCode,omitempty"`
	TownCode        string       `json:"TownCode,omitempty"`
}

// Coordinate represents a coordinate entry in GeoInfo.
type Coordinate struct {
	CoordinateName   string `json:"CoordinateName"`
	CoordinateFormat string `json:"CoordinateFormat"`
	StationLatitude  string `json:"StationLatitude"`
	StationLongitude string `json:"StationLongitude"`
}

// StationWeatherOptions specifies query parameters for O-A0001-001.
// If StationID is specified, StationName is ignored by the API.
type StationWeatherOptions struct {
	Limit          int      `url:"limit,omitempty"`
	Offset         int      `url:"offset,omitempty"`
	StationID      []string `url:"StationId,comma,omitempty"`
	StationName    []string `url:"StationName,comma,omitempty"`
	WeatherElement []string `url:"WeatherElement,comma,omitempty"`
	GeoInfo        []string `url:"GeoInfo,comma,omitempty"`
}

// StationWeatherResponse represents the response from O-A0001-001.
type StationWeatherResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Station []StationWeather `json:"Station"`
	} `json:"records"`
}

// StationWeather represents a single weather station observation entry in O-A0001-001.
type StationWeather struct {
	StationName    string                `json:"StationName"`
	StationID      string                `json:"StationId"`
	ObsTime        ObsTime               `json:"ObsTime"`
	GeoInfo        *GeoInfo              `json:"GeoInfo,omitempty"`
	WeatherElement StationWeatherElement `json:"WeatherElement"`
}

// StationWeatherElement holds the observed weather measurements for a station (O-A0001-001 and O-A0003-001).
type StationWeatherElement struct {
	Weather               string                `json:"Weather,omitempty"`
	VisibilityDescription string                `json:"VisibilityDescription,omitempty"`
	SunshineDuration      string                `json:"SunshineDuration,omitempty"`
	Now                   *StationPrecipitation `json:"Now,omitempty"`
	WindDirection         string                `json:"WindDirection,omitempty"`
	WindSpeed             string                `json:"WindSpeed,omitempty"`
	AirTemperature        string                `json:"AirTemperature,omitempty"`
	RelativeHumidity      string                `json:"RelativeHumidity,omitempty"`
	AirPressure           string                `json:"AirPressure,omitempty"`
	UVIndex               string                `json:"UVIndex,omitempty"`
	Max10MinAverage       *Max10MinAverage      `json:"Max10MinAverage,omitempty"`
	GustInfo              *GustInfo             `json:"GustInfo,omitempty"`
	DailyExtreme          *DailyExtreme         `json:"DailyExtreme,omitempty"`
}

// Max10MinAverage represents the maximum 10-minute average wind observation in O-A0003-001.
type Max10MinAverage struct {
	WindSpeed  string         `json:"WindSpeed"`
	OccurredAt GustOccurredAt `json:"Occurred_at"`
}

// StationPrecipitation holds a precipitation measurement string.
type StationPrecipitation struct {
	Precipitation string `json:"Precipitation"`
}

// GustInfo represents peak wind gust measurements.
type GustInfo struct {
	PeakGustSpeed string         `json:"PeakGustSpeed"`
	OccurredAt    GustOccurredAt `json:"Occurred_at"`
}

// GustOccurredAt records the direction and time of a peak gust.
type GustOccurredAt struct {
	WindDirection string `json:"WindDirection"`
	DateTime      string `json:"DateTime"`
}

// DailyExtreme holds daily high and low temperature extremes.
type DailyExtreme struct {
	DailyHigh *DailyTemperature `json:"DailyHigh,omitempty"`
	DailyLow  *DailyTemperature `json:"DailyLow,omitempty"`
}

// DailyTemperature wraps TemperatureInfo for daily high or low.
type DailyTemperature struct {
	TemperatureInfo TemperatureInfo `json:"TemperatureInfo"`
}

// TemperatureInfo holds an extreme temperature and when it occurred.
type TemperatureInfo struct {
	AirTemperature string     `json:"AirTemperature"`
	OccurredAt     OccurredAt `json:"Occurred_at"`
}

// OccurredAt holds a single DateTime string.
type OccurredAt struct {
	DateTime string `json:"DateTime"`
}

// GetWeather gets hourly weather station observation data (O-A0001-001).
func (s *StationObsService) GetWeather(ctx context.Context, opts *StationWeatherOptions) (*StationWeatherResponse, *http.Response, error) {
	obs := new(StationWeatherResponse)
	resp, err := s.client.Datastore(ctx, StationObsWeatherID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}

// GetSynopticWeather gets 10-minute synoptic weather station observation data (O-A0003-001).
func (s *StationObsService) GetSynopticWeather(ctx context.Context, opts *StationWeatherOptions) (*StationWeatherResponse, *http.Response, error) {
	obs := new(StationWeatherResponse)
	resp, err := s.client.Datastore(ctx, StationObsSynopticID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}

// StationRainfallOptions specifies query parameters for O-A0002-001.
// If StationID is specified, StationName is ignored by the API.
type StationRainfallOptions struct {
	Limit           int      `url:"limit,omitempty"`
	Offset          int      `url:"offset,omitempty"`
	StationID       []string `url:"StationId,comma,omitempty"`
	StationName     []string `url:"StationName,comma,omitempty"`
	RainfallElement []string `url:"RainfallElement,comma,omitempty"`
	GeoInfo         []string `url:"GeoInfo,comma,omitempty"`
}

// StationRainfallResponse represents the response from O-A0002-001.
type StationRainfallResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Station []StationRainfall `json:"Station"`
	} `json:"records"`
}

// StationRainfall represents a single rainfall station observation entry in O-A0002-001.
type StationRainfall struct {
	StationName     string                 `json:"StationName"`
	StationID       string                 `json:"StationId"`
	Maintainer      string                 `json:"Maintainer,omitempty"`
	ObsTime         ObsTime                `json:"ObsTime"`
	GeoInfo         *GeoInfo               `json:"GeoInfo,omitempty"`
	RainfallElement StationRainfallElement `json:"RainfallElement"`
}

// StationRainfallElement holds the observed rainfall accumulations for a station.
// Note: Past6Hr uses a capital "H" in the CWA JSON response.
type StationRainfallElement struct {
	Now       *StationPrecipitation `json:"Now,omitempty"`
	Past10Min *StationPrecipitation `json:"Past10Min,omitempty"`
	Past1hr   *StationPrecipitation `json:"Past1hr,omitempty"`
	Past3hr   *StationPrecipitation `json:"Past3hr,omitempty"`
	Past6Hr   *StationPrecipitation `json:"Past6Hr,omitempty"`
	Past12hr  *StationPrecipitation `json:"Past12hr,omitempty"`
	Past24hr  *StationPrecipitation `json:"Past24hr,omitempty"`
	Past2days *StationPrecipitation `json:"Past2days,omitempty"`
	Past3days *StationPrecipitation `json:"Past3days,omitempty"`
}

// GetRainfall gets rainfall station observation data (O-A0002-001).
func (s *StationObsService) GetRainfall(ctx context.Context, opts *StationRainfallOptions) (*StationRainfallResponse, *http.Response, error) {
	obs := new(StationRainfallResponse)
	resp, err := s.client.Datastore(ctx, StationObsRainfallID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}

// UVIndexOptions specifies query parameters for O-A0005-001.
type UVIndexOptions struct {
	Limit     int      `url:"limit,omitempty"`
	Offset    int      `url:"offset,omitempty"`
	StationID []string `url:"StationID,comma,omitempty"`
}

// UVIndexResponse represents the response from O-A0005-001.
type UVIndexResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		WeatherElement UVIndexWeatherElement `json:"weatherElement"`
	} `json:"records"`
}

// UVIndexWeatherElement holds the daily maximum UV index measurements across stations.
type UVIndexWeatherElement struct {
	ElementName string            `json:"elementName"`
	Date        string            `json:"Date"`
	Location    []UVIndexLocation `json:"location"`
}

// UVIndexLocation represents a single station's daily maximum UV index.
type UVIndexLocation struct {
	StationID string `json:"StationID"`
	UVIndex   string `json:"UVIndex"`
}

// GetUVIndex gets daily maximum UV index observations (O-A0005-001).
func (s *StationObsService) GetUVIndex(ctx context.Context, opts *UVIndexOptions) (*UVIndexResponse, *http.Response, error) {
	obs := new(UVIndexResponse)
	resp, err := s.client.Datastore(ctx, StationObsUVIndexID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}

// OzoneOptions specifies query parameters for O-A0006-002.
type OzoneOptions struct {
	Limit       int      `url:"limit,omitempty"`
	Offset      int      `url:"offset,omitempty"`
	ElementName []string `url:"elementName,comma,omitempty"`
	DataTime    []string `url:"dataTime,comma,omitempty"`
	Sort        string   `url:"sort,omitempty"` // dataTime
}

// OzoneResponse represents the response from O-A0006-002.
type OzoneResponse struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		DatasetInfo struct {
			DatasetDescription string `json:"datasetDescription"`
		} `json:"datasetInfo"`
		Location OzoneLocation `json:"location"`
	} `json:"records"`
}

// OzoneLocation holds ozone observations for the Taipei station.
type OzoneLocation struct {
	StationName    string         `json:"StationName"`
	WeatherElement []OzoneElement `json:"weatherElement"`
}

// OzoneElement represents a single ozone statistical series.
type OzoneElement struct {
	ElementName string      `json:"elementName"`
	Time        []OzoneTime `json:"time"`
}

// OzoneTime represents a single date/year ozone measurement entry.
type OzoneTime struct {
	Date  string `json:"Date"`
	Ozone string `json:"Ozone"`
}

// GetOzone gets Taipei station total ozone observation data (O-A0006-002).
func (s *StationObsService) GetOzone(ctx context.Context, opts *OzoneOptions) (*OzoneResponse, *http.Response, error) {
	obs := new(OzoneResponse)
	resp, err := s.client.Datastore(ctx, StationObsOzoneID, opts, obs)
	if err != nil {
		return nil, resp, err
	}
	return obs, resp, nil
}
