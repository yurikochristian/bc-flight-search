package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v2"
)

type FlightSearchHandlerConfig struct {
	Timeout int `yaml:"timeout"` // in milliseconds
}

type ProvidersConfig struct {
	AirAsia struct {
		Timeout int `yaml:"timeout"` // in milliseconds
	} `yaml:"airasia"`
	Batik struct {
		Timeout int `yaml:"timeout"` // in milliseconds
	} `yaml:"batik"`
	Garuda struct {
		Timeout int `yaml:"timeout"` // in milliseconds
	} `yaml:"garuda"`
	Lion struct {
		Timeout int `yaml:"timeout"` // in milliseconds
	} `yaml:"lion"`
}

type Config struct {
	FlightSearchHandler FlightSearchHandlerConfig `yaml:"flight_search_handler"`
	Providers           ProvidersConfig           `yaml:"providers"`
}

var cfg *Config

// Load loads the config from the YAML file
func Load(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg = &config
	return cfg, nil
}

// Get returns the loaded config
func Get() *Config {
	if cfg == nil {
		panic("config not loaded, call Load() first")
	}
	return cfg
}

// GetFlightSearchHandlerTimeout returns the flight search handler timeout as time.Duration
func GetFlightSearchHandlerTimeout() time.Duration {
	if cfg == nil {
		panic("config not loaded, call Load() first")
	}
	return time.Duration(cfg.FlightSearchHandler.Timeout) * time.Millisecond
}

// GetProviderTimeout returns the provider timeout as time.Duration
func GetProviderTimeout(provider string) time.Duration {
	if cfg == nil {
		panic("config not loaded, call Load() first")
	}

	var timeout int
	switch provider {
	case "airasia":
		timeout = cfg.Providers.AirAsia.Timeout
	case "batik":
		timeout = cfg.Providers.Batik.Timeout
	case "garuda":
		timeout = cfg.Providers.Garuda.Timeout
	case "lion":
		timeout = cfg.Providers.Lion.Timeout
	default:
		timeout = 1000 // default 1 second
	}

	return time.Duration(timeout) * time.Millisecond
}
