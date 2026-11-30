package config

import "os"

type Config struct {
	Port        string
	DatabaseDSN string
}

func Load() Config {
	return Config{
		Port: getEnv("PORT", "8080"),
		DatabaseDSN: getEnv(
			"DATABASE_DSN",
			"host=localhost user=postgres password=postgres dbname=experiments port=5433 sslmode=disable",
		),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
