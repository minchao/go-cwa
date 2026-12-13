package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestStationObsService_GetMarine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		dataID string
		call   func(s *StationObsService, ctx context.Context, opts *MarineObsOptions) (*MarineObsResponse, *http.Response, error)
	}{
		{name: "48Hour", dataID: MarineObs48HourID, call: (*StationObsService).GetMarine48Hour},
		{name: "30Day", dataID: MarineObs30DayID, call: (*StationObsService).GetMarine30Day},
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
					"StationID":      "C6AH2,1456",
					"WeatherElement": "WaveHeight,TideHeight",
					"sort":           "DataTime",
					"limit":          "2",
				})
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(testdata)
			})

			got, _, err := tc.call(c.StationObs, context.Background(), &MarineObsOptions{
				Limit:          2,
				StationID:      []string{"C6AH2", "1456"},
				WeatherElement: []string{"WaveHeight", "TideHeight"},
				Sort:           "DataTime",
			})
			if err != nil {
				t.Fatalf("GetMarine%s returned error: %v", tc.name, err)
			}

			assertEqualJSON(t, testdata, got)
		})
	}
}
