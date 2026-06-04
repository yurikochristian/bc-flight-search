package types

import (
	"encoding/json"
)

type GarudaSearchResponse struct {
	Status  string `json:"status"`
	Flights []struct {
		FlightID    string `json:"flight_id"`
		Airline     string `json:"airline"`
		AirlineCode string `json:"airline_code"`
		Departure   struct {
			Airport  string `json:"airport"`
			City     string `json:"city"`
			Time     string `json:"time"`
			Terminal string `json:"terminal"`
		} `json:"departure"`
		Arrival struct {
			Airport  string `json:"airport"`
			City     string `json:"city"`
			Time     string `json:"time"`
			Terminal string `json:"terminal"`
		} `json:"arrival"`
		DurationMinutes int    `json:"duration_minutes"`
		Stops           int    `json:"stops"`
		Aircraft        string `json:"aircraft"`
		Price           struct {
			Amount   int    `json:"amount"`
			Currency string `json:"currency"`
		} `json:"price"`
		AvailableSeats int    `json:"available_seats"`
		FareClass      string `json:"fare_class"`
		Baggage        struct {
			CarryOn int `json:"carry_on"`
			Checked int `json:"checked"`
		} `json:"baggage"`
		Amenities []string `json:"amenities"`
		Segments  []struct {
			FlightNumber  string `json:"flight_number"`
			DepartureCity string `json:"departure_city"`
			ArrivalCity   string `json:"arrival_city"`
			DepartureTime string `json:"departure_time"`
			ArrivalTime   string `json:"arrival_time"`
		} `json:"segments,omitempty"`
	} `json:"flights"`
}

const GarudaSearchResponseExample = `{
  "status": "success",
  "flights": [
    {
      "flight_id": "GA400",
      "airline": "Garuda Indonesia",
      "airline_code": "GA",
      "departure": {
        "airport": "CGK",
        "city": "Jakarta",
        "time": "2025-12-15T06:00:00+07:00",
        "terminal": "3"
      },
      "arrival": {
        "airport": "DPS",
        "city": "Denpasar",
        "time": "2025-12-15T08:50:00+08:00",
        "terminal": "I"
      },
      "duration_minutes": 110,
      "stops": 0,
      "aircraft": "Boeing 737-800",
      "price": {
        "amount": 1250000,
        "currency": "IDR"
      },
      "available_seats": 28,
      "fare_class": "economy",
      "baggage": {
        "carry_on": 1,
        "checked": 2
      },
      "amenities": [
        "wifi",
        "meal",
        "entertainment"
      ]
    }
  ]
}
`

func (g *GarudaSearchResponse) ParseSearchResponse(file []byte) error {
	var response GarudaSearchResponse
	err := json.Unmarshal(file, &response)
	if err != nil {
		return err
	}
	*g = response
	return nil
}
