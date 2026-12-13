package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestAstronomyService_GetSunriseSunset(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", SunriseSunsetID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", SunriseSunsetID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"CountyName": "臺北市",
			"Date":       "2026-12-13",
			"parameter":  "SunRiseTime,SunSetTime",
			"sort":       "CountyName,Date",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Astronomy.GetSunriseSunset(context.Background(), &SunriseSunsetOptions{
		CountyName: []string{"臺北市"},
		Date:       []string{"2026-12-13"},
		Parameter:  []string{"SunRiseTime", "SunSetTime"},
		Sort:       []string{"CountyName", "Date"},
	})
	if err != nil {
		t.Fatalf("GetSunriseSunset returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestAstronomyService_GetMoonriseMoonset(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", MoonriseMoonsetID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", MoonriseMoonsetID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"CountyName": "臺北市",
			"Date":       "2026-12-13",
			"parameter":  "MoonRiseTime,MoonSetTime",
			"sort":       "CountyName,Date",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Astronomy.GetMoonriseMoonset(context.Background(), &MoonriseMoonsetOptions{
		CountyName: []string{"臺北市"},
		Date:       []string{"2026-12-13"},
		Parameter:  []string{"MoonRiseTime", "MoonSetTime"},
		Sort:       []string{"CountyName", "Date"},
	})
	if err != nil {
		t.Fatalf("GetMoonriseMoonset returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}
