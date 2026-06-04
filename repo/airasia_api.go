package repo

import (
	"bc-flight-search/entity"
	"bc-flight-search/repo/types"
	"bc-flight-search/utils"
	"context"
	"fmt"
	"math/rand"
	"time"
)

type airAsiaProvider struct {
	timeout time.Duration
}

func NewAirAsiaProvider(timeout time.Duration) entity.FlightProvider {
	return &airAsiaProvider{
		timeout: timeout,
	}
}

func (p *airAsiaProvider) Name() string { return "AirAsia" }

func (p *airAsiaProvider) GetTimeout() time.Duration {
	return p.timeout
}

func (p *airAsiaProvider) Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error) {
	// Simulate Network Delay (50-150ms delay) and 90% success rate
	time.Sleep(time.Duration(rand.Intn(100)+50) * time.Millisecond)
	if rand.Float32() > 0.90 {
		return nil, fmt.Errorf("simulated network failure")
	}

	var response types.AirAsiaSearchResponse

	if err := response.ParseSearchResponse([]byte(types.AirAsiaSearchResponseExample)); err != nil {
		return nil, err
	}

	var normalizedFlights []entity.Flight

	for _, f := range response.Flights {
		depTime, _ := time.Parse(time.RFC3339, f.DepartTime)
		arrTime, _ := time.Parse(time.RFC3339, f.ArriveTime)

		durationMins := int(f.DurationHours * 60)
		stopCount := 0
		if !f.DirectFlight {
			stopCount = len(f.Stops)
		}

		flightCodePrefix := f.FlightCode
		if len(flightCodePrefix) > 2 {
			flightCodePrefix = flightCodePrefix[:2]
		}

		flight := entity.Flight{
			ID:           fmt.Sprintf("%s_%s", f.FlightCode, p.Name()),
			Provider:     p.Name(),
			Airline:      entity.Airline{Name: "AirAsia", Code: flightCodePrefix}, // inferred from flight code
			FlightNumber: f.FlightCode,
			Departure: entity.FlightEvent{
				Airport:   f.FromAirport,
				City:      airportCodeToCity(f.FromAirport),
				Datetime:  f.DepartTime,
				Timestamp: depTime.Unix(),
			},
			Arrival: entity.FlightEvent{
				Airport:   f.ToAirport,
				City:      airportCodeToCity(f.ToAirport),
				Datetime:  f.ArriveTime,
				Timestamp: arrTime.Unix(),
			},
			Duration: entity.Duration{
				TotalMinutes: durationMins,
				Formatted:    fmt.Sprintf("%dh %dm", durationMins/60, durationMins%60),
			},
			Stops: stopCount,
			Price: entity.Price{
				Amount:    f.PriceIdr,
				Currency:  "IDR",
				Formatted: utils.FormatIDR(f.PriceIdr),
			},
			AvailableSeats: f.Seats,
			CabinClass:     f.CabinClass,
			Baggage: entity.Baggage{
				CarryOn: "Cabin baggage only",
				Checked: "Additional fee",
			},
		}
		normalizedFlights = append(normalizedFlights, flight)
	}

	return normalizedFlights, nil
}
