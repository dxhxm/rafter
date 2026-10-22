package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all runtime settings, read from environment variables.
type Config struct {
	Env          string
	Port         int
	DatabasePath string
	PolicyFile   string
}

// Load reads and validates configuration. It fails fast on bad values.
func Load() (Config, error) {
	rawPort := getenv("APP_PORT", "8080")
	port, err := strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid APP_PORT %q: must be a number between 1 and 65535", rawPort)
	}

	return Config{
		Env:          getenv("APP_ENV", "development"),
		Port:         port,
		DatabasePath: getenv("DATABASE_PATH", "./data/rafter.db"),
		PolicyFile:   getenv("POLICY_FILE", "./policies/default.yaml"),
	}, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
