package config

import (
	"fmt"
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
	} `yaml:"ui"`
}

func Load() (*Config, error) {
	cfg, err := defaultConfig()
	if err != nil {
		return nil, err
	}

	configPath := "config.yaml"

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config %q: %w", configPath, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", configPath, err)
	}

	cfg.Database.Path = expandHome(cfg.Database.Path)
	if cfg.UI.MaxProjects <= 0 {
		cfg.UI.MaxProjects = 20
	}

	return cfg, nil
}

func defaultConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	cfg.Database.Path = filepath.Join(homeDir, ".local", "share", "opencode", "opencode.db")
	cfg.UI.MaxProjects = 20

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
