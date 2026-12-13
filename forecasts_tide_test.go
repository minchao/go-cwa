package cwa

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestTideForecastsService_Get1MonthTide(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", Tide1MonthID))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", Tide1MonthID), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"LocationName":   "宜蘭縣南澳鄉,新北市淡水區",
			"WeatherElement": "Tide,TideHeights",
			"TideRange":      "大,中",
			"sort":           "Date,DateTime",
			"timeFrom":       "2026-12-13T00:00:00",
			"timeTo":         "2026-12-20T00:00:00",
			"limit":          "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.TideForecasts.Get1MonthTide(context.Background(), &TideForecast1MonthOptions{
		Limit:          1,
		LocationName:   []string{"宜蘭縣南澳鄉", "新北市淡水區"},
		WeatherElement: []string{"Tide", "TideHeights"},
		TideRange:      []string{"大", "中"},
		Sort:           []string{"Date", "DateTime"},
		TimeFrom:       "2026-12-13T00:00:00",
		TimeTo:         "2026-12-20T00:00:00",
	})
	if err != nil {
		t.Fatalf("Get1MonthTide returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}
