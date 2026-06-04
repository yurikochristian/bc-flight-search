package types

import (
	"encoding/json"
)

type LionSearchResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AvailableFlights []struct {
			ID      string `json:"id"`
			Carrier struct {
				Name string `json:"name"`
				IATA string `json:"iata"`
			} `json:"carrier"`
			Route struct {
				From struct {
					Code string `json:"code"`
					Name string `json:"name"`
					City string `json:"city"`
				} `json:"from"`
				To struct {
					Code string `json:"code"`
					Name string `json:"name"`
					City string `json:"city"`
				} `json:"to"`
			} `json:"route"`
			Schedule struct {
				Departure         string `json:"departure"`
				DepartureTimezone string `json:"departure_timezone"`
				Arrival           string `json:"arrival"`
				ArrivalTimezone   string `json:"arrival_timezone"`
			} `json:"schedule"`
			FlightTime int  `json:"flight_time"`
			IsDirect   bool `json:"is_direct"`
			StopCount  int  `json:"stop_count"`
			Pricing    struct {
				Total    int    `json:"total"`
				Currency string `json:"currency"`
				FareType string `json:"fare_type"`
			} `json:"pricing"`
			SeatsLeft int    `json:"seats_left"`
			PlaneType string `json:"plane_type"`
			Services  struct {
				WifiAvailable    bool `json:"wifi_available"`
				MealsIncluded    bool `json:"meals_included"`
				BaggageAllowance struct {
					Cabin string `json:"cabin"`
					Hold  string `json:"hold"`
				} `json:"baggage_allowance"`
			} `json:"services"`
		} `json:"available_flights"`
	} `json:"data"`
}

const LionSearchResponseExample = `{
  "success": true,
  "data": {
    "available_flights": [
      {
        "id": "JT740",
        "carrier": {
          "name": "Lion Air",
          "iata": "JT"
        },
        "route": {
          "from": {
            "code": "CGK",
            "name": "Soekarno-Hatta International",
            "city": "Jakarta"
          },
          "to": {
            "code": "DPS",
            "name": "Ngurah Rai International",
            "city": "Denpasar"
          }
        },
        "schedule": {
          "departure": "2025-12-15T05:30:00",
          "departure_timezone": "Asia/Jakarta",
          "arrival": "2025-12-15T08:15:00",
          "arrival_timezone": "Asia/Makassar"
        },
        "flight_time": 105,
        "is_direct": true,
        "pricing": {
          "total": 950000,
          "currency": "IDR",
          "fare_type": "ECONOMY"
        },
        "seats_left": 45,
        "plane_type": "Boeing 737-900ER",
        "services": {
          "wifi_available": false,
          "meals_included": false,
          "baggage_allowance": {
            "cabin": "7 kg",
            "hold": "20 kg"
          }
        }
      }
    ]
  }
}
`

func (l *LionSearchResponse) ParseSearchResponse(file []byte) error {
	var response LionSearchResponse
	err := json.Unmarshal(file, &response)
	if err != nil {
		return err
	}
	*l = response
	return nil
}
