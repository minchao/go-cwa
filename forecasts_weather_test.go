package cwa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestForecastsService_Get36HourWeather(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", F36HW))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", F36HW), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"locationName": "宜蘭縣,臺北市",
			"elementName":  "Wx,PoP,CI,MinT,MaxT",
			"sort":         "time",
			"limit":        "1",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, resp, err := c.Forecasts.Get36HourWeather(context.Background(), &Forecast36HourOptions{
		LocationName: []string{"宜蘭縣", "臺北市"},
		ElementName:  []string{"Wx", "PoP", "CI", "MinT", "MaxT"},
		Sort:         "time",
		Limit:        1,
	})
	if err != nil {
		t.Fatalf("Get36HourWeather returned error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	assertEqualJSON(t, testdata, got)
}

func TestForecastsService_GetTownshipsWeatherByDataID_3Day(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", FTW3DayYilanCounty))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", FTW3DayYilanCounty), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"LocationName": "羅東鎮,宜蘭市",
			"ElementName":  "溫度,天氣現象,3小時降雨機率",
			"sort":         "time",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Forecasts.GetTownshipsWeatherByDataID(context.Background(), FTW3DayYilanCounty, &TownshipForecastOptions{
		LocationName: []string{"羅東鎮", "宜蘭市"},
		ElementName:  []string{"溫度", "天氣現象", "3小時降雨機率"},
		Sort:         "time",
	})
	if err != nil {
		t.Fatalf("GetTownshipsWeatherByDataID(3-day) returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestForecastsService_GetTownshipsWeatherByDataID_7Day(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", FTW7DayYilanCounty))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", FTW7DayYilanCounty), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"LocationName": "羅東鎮",
			"ElementName":  "平均溫度,最高溫度,紫外線指數",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Forecasts.GetTownshipsWeatherByDataID(context.Background(), FTW7DayYilanCounty, &TownshipForecastOptions{
		LocationName: []string{"羅東鎮"},
		ElementName:  []string{"平均溫度", "最高溫度", "紫外線指數"},
	})
	if err != nil {
		t.Fatalf("GetTownshipsWeatherByDataID(7-day) returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestForecastsService_GetTownshipsWeatherByLocations(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	testdata, err := os.ReadFile(fmt.Sprintf("./testdata/%s.json", FTWTaiwan))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", FTWTaiwan), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"locationId":   "F-D0047-033,F-D0047-029",
			"LocationName": "恆春鎮,阿里山鄉",
			"ElementName":  "溫度,天氣現象",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testdata)
	})

	got, _, err := c.Forecasts.GetTownshipsWeatherByLocations(context.Background(), &TownshipsForecastOptions{
		LocationID: []string{FTW3DayPingtungCounty, FTW3DayChiayiCounty},
		TownshipForecastOptions: TownshipForecastOptions{
			LocationName: []string{"恆春鎮", "阿里山鄉"},
			ElementName:  []string{"溫度", "天氣現象"},
		},
	})
	if err != nil {
		t.Fatalf("GetTownshipsWeatherByLocations returned error: %v", err)
	}

	assertEqualJSON(t, testdata, got)
}

func TestForecastsService_GetTownshipsWeatherByLocations_validation(t *testing.T) {
	t.Parallel()
	c := NewClient("token", nil)

	tests := []struct {
		name string
		opts *TownshipsForecastOptions
	}{
		{name: "nil opts", opts: nil},
		{name: "empty locationId", opts: &TownshipsForecastOptions{}},
		{name: "too many locationIds", opts: &TownshipsForecastOptions{
			LocationID: []string{
				FTW3DayYilanCounty, FTW7DayYilanCounty, FTW3DayTaoyuanCity,
				FTW7DayTaoyuanCity, FTW3DayHsinchuCounty, FTW7DayHsinchuCounty,
			},
		}},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, _, err := c.Forecasts.GetTownshipsWeatherByLocations(context.Background(), tc.opts)
			if !errors.Is(err, ErrInvalidLocationIDs) {
				t.Errorf("error = %v, want %v", err, ErrInvalidLocationIDs)
			}
		})
	}
}

func TestForecastsService_httpErrorPreservesResponse(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	mux.HandleFunc(fmt.Sprintf("/api/v1/rest/datastore/%s", F36HW), func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("too many requests"))
	})

	got, resp, err := c.Forecasts.Get36HourWeather(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for HTTP 429")
	}
	if got != nil {
		t.Errorf("expected nil result on error, got %+v", got)
	}
	if resp == nil || resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected HTTP 429 response to be preserved, got %v", resp)
	}
}
