package config

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

// exampleJWTSecret is the value shipped in configs/config.example.yaml.
const exampleJWTSecret = "your_jwt_secret_key"

func ValidateConfig(cfg *Config) error {
	if err := validator.New().Struct(cfg); err != nil {
		return err
	}
	if !cfg.App.DevelopmentMode && cfg.JWT.Secret == exampleJWTSecret {
		return errors.New("jwt.secret must be changed from the example value when development_mode is false")
	}
	return nil
}
