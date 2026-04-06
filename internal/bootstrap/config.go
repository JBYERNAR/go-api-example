package bootstrap

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Postgres PostgresConfig
	HTTP     HTTPConfig
	Worker   WorkerConfig
	Storage  StorageConfig
}

type PostgresConfig struct {
	DSN string
}

type HTTPConfig struct {
	Address string
}

type WorkerConfig struct {
	EventBuffer     int
	CronInterval    time.Duration
	StuckOrderAfter time.Duration
}

type StorageConfig struct {
	Driver string
	Local  LocalStorageConfig
	S3     S3StorageConfig
}

type LocalStorageConfig struct {
	RootDir string
}

type S3StorageConfig struct {
	Bucket       string
	Region       string
	Endpoint     string
	AccessKey    string
	SecretKey    string
	BaseURL      string
	UsePathStyle bool
}

func LoadConfig() (Config, error) {
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		return Config{}, fmt.Errorf("POSTGRES_DSN is required")
	}

	address := os.Getenv("HTTP_ADDRESS")
	if address == "" {
		address = ":8080"
	}

	return Config{
		Postgres: PostgresConfig{
			DSN: dsn,
		},
		HTTP: HTTPConfig{
			Address: address,
		},
		Worker: WorkerConfig{
			EventBuffer:     envInt("EVENT_BUFFER", 64),
			CronInterval:    envDuration("CRON_INTERVAL", 30*time.Second),
			StuckOrderAfter: envDuration("STUCK_ORDER_AFTER", 2*time.Hour),
		},
		Storage: StorageConfig{
			Driver: strings.ToLower(envString("STORAGE_DRIVER", "local")),
			Local: LocalStorageConfig{
				RootDir: envString("LOCAL_STORAGE_ROOT", "var/storage"),
			},
			S3: S3StorageConfig{
				Bucket:       os.Getenv("S3_BUCKET"),
				Region:       envString("S3_REGION", "us-east-1"),
				Endpoint:     os.Getenv("S3_ENDPOINT"),
				AccessKey:    os.Getenv("S3_ACCESS_KEY"),
				SecretKey:    os.Getenv("S3_SECRET_KEY"),
				BaseURL:      os.Getenv("S3_BASE_URL"),
				UsePathStyle: envBool("S3_USE_PATH_STYLE", true),
			},
		},
	}, nil
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}
