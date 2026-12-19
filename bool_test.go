package validator

import (
	"errors"
	"testing"
)

func TestBooleanValidators(t *testing.T) {
	err := False(false)
	if err != nil {
		t.Errorf("False(false) returned unexpected error: %v", err)
	}

	err = True(true)
	if err != nil {
		t.Errorf("True(true) returned unexpected error: %v", err)
	}

	tests := []struct {
		name      string
		validator Validator[bool]
		value     bool
		wantCode  ValidationCode
	}{
		{"False", False, true, FalseValue},
		{"True", True, false, TrueValue},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.validator(test.value)
			validationErr, ok := errors.AsType[*ValidationError[bool]](err)
			if !ok {
				t.Fatalf("got %v, want ValidationError", err)
			}

			if validationErr.Code != test.wantCode {
				t.Errorf("got code %q, want %q", validationErr.Code, test.wantCode)
			}
		})
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"true", true},
		{"YES", true},
		{"0", false},
		{"No", false},
	}

	for _, test := range tests {
		got, err := ParseBool(test.input)
		if err != nil {
			t.Fatalf("ParseBool(%q) returned unexpected error: %v", test.input, err)
		}

		if got != test.want {
			t.Errorf("ParseBool(%q) = %v, want %v", test.input, got, test.want)
		}
	}

	got, err := ParseBool("maybe")
	if got {
		t.Errorf("ParseBool(%q) = true, want false", "maybe")
	}

	_, ok := errors.AsType[*ParseError](err)
	if !ok {
		t.Fatalf("ParseBool(%q) error = %T, want *ParseError", "maybe", err)
	}
}

func TestParseBoolAliases(t *testing.T) {
	tests := map[string]bool{
		"TRUE":  true,
		"T":     true,
		"Y":     true,
		"1":     true,
		"FALSE": false,
		"F":     false,
		"N":     false,
		"0":     false,
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			got, err := ParseBool(input)
			if err != nil || got != want {
				t.Errorf("got %v, %v; want %v, nil", got, err, want)
			}
		})
	}
}

func TestParseBoolInvalidInput(t *testing.T) {
	_, err := ParseBool("maybe")

	parseErr, ok := errors.AsType[*ParseError](err)
	if !ok {
		t.Fatalf("got %v, want *ParseError", err)
	}

	if parseErr.Input != "maybe" || parseErr.Type != "bool" {
		t.Errorf("unexpected parse error: %#v", parseErr)
	}
}

func TestParseBoolPaddedInput(t *testing.T) {
	_, err := ParseBool(" true ")
	if err == nil {
		t.Error("padded boolean input was accepted")
	}
}
