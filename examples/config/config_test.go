package main

import (
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	tests := []struct {
		name      string
		port      string
		timeout   string
		logLevel  string
		want      Config
		wantError bool
	}{
		{
			"valid",
			"8080",
			"5s",
			"info",
			Config{
				Port:     8080,
				Timeout:  5 * time.Second,
				LogLevel: "info",
			},
			false,
		},
		{
			"invalid port",
			"65536",
			"5s",
			"info",
			Config{},
			true,
		},
		{
			"invalid timeout",
			"8080",
			"invalid",
			"info",
			Config{},
			true,
		},
		{
			"invalid log level",
			"8080",
			"5s",
			"verbose",
			Config{},
			true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseConfig(test.port, test.timeout, test.logLevel)
			if (err != nil) != test.wantError {
				t.Fatalf("got error %v, want error %t", err, test.wantError)
			}

			if !test.wantError && got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}
