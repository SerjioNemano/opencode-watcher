package config

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database struct {
		Path string `yaml:"path"`
	} `yaml:"database"`
	UI struct {
		MaxProjects int `yaml:"max_projects"`
		MaxSessions int `yaml:"max_sessions"`
	} `yaml:"ui"`
}

func Load() (*Config, error) {
	configPath := "config.yaml"

	data, err := os.ReadFile(configPath)
	if err != nil {
		return defaultConfig()
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	cfg.Database.Path = expandHome(cfg.Database.Path)

	return &cfg, nil
}

func defaultConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	cfg.Database.Path = filepath.Join(homeDir, ".local", "share", "opencode", "opencode.db")
	cfg.UI.MaxProjects = 20
	cfg.UI.MaxSessions = 50

	return cfg, nil
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(homeDir, path[2:])
	}
	return path
}
