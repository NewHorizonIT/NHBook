package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

const defaultPath = "configs/config.yaml"

// Path returns the config file to load: $APP_CONFIG, or configs/config.yaml.
func Path() string {
	if path := os.Getenv("APP_CONFIG"); path != "" {
		return path
	}
	return defaultPath
}

// Load reads the config file at path. Environment variables override its
// values, e.g. DB_HOST for db.host.
func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config (template: configs/config.example.yaml): %w", err)
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if err := ValidateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid config %s: %w", path, err)
	}

	return &config, nil
}
