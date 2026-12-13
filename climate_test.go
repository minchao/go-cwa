package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestClimateService_Get30DayObs(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", Climate30DayObsID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", Climate30DayObsID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"StationID":      "466920",
			"WeatherElement": "AirTemperature,Precipitation",
			"sort":           "DateTime",
			"limit":          "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Climate.Get30DayObs(context.Background(), &Climate30DayObsOptions{
		Limit:          1,
		StationID:      []string{"466920"},
		WeatherElement: []string{"AirTemperature", "Precipitation"},
		Sort:           []string{"DateTime"},
	})
	if err != nil {
		t.Fatalf("Get30DayObs returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestClimateService_GetDailyRainfall(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", ClimateDailyRainfallID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", ClimateDailyRainfallID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"StationID": "466920",
			"sort":      "YearMonth,Date",
			"limit":     "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Climate.GetDailyRainfall(context.Background(), &ClimateDailyRainfallOptions{
		Limit:     1,
		StationID: []string{"466920"},
		Sort:      []string{"YearMonth", "Date"},
	})
	if err != nil {
		t.Fatalf("GetDailyRainfall returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestClimateService_GetMonthlyAverage(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", ClimateMonthlyAvgID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", ClimateMonthlyAvgID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"StationID":      "466920",
			"weatherElement": "AirTemperature,Precipitation",
			"Month":          "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Climate.GetMonthlyAverage(context.Background(), &ClimateMonthlyAvgOptions{
		StationID:      []string{"466920"},
		WeatherElement: []string{"AirTemperature", "Precipitation"},
		Month:          []string{"1"},
	})
	if err != nil {
		t.Fatalf("GetMonthlyAverage returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestClimateService_GetStations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		dataID string
		call   func(s *ClimateService, ctx context.Context, opts *ClimateStationsOptions) (*ClimateStationsResponse, *http.Response, error)
	}{
		{name: "Manned", dataID: ClimateMannedStationsID, call: (*ClimateService).GetMannedStations},
		{name: "Unmanned", dataID: ClimateUnmannedStationsID, call: (*ClimateService).GetUnmannedStations},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, mux := newTestServer(t)

			testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", tc.dataID))
			if err != nil {
				t.Fatalf("read testdata: %v", err)
			}

			mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", tc.dataID), func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodGet)
				testQueryValues(t, r, map[string]string{
					"status": "現存測站",
					"limit":  "2",
				})
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(testdata)
			})

			got, _, err := tc.call(c.Climate, context.Background(), &ClimateStationsOptions{
				Limit:  2,
				Status: []string{"現存測站"},
			})
			if err != nil {
				t.Fatalf("Get%sStations returned error: %v", tc.name, err)
			}

			assertEqualJSON(t, testdata, got)
		})
	}
}
