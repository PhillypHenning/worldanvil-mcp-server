package config

import (
	"errors"
	"os"
)

// Config holds the World Anvil API configuration
type Config struct {
	APIKey         string
	ApplicationKey string
	WorldID        string
	APIURL         string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	apiKey := os.Getenv("WORLD_ANVIL_API_KEY")
	appKey := os.Getenv("WORLD_ANVIL_APPLICATION_KEY")
	worldID := os.Getenv("WORLD_ANVIL_WORLD_ID")
	apiURL := os.Getenv("WORLD_ANVIL_API_URL")

	if apiKey == "" {
		return nil, errors.New("WORLD_ANVIL_API_KEY is required")
	}
	if worldID == "" {
		return nil, errors.New("WORLD_ANVIL_WORLD_ID is required")
	}

	// Default values
	if appKey == "" {
		appKey = apiKey // Fallback to API key
	}
	if apiURL == "" {
		apiURL = "https://www.worldanvil.com/api/external/boromir"
	}

	return &Config{
		APIKey:         apiKey,
		ApplicationKey: appKey,
		WorldID:        worldID,
		APIURL:         apiURL,
	}, nil
}
