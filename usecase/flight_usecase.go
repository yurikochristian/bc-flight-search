package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"bc-flight-search/entity"
	"bc-flight-search/repo"
)

type flightUsecase struct {
	providers []entity.FlightProvider
	cache     repo.Cache
}

func NewFlightUsecase(providers []entity.FlightProvider, cache repo.Cache) entity.FlightUsecase {
	return &flightUsecase{
		providers: providers,
		cache:     cache,
	}
}

func (u *flightUsecase) SearchFlights(ctx context.Context, req entity.SearchCriteria) (*entity.FlightSearchResponse, error) {
	start := time.Now()
	cacheKey := u.generateCacheKey(req)
	cacheTTL := 30 * time.Minute

	// Try to get from cache
	if cachedData, err := u.cache.Get(cacheKey); err == nil {
		if cachedJSON, ok := cachedData.(string); ok {
			var response entity.FlightSearchResponse
			if err := json.Unmarshal([]byte(cachedJSON), &response); err == nil {
				response.Metadata.CacheHit = true
				response.Metadata.SearchTimeMs = time.Since(start).Milliseconds()
				return &response, nil
			}
		}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	var allFlights []entity.Flight
	successCount, failCount := 0, 0

	for _, p := range u.providers {
		wg.Add(1)
		go func(provider entity.FlightProvider) {
			defer wg.Done()

			providerCtx, cancel := context.WithTimeout(ctx, provider.GetTimeout())
			defer cancel()

			// search criteria will be converted to
			// provider-specific format inside the provider implementation
			flights, err := p.Search(providerCtx, req)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				failCount++
				fmt.Printf("Provider %s failed: %v\n", provider.Name(), err)
				return
			}

			successCount++
			allFlights = append(allFlights, flights...)
		}(p)
	}

	wg.Wait()

	// Rank by Best Value
	u.rankByBestValue(allFlights)

	metadata := entity.Metadata{
		TotalResults:       len(allFlights),
		ProvidersQueried:   len(u.providers),
		ProvidersSucceeded: successCount,
		ProvidersFailed:    failCount,
		SearchTimeMs:       time.Since(start).Milliseconds(),
		CacheHit:           false,
	}

	response := &entity.FlightSearchResponse{
		SearchCriteria: req,
		Metadata:       metadata,
		Flights:        allFlights,
	}

	// Cache the result
	if data, err := json.Marshal(response); err == nil {
		u.cache.Set(cacheKey, cacheTTL, string(data))
	}

	return response, nil
}

func (u *flightUsecase) generateCacheKey(req entity.SearchCriteria) string {
	return fmt.Sprintf("flight_search:%s:%s:%s:%d:%s",
		req.Origin,
		req.Destination,
		req.DepartureDate,
		req.Passengers,
		req.CabinClass,
	)
}

func (u *flightUsecase) rankByBestValue(flights []entity.Flight) {
	if len(flights) == 0 {
		return
	}

	var minPrice, maxPrice int = math.MaxInt32, 0
	var minDuration, maxDuration int = math.MaxInt32, 0

	for _, f := range flights {
		if f.Price.Amount < minPrice {
			minPrice = f.Price.Amount
		}
		if f.Price.Amount > maxPrice {
			maxPrice = f.Price.Amount
		}
		if f.Duration.TotalMinutes < minDuration {
			minDuration = f.Duration.TotalMinutes
		}
		if f.Duration.TotalMinutes > maxDuration {
			maxDuration = f.Duration.TotalMinutes
		}
	}

	priceRange := float64(maxPrice - minPrice)
	durationRange := float64(maxDuration - minDuration)

	if priceRange == 0 {
		priceRange = 1
	}
	if durationRange == 0 {
		durationRange = 1
	}

	for i := range flights {
		priceNorm := float64(flights[i].Price.Amount-minPrice) / priceRange
		durationNorm := float64(flights[i].Duration.TotalMinutes-minDuration) / durationRange

		// 70% weight to price, 30% to duration
		flights[i].Score = (priceNorm * 0.7) + (durationNorm * 0.3)
	}

	sort.SliceStable(flights, func(i, j int) bool {
		return flights[i].Score < flights[j].Score
	})
}
