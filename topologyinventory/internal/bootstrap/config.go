package bootstrap

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	SQLitePath string
	HTTPAddr   string
	AppSecret  string
}

type fileConfig struct {
	SQLitePath string `yaml:"sqlitePath"`
	HTTPAddr   string `yaml:"httpAddr"`
	AppSecret  string `yaml:"appSecret"`
}

func LoadConfig() (Config, error) {
	cfg, err := configFromYAML(configPath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	cfg = applyEnvOverrides(cfg)

	return cfg, nil
}

func configFromYAML(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var fc fileConfig
	if err := yaml.Unmarshal(content, &fc); err != nil {
		return Config{}, err
	}

	return Config{
		SQLitePath: fc.SQLitePath,
		HTTPAddr:   fc.HTTPAddr,
		AppSecret:  fc.AppSecret,
	}, nil
}

func applyEnvOverrides(cfg Config) Config {
	if value := os.Getenv("TOPOLOGYINVENTORY_SQLITE_PATH"); value != "" {
		cfg.SQLitePath = value
	}
	if value := os.Getenv("TOPOLOGYINVENTORY_HTTP_ADDR"); value != "" {
		cfg.HTTPAddr = value
	}
	if value := os.Getenv("TOPOLOGYINVENTORY_APP_SECRET"); value != "" {
		cfg.AppSecret = value
	}

	return cfg
}

func configPath() string {
	if value := os.Getenv("TOPOLOGYINVENTORY_CONFIG_PATH"); value != "" {
		return value
	}

	return "config/config.yaml"
}

func (c Config) withDefaults() Config {
	if c.HTTPAddr == "" {
		c.HTTPAddr = ":8080"
	}

	return c
}
