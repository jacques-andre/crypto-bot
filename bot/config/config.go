package config

import (
	"math/rand"
)

type Config struct {
	PingOccurance      int
	HighRSI            float64
	LowRSI             float64
	RSIPeriod          int
	ID                 int
	WarumupCandleLimit int
	PongWait           int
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
	)
	return config
}
