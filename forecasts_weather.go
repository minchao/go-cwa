package cwa

import (
	"context"
	"net/http"
)

const (
	// F36HW is the 36-hour general weather forecast dataset ID.
	F36HW = "F-C0032-001"
)

// Township weather forecast dataset IDs: 3-day and 1-week per county/city
// (F-D0047-001 to F-D0047-087), all of Taiwan (F-D0047-089, F-D0047-091), and
// the multi-dataset query endpoint (F-D0047-093).
const (
	FTW3DayYilanCounty      = "F-D0047-001"
	FTW7DayYilanCounty      = "F-D0047-003"
	FTW3DayTaoyuanCity      = "F-D0047-005"
	FTW7DayTaoyuanCity      = "F-D0047-007"
	FTW3DayHsinchuCounty    = "F-D0047-009"
	FTW7DayHsinchuCounty    = "F-D0047-011"
	FTW3DayMiaoliCounty     = "F-D0047-013"
	FTW7DayMiaoliCounty     = "F-D0047-015"
	FTW3DayChanghuaCounty   = "F-D0047-017"
	FTW7DayChanghuaCounty   = "F-D0047-019"
	FTW3DayNantouCounty     = "F-D0047-021"
	FTW7DayNantouCounty     = "F-D0047-023"
	FTW3DayYunlinCounty     = "F-D0047-025"
	FTW7DayYunlinCounty     = "F-D0047-027"
	FTW3DayChiayiCounty     = "F-D0047-029"
	FTW7DayChiayiCounty     = "F-D0047-031"
	FTW3DayPingtungCounty   = "F-D0047-033"
	FTW7DayPingtungCounty   = "F-D0047-035"
	FTW3DayTaitungCounty    = "F-D0047-037"
	FTW7DayTaitungCounty    = "F-D0047-039"
	FTW3DayHualienCounty    = "F-D0047-041"
	FTW7DayHualienCounty    = "F-D0047-043"
	FTW3DayPenghuCounty     = "F-D0047-045"
	FTW7DayPenghuCounty     = "F-D0047-047"
	FTW3DayKeelungCity      = "F-D0047-049"
	FTW7DayKeelungCity      = "F-D0047-051"
	FTW3DayHsinchuCity      = "F-D0047-053"
	FTW7DayHsinchuCity      = "F-D0047-055"
	FTW3DayChiayiCity       = "F-D0047-057"
	FTW7DayChiayiCity       = "F-D0047-059"
	FTW3DayTaipeiCity       = "F-D0047-061"
	FTW7DayTaipeiCity       = "F-D0047-063"
	FTW3DayKaohsiungCity    = "F-D0047-065"
	FTW7DayKaohsiungCity    = "F-D0047-067"
	FTW3DayNewTaipeiCity    = "F-D0047-069"
	FTW7DayNewTaipeiCity    = "F-D0047-071"
	FTW3DayTaichungCity     = "F-D0047-073"
	FTW7DayTaichungCity     = "F-D0047-075"
	FTW3DayTainanCity       = "F-D0047-077"
	FTW7DayTainanCity       = "F-D0047-079"
	FTW3DayLienchiangCounty = "F-D0047-081"
	FTW7DayLienchiangCounty = "F-D0047-083"
	FTW3DayKinmenCounty     = "F-D0047-085"
	FTW7DayKinmenCounty     = "F-D0047-087"

	FTW3DayTaiwan = "F-D0047-089"
	FTW7DayTaiwan = "F-D0047-091"

	FTWTaiwan = "F-D0047-093"
)

// Forecast36HourOptions specifies query parameters for F-C0032-001 (36-hour weather forecast).
// If StartTime is specified, TimeFrom and TimeTo are ignored by the API.
type Forecast36HourOptions struct {
	Limit        int      `url:"limit,omitempty"`
	Offset       int      `url:"offset,omitempty"`
	LocationName []string `url:"locationName,comma,omitempty"`
	ElementName  []string `url:"elementName,comma,omitempty"`
	Sort         string   `url:"sort,omitempty"`
	StartTime    []string `url:"startTime,comma,omitempty"`
	TimeFrom     string   `url:"timeFrom,omitempty"`
	TimeTo       string   `url:"timeTo,omitempty"`
}

