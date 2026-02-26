package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds shared configuration across services.
type Config struct {
	Service   string        `yaml:"service"`
	LogLevel  string        `yaml:"log_level"`
	NATS      NATSConfig    `yaml:"nats"`
	Postgres  PostgresConfig `yaml:"postgres"`
	Redis     RedisConfig   `yaml:"redis"`
	Coinbase  CoinbaseConfig `yaml:"coinbase"`
	HTTP      HTTPConfig    `yaml:"http"`
}

type HTTPConfig struct {
	Addr string `yaml:"addr"`
}

type NATSConfig struct {
	URL     string `yaml:"url"`
	Subject SubjectConfig `yaml:"subject"`
}

type SubjectConfig struct {
	MarketTrades string `yaml:"market_trades"`
	OrderBook    string `yaml:"order_book"`
	Candles      string `yaml:"candles"`
	Orders       string `yaml:"orders"`
	Fills        string `yaml:"fills"`
	Risk         string `yaml:"risk"`
}

type PostgresConfig struct {
	DSN string `yaml:"dsn"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type CoinbaseConfig struct {
	APIKey       string `yaml:"api_key"`
	APISecret    string `yaml:"api_secret"`
	Passphrase   string `yaml:"passphrase"`
	WebSocketURL string `yaml:"websocket_url"`
	RESTURL      string `yaml:"rest_url"`
	Products     []string `yaml:"products"`
}

// Load reads YAML config from path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
