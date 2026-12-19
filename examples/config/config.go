package main

import (
	"fmt"
	"time"

	"github.com/ashscodes/validator"
)

// Config contains the application's validated environment configuration.
type Config struct {
	LogLevel string
	Port     int
	Timeout  time.Duration
}

// parseConfig parses and validates the three configuration values.
func parseConfig(port, timeout, logLevel string) (Config, error) {
	parsedPort, err := parsePort(port)
	if err != nil {
		return Config{}, fmt.Errorf("PORT: %w", err)
	}

	parsedTimeout, err := validator.ParseDuration(timeout)
	if err != nil {
		return Config{}, fmt.Errorf("TIMEOUT: %w", err)
	}

	allowedLevels, err := validator.OneOf("debug", "info", "warn", "error")
	if err != nil {
		return Config{}, fmt.Errorf("configure log levels: %w", err)
	}

	parseLevel := validator.Compose(validator.ParseString, allowedLevels)
	parsedLevel, err := parseLevel(logLevel)
	if err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}

	return Config{
		Port:     parsedPort,
		Timeout:  parsedTimeout,
		LogLevel: parsedLevel,
	}, nil
}

// parsePort parses a TCP port in the range 1 through 65535.
func parsePort(input string) (int, error) {
	inRange, err := validator.InRange(1, 65535)
	if err != nil {
		return 0, err
	}

	parse := validator.Compose(validator.ParseInt, inRange)
	return parse(input)
}
