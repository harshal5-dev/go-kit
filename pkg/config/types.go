package config

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

type Environment string
type LogLevel string

const (
	EnvLocal      Environment = "local"
	EnvProduction Environment = "production"
	LogLevelInfo  LogLevel    = "info"
	LogLevelDebug LogLevel    = "debug"
	LogLevelWarn  LogLevel    = "warn"
	LogLevelError LogLevel    = "error"
)

type AppConfig struct {
	Name     string      `env:"APP_NAME,required"`
	Env      Environment `env:"APP_ENV" envDefault:"local"`
	Version  string      `env:"APP_VERSION" envDefault:"0.1.0"`
	LogLevel LogLevel    `env:"LOG_LEVEL" envDefault:"info"`
}

func (a AppConfig) IsProduction() bool {
	return a.Env == EnvProduction
}

func (a AppConfig) IsLocal() bool {
	return a.Env == EnvLocal
}

func (a AppConfig) Validate() error {
	switch a.Env {
	case EnvLocal, EnvProduction:
	default:
		return fmt.Errorf("invalid APP_ENV %q: must be local, or production", a.Env)
	}

	switch a.LogLevel {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
	default:
		return fmt.Errorf("invalid LOG_LEVEL %q: must be debug, info, warn, or error", a.LogLevel)
	}

	return nil
}

type ServerConfig struct {
	HTTPAddr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	ReadTimeout     time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout    time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout     time.Duration `env:"SERVER_IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout time.Duration `env:"SERVER_SHUTDOWN_TIMEOUT" envDefault:"15s"`
}

func (s ServerConfig) Validate() error {
	if err := validateAddr("HTTP_ADDR", s.HTTPAddr); err != nil {
		return err
	}

	if s.ReadTimeout <= 0 || s.WriteTimeout <= 0 || s.IdleTimeout <= 0 || s.ShutdownTimeout <= 0 {
		return fmt.Errorf("server timeouts must all be positive durations")
	}

	return nil
}

func validateAddr(field, addr string) error {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid %s %q: %w", field, addr, err)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid %s port %q: must be an integer between 1 and 65535", field, portStr)
	}

	return nil
}
