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

type lionAirProvider struct {
	timeout time.Duration
}

func NewLionAirProvider(timeout time.Duration) entity.FlightProvider {
	return &lionAirProvider{
		timeout: timeout,
	}
}

func (p *lionAirProvider) Name() string { return "Lion Air" }

func (p *lionAirProvider) GetTimeout() time.Duration {
	return p.timeout
}

func (p *lionAirProvider) Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error) {
	// Simulate Network Delay (100-200ms)[cite: 3]
	time.Sleep(time.Duration(rand.Intn(100)+100) * time.Millisecond)

	var response types.LionSearchResponse
	if err := response.ParseSearchResponse([]byte(types.LionSearchResponseExample)); err != nil {
		return nil, err
	}

	var normalizedFlights []entity.Flight

	for _, f := range response.Data.AvailableFlights {
		// Dynamic timezone resolution
		locDep, _ := time.LoadLocation(f.Schedule.DepartureTimezone)
		locArr, _ := time.LoadLocation(f.Schedule.ArrivalTimezone)

		depTime, _ := time.ParseInLocation("2006-01-02T15:04:00", f.Schedule.Departure, locDep)
		arrTime, _ := time.ParseInLocation("2006-01-02T15:04:00", f.Schedule.Arrival, locArr)

		flight := entity.Flight{
			ID:           fmt.Sprintf("%s_%s", f.ID, p.Name()),
			Provider:     p.Name(),
			Airline:      entity.Airline{Name: f.Carrier.Name, Code: f.Carrier.IATA},
			FlightNumber: f.ID,
			Departure: entity.FlightEvent{
				Airport:   f.Route.From.Code,
				City:      f.Route.From.City,
				Datetime:  depTime.Format(time.RFC3339),
				Timestamp: depTime.Unix(),
			},
			Arrival: entity.FlightEvent{
				Airport:   f.Route.To.Code,
				City:      f.Route.To.City,
				Datetime:  arrTime.Format(time.RFC3339),
				Timestamp: arrTime.Unix(),
			},
			Duration: entity.Duration{
				TotalMinutes: f.FlightTime,
				Formatted:    fmt.Sprintf("%dh %dm", f.FlightTime/60, f.FlightTime%60),
			},
			Stops: f.StopCount,
			Price: entity.Price{
				Amount:    f.Pricing.Total,
				Currency:  f.Pricing.Currency,
				Formatted: utils.FormatIDR(f.Pricing.Total),
			},
			AvailableSeats: f.SeatsLeft,
			CabinClass:     f.Pricing.FareType,
			Aircraft:       f.PlaneType,
			Amenities:      []string{},
			Baggage: entity.Baggage{
				CarryOn: f.Services.BaggageAllowance.Cabin,
				Checked: f.Services.BaggageAllowance.Hold,
			},
		}
		normalizedFlights = append(normalizedFlights, flight)
	}

	return normalizedFlights, nil
}
