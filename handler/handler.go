package handler

import (
	"bc-flight-search/entity"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type FlightSearchHandler struct {
	usecase entity.FlightUsecase
	timeout time.Duration
}

func NewFlightSearchHandler(u entity.FlightUsecase, timeout time.Duration) *FlightSearchHandler {
	return &FlightSearchHandler{
		usecase: u,
		timeout: timeout,
	}
}

func (h *FlightSearchHandler) Search(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	query := r.URL.Query()
	passengers := 1
	passengersParam := strings.TrimSpace(query.Get("passengers"))
	if passengersParam != "" {
		parsed, err := strconv.Atoi(passengersParam)
		if err != nil || parsed < 1 {
			http.Error(w, "invalid passengers value", http.StatusBadRequest)
			return
		}
		passengers = parsed
	}

	req := entity.SearchCriteria{
		Origin:        strings.ToUpper(strings.TrimSpace(query.Get("origin"))),
		Destination:   strings.ToUpper(strings.TrimSpace(query.Get("destination"))),
		DepartureDate: strings.TrimSpace(query.Get("departure_date")),
		Passengers:    passengers,
		CabinClass:    strings.ToLower(strings.TrimSpace(query.Get("cabin_class"))),
	}

	if req.Origin == "" || req.Destination == "" || req.DepartureDate == "" {
		http.Error(w, "missing required query parameters: origin, destination, departure_date, cabin_class", http.StatusBadRequest)
		return
	}

	if req.CabinClass == "" {
		req.CabinClass = "economy"
	}

	resp, err := h.usecase.SearchFlights(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
