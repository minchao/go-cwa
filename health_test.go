package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestHealthService_DailyEndpoints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		dataID string
		call   func(s *HealthService, ctx context.Context, opts *HealthDailyOptions) (*HealthForecastResponse, *http.Response, error)
	}{
		{name: "ColdInjury5Day", dataID: HealthColdInjury5DayID, call: (*HealthService).GetColdInjury5Day},
		{name: "TempDiff5Day", dataID: HealthTempDiff5DayID, call: (*HealthService).GetTempDiff5Day},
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
					"CountyName": "臺北市",
					"sort":       "StartTime",
					"limit":      "1",
				})
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(testdata)
			})

			got, _, err := tc.call(c.Health, context.Background(), &HealthDailyOptions{
				Limit:      1,
				CountyName: []string{"臺北市"},
				Sort:       []string{"StartTime"},
			})
			if err != nil {
				t.Fatalf("Get%s returned error: %v", tc.name, err)
			}

			assertEqualJSON(t, testdata, got)
		})
	}
}

func TestHealthService_HourlyEndpoints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		dataID string
		call   func(s *HealthService, ctx context.Context, opts *HealthHourlyOptions) (*HealthForecastResponse, *http.Response, error)
	}{
		{name: "ColdInjury72Hour", dataID: HealthColdInjury72HourID, call: (*HealthService).GetColdInjury72Hour},
		{name: "TempDiff72Hour", dataID: HealthTempDiff72HourID, call: (*HealthService).GetTempDiff72Hour},
		{name: "HeatInjury5Day", dataID: HealthHeatInjury5DayID, call: (*HealthService).GetHeatInjury5Day},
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
					"CountyName": "臺北市",
					"sort":       "IssueTime",
					"limit":      "1",
				})
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(testdata)
			})

			got, _, err := tc.call(c.Health, context.Background(), &HealthHourlyOptions{
				Limit:      1,
				CountyName: []string{"臺北市"},
				Sort:       []string{"IssueTime"},
			})
			if err != nil {
				t.Fatalf("Get%s returned error: %v", tc.name, err)
			}

			assertEqualJSON(t, testdata, got)
		})
	}
}
