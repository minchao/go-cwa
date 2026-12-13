package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestWarningsService_GetCountyWarnings(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", WarningCountyID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", WarningCountyID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"locationName": "臺中市,嘉義市",
			"phenomena":    "陸上強風,大雨",
			"limit":        "2",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Warnings.GetCountyWarnings(context.Background(), &WarningOptions{
		Limit:        2,
		LocationName: []string{"臺中市", "嘉義市"},
		Phenomena:    []string{"陸上強風", "大雨"},
	})
	if err != nil {
		t.Fatalf("GetCountyWarnings returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestWarningsService_GetWarningContents(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", WarningContentID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", WarningContentID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"phenomena": "陸上強風",
			"limit":     "2",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Warnings.GetWarningContents(context.Background(), &WarningOptions{
		Limit:     2,
		Phenomena: []string{"陸上強風"},
	})
	if err != nil {
		t.Fatalf("GetWarningContents returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestWarningsService_CAPWarnings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		dataID string
		call   func(s *WarningsService, ctx context.Context, opts *CAPWarningOptions) (*CAPWarningResponse, *http.Response, error)
	}{
		{name: "HeavyRain", dataID: WarningHeavyRainID, call: (*WarningsService).GetHeavyRainWarnings},
		{name: "LowTemp", dataID: WarningLowTempID, call: (*WarningsService).GetLowTempWarnings},
		{name: "HighTemp", dataID: WarningHighTempID, call: (*WarningsService).GetHighTempWarnings},
		{name: "StrongWind", dataID: WarningStrongWindID, call: (*WarningsService).GetStrongWindWarnings},
		{name: "DenseFog", dataID: WarningDenseFogID, call: (*WarningsService).GetDenseFogWarnings},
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
					"CountyName": "臺北市,新北市",
					"expires":    "true",
					"limit":      "1",
				})
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(testdata)
			})

			got, _, err := tc.call(c.Warnings, context.Background(), &CAPWarningOptions{
				Limit:      1,
				CountyName: []string{"臺北市", "新北市"},
				Expires:    []bool{true},
			})
			if err != nil {
				t.Fatalf("%s returned error: %v", tc.name, err)
			}

			assertEqualJSON(t, testdata, got)
		})
	}
}
