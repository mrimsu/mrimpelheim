package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

var (
	defaultListenAddr   = ":2041"
	defaultPingInterval = 10
)

type Config struct {
	ListenAddr   string `toml:"listen_addr"`
	DatabaseURL  string `toml:"database_url"`
	PingInterval int    `toml:"ping_interval"`
}

func ReadConfig(name string) (Config, error) {
	cfg := Config{
		ListenAddr:   defaultListenAddr,
		PingInterval: defaultPingInterval,
	}

	data, err := os.ReadFile(name)
	if err != nil {
		return cfg, fmt.Errorf("failed to read config: %w", err)
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.ListenAddr == "" {
		cfg.ListenAddr = defaultListenAddr
	}
	if cfg.PingInterval < 0 {
		return cfg, fmt.Errorf("ping_interval must be non-negative, got %d", cfg.PingInterval)
	}
	if cfg.PingInterval <= 0 {
		cfg.PingInterval = defaultPingInterval
	}

	return cfg, nil
}
