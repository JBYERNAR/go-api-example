package bootstrap

import (
	"errors"
	"os"
)

type Config struct {
	HTTP     HTTPConfig
	Postgres PostgresConfig
}

type HTTPConfig struct {
	Address string
}

type PostgresConfig struct {
	DSN string
}

func LoadConfig() (Config, error) {
	address := os.Getenv("HTTP_ADDRESS")
	if address == "" {
		address = ":8080"
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		return Config{}, errors.New("POSTGRES_DSN is required")
	}

	return Config{
		HTTP: HTTPConfig{
			Address: address,
		},
		Postgres: PostgresConfig{
			DSN: dsn,
		},
	}, nil
}
