package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
)

const (
	defaultConfigPath = "config.json"
	envConfigPath     = "HOMEGO_CONFIG"

	defaultCPUThreshold  = 90.0
	defaultRAMThreshold  = 90.0
	defaultDiskThreshold = 90.0
)

type Thresholds struct {
	CPU  float64 `json:"cpu"`
	RAM  float64 `json:"ram"`
	Disk float64 `json:"disk"`
}

type Config struct {
	DiscordWebhooks []string   `json:"discord_webhooks"`
	Thresholds      Thresholds `json:"thresholds"`
}

func defaultConfig() Config {
	return Config{
		DiscordWebhooks: []string{},
		Thresholds: Thresholds{
			CPU:  defaultCPUThreshold,
			RAM:  defaultRAMThreshold,
			Disk: defaultDiskThreshold,
		},
	}
}

func Path() string {
	if p := os.Getenv(envConfigPath); p != "" {
		return p
	}
	return defaultConfigPath
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultConfig(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("lecture config %s: %w", path, err)
	}

	cfg := defaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("config %s invalide: %w", path, err)
	}
	return cfg, nil
}

func Save(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encodage config: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("ecriture config %s: %w", path, err)
	}
	return nil
}

func (c Config) AlertsEnabled() bool {
	return len(c.DiscordWebhooks) > 0
}

func (c *Config) AddWebhook(url string) bool {
	if slices.Contains(c.DiscordWebhooks, url) {
		return false
	}
	c.DiscordWebhooks = append(c.DiscordWebhooks, url)
	return true
}

func (c *Config) RemoveWebhook(url string) bool {
	for i, w := range c.DiscordWebhooks {
		if w == url {
			c.DiscordWebhooks = append(c.DiscordWebhooks[:i], c.DiscordWebhooks[i+1:]...)
			return true
		}
	}
	return false
}
