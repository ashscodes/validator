package main

import (
	"fmt"
	"log"
	"os"
)

// requiredEnv returns an environment variable or an error if it is unset.
func requiredEnv(name string) (string, error) {
	value, ok := os.LookupEnv(name)
	if !ok {
		return "", fmt.Errorf("%s is not set", name)
	}
	return value, nil
}

// loadConfig reads and validates the required environment variables.
func loadConfig() (Config, error) {
	port, err := requiredEnv("PORT")
	if err != nil {
		return Config{}, err
	}

	timeout, err := requiredEnv("TIMEOUT")
	if err != nil {
		return Config{}, err
	}

	logLevel, err := requiredEnv("LOG_LEVEL")
	if err != nil {
		return Config{}, err
	}
	return parseConfig(port, timeout, logLevel)
}

func main() {
	config, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("configuration loaded: port=%d timeout=%s log_level=%s",
		config.Port,
		config.Timeout,
		config.LogLevel)
}
