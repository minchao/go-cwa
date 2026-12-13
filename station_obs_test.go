package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestStationObsService_GetWeather(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", StationObsWeatherID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", StationObsWeatherID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"StationName":    "合歡山,淡水",
			"WeatherElement": "Weather,AirTemperature",
			"GeoInfo":        "CountyName,TownName",
			"limit":          "2",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.StationObs.GetWeather(context.Background(), &StationWeatherOptions{
		Limit:          2,
		StationName:    []string{"合歡山", "淡水"},
		WeatherElement: []string{"Weather", "AirTemperature"},
		GeoInfo:        []string{"CountyName", "TownName"},
	})
	if err != nil {
		t.Fatalf("GetWeather returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestStationObsService_GetRainfall(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", StationObsRainfallID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", StationObsRainfallID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"StationId":       "C1I230,C0A560",
			"RainfallElement": "Now,Past6hr,Past24hr",
			"limit":           "2",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.StationObs.GetRainfall(context.Background(), &StationRainfallOptions{
		Limit:           2,
		StationID:       []string{"C1I230", "C0A560"},
		RainfallElement: []string{"Now", "Past6hr", "Past24hr"},
	})
	if err != nil {
		t.Fatalf("GetRainfall returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestStationObsService_GetUVIndex(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", StationObsUVIndexID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", StationObsUVIndexID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"StationID": "467420,467280",
			"limit":     "2",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.StationObs.GetUVIndex(context.Background(), &UVIndexOptions{
		Limit:     2,
		StationID: []string{"467420", "467280"},
	})
	if err != nil {
		t.Fatalf("GetUVIndex returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}
