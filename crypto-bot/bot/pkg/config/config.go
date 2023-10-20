package config

import (
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PingOccurance            int
	HighRSI                  float64
	LowRSI                   float64
	RSIPeriod                int
	ID                       int
	WarumupCandleLimit       int
	PongWait                 int
	DatabaseConnectionString string
	CandleTimeRange          string
}

func LoadEnv() {
	// Load the .env file
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

func GetEnv(key string) string {
	// Retrieve an environment variable by key
	value, exists := os.LookupEnv(key)
	if !exists {
		log.Fatalf("Environment variable %s is not set", key)
	}
	return value
}

func NewConfig(opts ...func(*Config)) *Config {
	cfg := &Config{}
	for _, o := range opts {
		o(cfg)
	}
	return cfg
}

func SetID() func(*Config) {
	return func(c *Config) {
		min := 100000000000000000
		max := 999999999999999999
		c.ID = rand.Intn(max-min+1) + min
	}
}

func ApplyOptions(config *Config, opts ...func(*Config)) {
	for _, o := range opts {
		o(config)
	}
}

func SetPingTimeout(timeout int) func(*Config) {
	return func(c *Config) {
		c.PingOccurance = timeout
	}
}

func SetHighRSI(value float64) func(*Config) {
	return func(c *Config) {
		c.HighRSI = value
	}
}

func SetLowRSI(value float64) func(*Config) {
	return func(c *Config) {
		c.LowRSI = value
	}
}

func SetWarmupCandleLimit(value int) func(*Config) {
	return func(c *Config) {
		c.WarumupCandleLimit = value
	}
}

func SetRSIPeriod(value int) func(*Config) {
	return func(c *Config) {
		c.RSIPeriod = value
	}
}

func SetPongWait(value int) func(*Config) {
	return func(c *Config) {
		c.PongWait = value
	}
}

func SetDatabaseConnectionString() func(*Config) {
	return func(s *Config) {
		s.DatabaseConnectionString = fmt.Sprintf("postgres://%s:%s@%s:5432/%s", GetEnv("DB_USERNAME"), GetEnv("DB_PASSWORD"), GetEnv("DB_HOST"), GetEnv("DB_NAME"))
	}
}

func SetCandleTimeRange() func(*Config) {
	return func(s *Config) {
		s.CandleTimeRange = GetEnv("CANDLE_TIME_RANGE")
	}
}

func DefaultOptions() *Config {
	config := &Config{}
	ApplyOptions(config,
		SetID(),
		SetPingTimeout(5),
		SetHighRSI(70-1.5),
		SetLowRSI(30+1.5),
		SetRSIPeriod(14),
		SetWarmupCandleLimit(20),
		SetPongWait(60),
		SetDatabaseConnectionString(),
		SetCandleTimeRange(),
	)
	return config
}
