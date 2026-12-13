package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestEarthquakesService_GetSignificantEarthquakes(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", EarthquakeSignificantID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", EarthquakeSignificantID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"AreaName": "宜蘭縣,花蓮縣",
			"sort":     "OriginTime",
			"limit":    "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Earthquakes.GetSignificantEarthquakes(context.Background(), &EarthquakeOptions{
		Limit:    1,
		AreaName: []string{"宜蘭縣", "花蓮縣"},
		Sort:     "OriginTime",
	})
	if err != nil {
		t.Fatalf("GetSignificantEarthquakes returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestEarthquakesService_GetSmallAreaEarthquakes(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", EarthquakeSmallAreaID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", EarthquakeSmallAreaID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"AreaName": "花蓮縣",
			"limit":    "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Earthquakes.GetSmallAreaEarthquakes(context.Background(), &EarthquakeOptions{
		Limit:    1,
		AreaName: []string{"花蓮縣"},
	})
	if err != nil {
		t.Fatalf("GetSmallAreaEarthquakes returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestEarthquakesService_GetSignificantEarthquakesEN(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", EarthquakeSignificantENID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", EarthquakeSignificantENID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"AreaName": "宜蘭縣",
			"limit":    "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Earthquakes.GetSignificantEarthquakesEN(context.Background(), &EarthquakeOptions{
		Limit:    1,
		AreaName: []string{"宜蘭縣"},
	})
	if err != nil {
		t.Fatalf("GetSignificantEarthquakesEN returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestEarthquakesService_GetSmallAreaEarthquakesEN(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", EarthquakeSmallAreaENID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", EarthquakeSmallAreaENID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"AreaName": "花蓮縣",
			"limit":    "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Earthquakes.GetSmallAreaEarthquakesEN(context.Background(), &EarthquakeOptions{
		Limit:    1,
		AreaName: []string{"花蓮縣"},
	})
	if err != nil {
		t.Fatalf("GetSmallAreaEarthquakesEN returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestEarthquakesService_GetTsunamis(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", TsunamiID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", TsunamiID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"sort":  "OriginTime",
			"limit": "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Earthquakes.GetTsunamis(context.Background(), &TsunamiOptions{
		Limit: 1,
		Sort:  []string{"OriginTime"},
	})
	if err != nil {
		t.Fatalf("GetTsunamis returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}
