package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
)

type Validator interface {
	Validate() error
}

func Load[T any](envFiles ...string) (*T, error) {
	if err := loadEnvFiles(envFiles...); err != nil {
		return nil, err
	}

	cfg, err := env.ParseAs[T]()
	if err != nil {
		return nil, fmt.Errorf("config: parse env: %w", err)
	}

	if v, ok := any(&cfg).(Validator); ok {
		if err := v.Validate(); err != nil {
			return nil, fmt.Errorf("config: validation failed: %w", err)
		}
	}

	return &cfg, nil
}

func loadEnvFiles(envFiles ...string) error {

	if len(envFiles) == 0 {
		err := loadDotEnv(".env")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("config: load .env: %w", err)
		}

		return nil
	}

	for _, path := range envFiles {
		if err := loadDotEnv(path); err != nil {
			return fmt.Errorf("config: load env file %q: %w", path, err)
		}
	}

	return nil
}
