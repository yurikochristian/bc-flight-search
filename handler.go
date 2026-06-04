package main

import (
	"bc-flight-search/config"
	"bc-flight-search/entity"
	"bc-flight-search/handler"
	"bc-flight-search/repo"
	"bc-flight-search/usecase"
	"bc-flight-search/utils"
	"log"
	"net/http"
	"time"
)

func initHandler() {
	// Load config
	_, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Get flight search handler timeout from config
	handlerTimeout := config.GetFlightSearchHandlerTimeout()
	log.Printf("Flight search handler timeout: %v", handlerTimeout)

	providerRepos := []entity.FlightProvider{
		repo.NewAirAsiaProvider(config.GetProviderTimeout("airasia")),
		repo.NewBatikAirProvider(config.GetProviderTimeout("batik")),
		repo.NewGarudaProvider(config.GetProviderTimeout("garuda")),
		repo.NewLionAirProvider(config.GetProviderTimeout("lion")),
	}

	cache := repo.NewCache(10 * time.Second) // Cleanup every 10 seconds

	uc := usecase.NewFlightUsecase(providerRepos, cache)

	flightHandler := handler.NewFlightSearchHandler(uc, handlerTimeout)

	http.Handle("/api/v1/flight/search", utils.Chain(http.HandlerFunc(flightHandler.Search), utils.LoggingMiddleware))
}
