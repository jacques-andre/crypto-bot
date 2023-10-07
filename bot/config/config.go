package config

type Config struct {
	PingOccurance int
	HighRSI       float64
	LowRSI        float64
}

func NewConfig(opts ...func(*Config)) *Config {
	cfg := &Config{}
	for _, o := range opts {
		o(cfg)
	}
	return cfg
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

func DefaultOptions() func(*Config) {
	return func(c *Config) {
		c.PingOccurance = 5
		c.HighRSI = 70
		c.LowRSI = 30
	}
}
