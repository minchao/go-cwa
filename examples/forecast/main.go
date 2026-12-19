// Command forecast prints township weather forecasts for selected locations.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	cwa "github.com/minchao/go-cwa"
)

func main() {
	token := os.Getenv("CWA_API_KEY")
	if token == "" {
		log.Fatal("please set CWA_API_KEY environment variable")
	}

	client := cwa.NewClient(token, nil)

	forecast, _, err := client.Forecasts.GetTownshipsWeatherByLocations(context.Background(), &cwa.TownshipsForecastOptions{
		LocationID: []string{cwa.FTW3DayChanghuaCounty},
		TownshipForecastOptions: cwa.TownshipForecastOptions{
			LocationName: []string{"伸港鄉", "彰化市"},
			ElementName:  []string{"溫度", "天氣現象", "3小時降雨機率"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, county := range forecast.Records.Locations {
		for _, loc := range county.Location {
			fmt.Printf("%s:\n", loc.LocationName)
			for _, elem := range loc.WeatherElement {
				if len(elem.Time) == 0 || len(elem.Time[0].ElementValue) == 0 {
					continue
				}
				fmt.Printf("  %s: %+v\n", elem.ElementName, elem.Time[0].ElementValue[0])
			}
		}
	}
}
