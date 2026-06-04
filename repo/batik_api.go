package repo

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"bc-flight-search/entity"
	"bc-flight-search/repo/types"
	"bc-flight-search/utils"
)

type batikAirProvider struct {
	timeout time.Duration
}

func NewBatikAirProvider(timeout time.Duration) entity.FlightProvider {
	return &batikAirProvider{
		timeout: timeout,
	}
}

func (p *batikAirProvider) Name() string { return "Batik Air" }

func (p *batikAirProvider) GetTimeout() time.Duration {
	return p.timeout
}

func (p *batikAirProvider) Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error) {
	// Simulate Network Delay (200-400ms)[cite: 3]
	time.Sleep(time.Duration(rand.Intn(200)+200) * time.Millisecond)

	var response types.BatikSearchResponse
	if err := response.ParseSearchResponse([]byte(types.BatikSearchResponseExample)); err != nil {
		return nil, err
	}

	var normalizedFlights []entity.Flight
	customISO := "2006-01-02T15:04:00-0700" // Matches Batik Air layout[cite: 5]

	for _, f := range response.Results {
		depTime, _ := time.Parse(customISO, f.DepartureDateTime)
		arrTime, _ := time.Parse(customISO, f.ArrivalDateTime)

		// Parse hours/minutes string ("1h 45m") to clean integer format[cite: 5]
		var h, m int
		fmt.Sscanf(f.TravelTime, "%dh %dm", &h, &m)
		durationMins := (h * 60) + m

		// Map booking cabin code class to readability context
		cabinClass := "economy"
		if f.Fare.Class != "Y" {
			cabinClass = "business"
		}

		flight := entity.Flight{
			ID:           fmt.Sprintf("%s_%s", f.FlightNumber, p.Name()),
			Provider:     p.Name(),
			Airline:      entity.Airline{Name: f.AirlineName, Code: f.AirlineIATA},
			FlightNumber: f.FlightNumber,
			Departure: entity.FlightEvent{
				Airport:   f.Origin,
				City:      airportCodeToCity(f.Origin),
				Datetime:  depTime.Format(time.RFC3339),
				Timestamp: depTime.Unix(),
			},
			Arrival: entity.FlightEvent{
				Airport:   f.Destination,
				City:      airportCodeToCity(f.Destination),
				Datetime:  arrTime.Format(time.RFC3339),
				Timestamp: arrTime.Unix(),
			},
			Duration: entity.Duration{
				TotalMinutes: durationMins,
				Formatted:    f.TravelTime,
			},
			Stops: f.NumberOfStops,
			Price: entity.Price{
				Amount:    f.Fare.TotalPrice,
				Currency:  f.Fare.CurrencyCode,
				Formatted: utils.FormatIDR(f.Fare.TotalPrice),
			},
			AvailableSeats: f.SeatsAvailable,
			CabinClass:     cabinClass,
			Aircraft:       f.AircraftModel,
			Amenities:      f.OnboardServices,
			Baggage: entity.Baggage{
				CarryOn: "7kg", // Parsed manually based on Batik payload format
				Checked: "20kg",
			},
		}
		normalizedFlights = append(normalizedFlights, flight)
	}

	return normalizedFlights, nil
}
