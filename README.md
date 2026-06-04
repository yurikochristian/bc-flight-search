# bc-flight-search

This repository is a small flight-search backend demo written in Go. It demonstrates a clean, layered architecture with provider adapters, a usecase layer implementing search logic (caching, filtering, concurrency, ranking), and simple HTTP handlers.

**Quick Setup**

- Requirements: Go 1.19+ (or compatible), Git
- Clone the repo and run:

```bash
go mod download
go run .
```

**Run options**

- The server is started in `main.go`. By default it uses mock data files located in `mock_data/` for provider responses.

**Project Structure (high level)**

- `main.go` — application entrypoint and wiring
- `handler/` — HTTP handlers (parses request, sets timeouts, returns JSON)
- `usecase/` — core application logic (SearchFlights implementation)
- `repo/` — provider adapters (AirAsia, Batik, Garuda, Lion), cache implementation and helpers
- `entity/` — domain models (Flight, SearchCriteria, FlightSearchResponse, etc.)
- `utils/` — shared utilities (currency formatting, middleware)
- `config/` — configuration parsing

**Architecture & Design**

- Layered separation: handlers → usecase → repo. Handlers translate HTTP to domain `SearchCriteria`, the usecase executes business logic, repos adapt provider responses into domain `Flight` objects.
- Provider adapters normalize heterogenous API responses into a common `entity.Flight` model.
- The usecase is the single orchestrator for a search request and handles caching, concurrent provider calls, filtering, ranking, and response assembly.

**Key approaches in `usecase.SearchFlights`**

- Caching: responses are cached with a TTL using a cache interface in `repo/cache.go`. The cache key is generated deterministically from search criteria via `generateCacheKey`.
- Concurrency: providers are queried concurrently using goroutines and a WaitGroup. Each provider call uses a per-provider timeout via `context.WithTimeout`.
- Filtering: provider results are filtered against the incoming `SearchCriteria` (origin, destination, departure date, cabin class, available seats) before being included in final results — prevents returning mismatched flights.
- Ranking: flights are ranked by a Best Value score computed from normalized price and duration (70% price, 30% duration). The algorithm normalizes price and duration using observed min/max values.
- Error handling & telemetry: provider failures increment counters; the search response includes metadata like `ProvidersQueried`, `ProvidersSucceeded`, `ProvidersFailed`, `SearchTimeMs`, and `CacheHit`.

**Provider adapters**

- Each provider implementation lives in `repo/` (e.g., `airasia_api.go`) and:
	- Normalizes fields into `entity.Flight` (airport, city, datetime, price, seats, cabin class, baggage),
	- Uses the repo-level helpers (e.g., `airportCodeToCity`) to enrich missing fields.

**Formatting and utilities**

- Currency formatting for IDR is provided (`utils.FormatIDR`) and used to populate `Price.Formatted` for all normalized flights.

**How to extend**

- Add a new provider: create adapter in `repo/`, add a typed response struct in `repo/types/`, implement parsing + normalization, then add provider to the usecase provider list.
- Improve ranking: the ranking function `rankByBestValue` is centralized and can be replaced with more sophisticated scoring.

**Example request & response**

Example curl request to the search endpoint (replace host/port as configured in `main.go`):

```bash
curl -s "http://localhost:8080/search?origin=CGK&destination=DPS&departure_date=2025-12-15&passengers=1&cabin_class=economy"
```

Sample response (trimmed to one flight example):

```json
{
	"search_criteria": {
		"origin": "CGK",
		"destination": "DPS",
		"departure_date": "2025-12-15",
		"passengers": 1,
		"cabin_class": "economy"
	},
	"metadata": {
		"total_results": 15,
		"providers_queried": 4,
		"providers_succeeded": 4,
		"providers_failed": 0,
		"search_time_ms": 285,
		"cache_hit": false
	},
	"flights": [
		{
			"id": "QZ7250_AirAsia",
			"provider": "AirAsia",
			"airline": {
				"name": "AirAsia",
				"code": "QZ"
			},
			"flight_number": "QZ7250",
			"departure": {
				"airport": "CGK",
				"city": "Jakarta",
				"datetime": "2025-12-15T15:15:00+07:00",
				"timestamp": 1734246900
			},
			"arrival": {
				"airport": "DPS",
				"city": "Denpasar",
				"datetime": "2025-12-15T20:35:00+08:00",
				"timestamp": 1734267300
			},
			"duration": {
				"total_minutes": 260,
				"formatted": "4h 20m"
			},
			"stops": 1,
			"price": {
				"amount": 485000,
				"currency": "IDR"
			},
			"available_seats": 88,
			"cabin_class": "economy",
			"aircraft": null,
			"amenities": [],
			"baggage": {
				"carry_on": "Cabin baggage only",
				"checked": "Additional fee"
			}
		}
	]
}
```