// Forecast36HourWeather represents the response from F-C0032-001.
type Forecast36HourWeather struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		DatasetDescription string                `json:"datasetDescription"`
		Location           []F36HWCountyLocation `json:"location"`
	} `json:"records"`
}

// F36HWCountyLocation represents a county/city entry in F-C0032-001.
type F36HWCountyLocation struct {
	LocationName   string                `json:"locationName"`
	WeatherElement []F36HWWeatherElement `json:"weatherElement"`
}

// F36HWWeatherElement represents a weather element in F-C0032-001.
type F36HWWeatherElement struct {
	ElementName string      `json:"elementName"`
	Time        []F36HWTime `json:"time"`
}

// F36HWTime represents a forecast time period in F-C0032-001.
type F36HWTime struct {
	StartTime string    `json:"startTime"`
	EndTime   string    `json:"endTime"`
	Parameter Parameter `json:"parameter"`
}

// Get36HourWeather gets 36-hour general weather forecasts (F-C0032-001).
func (s *ForecastsService) Get36HourWeather(ctx context.Context, opts *Forecast36HourOptions) (*Forecast36HourWeather, *http.Response, error) {
	forecast := new(Forecast36HourWeather)
	resp, err := s.client.Datastore(ctx, F36HW, opts, forecast)
	if err != nil {
		return nil, resp, err
	}
	return forecast, resp, nil
}

// TownshipForecastOptions specifies query parameters for F-D0047-001 through F-D0047-091.
// DataTime is only supported on 3-day forecast endpoints (odd IDs 001..089) and F-D0047-093.
// If StartTime or DataTime is specified, TimeFrom and TimeTo are ignored by the API.
type TownshipForecastOptions struct {
	Limit        int      `url:"limit,omitempty"`
	Offset       int      `url:"offset,omitempty"`
	LocationName []string `url:"LocationName,comma,omitempty"`
	ElementName  []string `url:"ElementName,comma,omitempty"`
	Sort         string   `url:"sort,omitempty"`
	StartTime    []string `url:"StartTime,comma,omitempty"`
	DataTime     []string `url:"DataTime,comma,omitempty"`
	TimeFrom     string   `url:"timeFrom,omitempty"`
	TimeTo       string   `url:"timeTo,omitempty"`
}

// TownshipsForecastOptions specifies query parameters for F-D0047-093.
// LocationID is required and must contain between 1 and 5 dataset IDs (F-D0047-001..F-D0047-091).
type TownshipsForecastOptions struct {
	LocationID []string `url:"locationId,comma,omitempty"`
	TownshipForecastOptions
}

// ForecastTownshipsWeather represents the response from F-D0047-001..091 and F-D0047-093.
type ForecastTownshipsWeather struct {
	Success string `json:"success"`
	Result  Result `json:"result"`
	Records struct {
		Locations []FTWCountyLocation `json:"Locations"`
	} `json:"records"`
}

// FTWCountyLocation represents a county/city dataset group in F-D0047 responses.
type FTWCountyLocation struct {
	DatasetDescription string               `json:"DatasetDescription"`
	LocationsName      *string              `json:"LocationsName,omitempty"`
	Dataid             string               `json:"Dataid"`
	Location           []FTWDatasetLocation `json:"Location"`
}

// FTWDatasetLocation represents a single township or county entry in F-D0047 responses.
type FTWDatasetLocation struct {
	LocationName   string              `json:"LocationName"`
	Geocode        string              `json:"Geocode"`
	Latitude       string              `json:"Latitude"`
	Longitude      string              `json:"Longitude"`
	WeatherElement []FTWWeatherElement `json:"WeatherElement"`
}

