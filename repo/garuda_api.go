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

type garudaProvider struct {
	timeout time.Duration
}

func NewGarudaProvider(timeout time.Duration) entity.FlightProvider {
	return &garudaProvider{
		timeout: timeout,
	}
}

func (p *garudaProvider) Name() string { return "Garuda Indonesia" }

func (p *garudaProvider) GetTimeout() time.Duration {
	return p.timeout
}

func (p *garudaProvider) Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error) {
	// Simulate Network Delay (50-100ms)
	time.Sleep(time.Duration(rand.Intn(50)+50) * time.Millisecond)

	var response types.GarudaSearchResponse
	if err := response.ParseSearchResponse([]byte(types.GarudaSearchResponseExample)); err != nil {
		return nil, err
	}

	var normalizedFlights []entity.Flight

	for _, f := range response.Flights {
		depTime, _ := time.Parse(time.RFC3339, f.Departure.Time)
		arrTime, _ := time.Parse(time.RFC3339, f.Arrival.Time)

		flight := entity.Flight{
			ID:           fmt.Sprintf("%s_%s", f.FlightID, p.Name()),
			Provider:     p.Name(),
			Airline:      entity.Airline{Name: f.Airline, Code: f.AirlineCode},
			FlightNumber: f.FlightID,
			Departure: entity.FlightEvent{
				Airport:   f.Departure.Airport,
				City:      f.Departure.City,
				Datetime:  f.Departure.Time,
				Timestamp: depTime.Unix(),
			},
			Arrival: entity.FlightEvent{
				Airport:   f.Arrival.Airport,
				City:      f.Arrival.City,
				Datetime:  f.Arrival.Time,
				Timestamp: arrTime.Unix(),
			},
			Duration: entity.Duration{
				TotalMinutes: f.DurationMinutes,
				Formatted:    fmt.Sprintf("%dh %dm", f.DurationMinutes/60, f.DurationMinutes%60),
			},
			Stops: f.Stops,
			Price: entity.Price{
				Amount:    f.Price.Amount,
				Currency:  f.Price.Currency,
				Formatted: utils.FormatIDR(f.Price.Amount),
			},
			AvailableSeats: f.AvailableSeats,
			CabinClass:     f.FareClass,
			Aircraft:       f.Aircraft,
			Amenities:      f.Amenities,
			Baggage: entity.Baggage{
				CarryOn: fmt.Sprintf("%d piece(s)", f.Baggage.CarryOn),
				Checked: fmt.Sprintf("%d piece(s)", f.Baggage.Checked),
			},
		}
		normalizedFlights = append(normalizedFlights, flight)
	}

	return normalizedFlights, nil
}
