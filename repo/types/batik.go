package types

import (
	"encoding/json"
)

type BatikSearchResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Results []struct {
		FlightNumber      string `json:"flightNumber"`
		AirlineName       string `json:"airlineName"`
		AirlineIATA       string `json:"airlineIATA"`
		Origin            string `json:"origin"`
		Destination       string `json:"destination"`
		DepartureDateTime string `json:"departureDateTime"`
		ArrivalDateTime   string `json:"arrivalDateTime"`
		TravelTime        string `json:"travelTime"`
		NumberOfStops     int    `json:"numberOfStops"`
		Connections       []struct {
			StopAirport  string `json:"stopAirport"`
			StopDuration string `json:"stopDuration"`
		} `json:"connections,omitempty"`
		Fare struct {
			BasePrice    int    `json:"basePrice"`
			Taxes        int    `json:"taxes"`
			TotalPrice   int    `json:"totalPrice"`
			CurrencyCode string `json:"currencyCode"`
			Class        string `json:"class"`
		} `json:"fare"`
		SeatsAvailable  int      `json:"seatsAvailable"`
		AircraftModel   string   `json:"aircraftModel"`
		BaggageInfo     string   `json:"baggageInfo"`
		OnboardServices []string `json:"onboardServices"`
	} `json:"results"`
}

const BatikSearchResponseExample = `{
  "code": 200,
  "message": "OK",
  "results": [
    {
      "flightNumber": "ID6514",
      "airlineName": "Batik Air",
      "airlineIATA": "ID",
      "origin": "CGK",
      "destination": "DPS",
      "departureDateTime": "2025-12-15T07:15:00+0700",
      "arrivalDateTime": "2025-12-15T10:00:00+0800",
      "travelTime": "1h 45m",
      "numberOfStops": 0,
      "fare": {
        "basePrice": 980000,
        "taxes": 120000,
        "totalPrice": 1100000,
        "currencyCode": "IDR",
        "class": "Y"
      },
      "seatsAvailable": 32,
      "aircraftModel": "Airbus A320",
      "baggageInfo": "7kg cabin, 20kg checked",
      "onboardServices": [
        "Snack",
        "Beverage"
      ]
    }
  ]
}
`

func (b *BatikSearchResponse) ParseSearchResponse(file []byte) error {
	var response BatikSearchResponse
	err := json.Unmarshal(file, &response)
	if err != nil {
		return err
	}
	*b = response
	return nil
}