// FTWWeatherElement represents a weather element (named in Traditional Chinese) in F-D0047 responses.
type FTWWeatherElement struct {
	ElementName string    `json:"ElementName"`
	Time        []FTWTime `json:"Time"`
}

// FTWTime represents a forecast timestamp or time interval in F-D0047 responses.
type FTWTime struct {
	DataTime     *string           `json:"DataTime,omitempty"`
	StartTime    *string           `json:"StartTime,omitempty"`
	EndTime      *string           `json:"EndTime,omitempty"`
	ElementValue []FTWElementValue `json:"ElementValue,omitempty"`
}

// FTWElementValue holds the element-specific forecast values returned in F-D0047 responses.
type FTWElementValue struct {
	Temperature                string `json:"Temperature,omitempty"`
	MaxTemperature             string `json:"MaxTemperature,omitempty"`
	MinTemperature             string `json:"MinTemperature,omitempty"`
	DewPoint                   string `json:"DewPoint,omitempty"`
	RelativeHumidity           string `json:"RelativeHumidity,omitempty"`
	ApparentTemperature        string `json:"ApparentTemperature,omitempty"`
	MaxApparentTemperature     string `json:"MaxApparentTemperature,omitempty"`
	MinApparentTemperature     string `json:"MinApparentTemperature,omitempty"`
	ComfortIndex               string `json:"ComfortIndex,omitempty"`
	ComfortIndexDescription    string `json:"ComfortIndexDescription,omitempty"`
	MaxComfortIndex            string `json:"MaxComfortIndex,omitempty"`
	MaxComfortIndexDescription string `json:"MaxComfortIndexDescription,omitempty"`
	MinComfortIndex            string `json:"MinComfortIndex,omitempty"`
	MinComfortIndexDescription string `json:"MinComfortIndexDescription,omitempty"`
	WindSpeed                  string `json:"WindSpeed,omitempty"`
	BeaufortScale              string `json:"BeaufortScale,omitempty"`
	WindDirection              string `json:"WindDirection,omitempty"`
	ProbabilityOfPrecipitation string `json:"ProbabilityOfPrecipitation,omitempty"`
	Weather                    string `json:"Weather,omitempty"`
	WeatherCode                string `json:"WeatherCode,omitempty"`
	WeatherDescription         string `json:"WeatherDescription,omitempty"`
	UVIndex                    string `json:"UVIndex,omitempty"`
	UVExposureLevel            string `json:"UVExposureLevel,omitempty"`
}

// GetTownshipsWeatherByDataID gets township weather forecasts by dataset ID (F-D0047-001 through F-D0047-091).
// See https://opendata.cwa.gov.tw/devManual/datalist for the dataset list.
func (s *ForecastsService) GetTownshipsWeatherByDataID(ctx context.Context, dataID string, opts *TownshipForecastOptions) (*ForecastTownshipsWeather, *http.Response, error) {
	forecast := new(ForecastTownshipsWeather)
	resp, err := s.client.Datastore(ctx, dataID, opts, forecast)
	if err != nil {
		return nil, resp, err
	}
	return forecast, resp, nil
}

// GetTownshipsWeatherByLocations gets township weather forecasts across multiple counties (F-D0047-093).
// opts.LocationID must contain between 1 and 5 dataset IDs.
func (s *ForecastsService) GetTownshipsWeatherByLocations(ctx context.Context, opts *TownshipsForecastOptions) (*ForecastTownshipsWeather, *http.Response, error) {
	if opts == nil || len(opts.LocationID) < 1 || len(opts.LocationID) > 5 {
		return nil, nil, ErrInvalidLocationIDs
	}

	forecast := new(ForecastTownshipsWeather)
	resp, err := s.client.Datastore(ctx, FTWTaiwan, opts, forecast)
	if err != nil {
		return nil, resp, err
	}
	return forecast, resp, nil
}
