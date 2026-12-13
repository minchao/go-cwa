package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestTyphoonsService_GetTyphoonWarnings(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", TyphoonWarningID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", TyphoonWarningID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"headline":    "解除颱風警報",
			"typhoonName": "CHAMPI",
			"expires":     "true",
			"limit":       "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Typhoons.GetTyphoonWarnings(context.Background(), &TyphoonWarningOptions{
		Limit:       1,
		Headline:    "解除颱風警報",
		TyphoonName: []string{"CHAMPI"},
		Expires:     []bool{true},
	})
	if err != nil {
		t.Fatalf("GetTyphoonWarnings returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestTyphoonsService_GetTropicalCycloneTracks(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", TropicalCycloneTrackID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", TropicalCycloneTrackID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"Dataset": "AnalysisData,ForecastData",
			"sort":    "CwaTdNo",
			"limit":   "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Typhoons.GetTropicalCycloneTracks(context.Background(), &TropicalCycloneTrackOptions{
		Limit:   1,
		Dataset: []string{"AnalysisData", "ForecastData"},
		Sort:    []string{"CwaTdNo"},
	})
	if err != nil {
		t.Fatalf("GetTropicalCycloneTracks returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}
