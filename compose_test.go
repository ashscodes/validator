package validator

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestCompose(t *testing.T) {
	minimum, err := Min(1)
	if err != nil {
		t.Fatalf("constructing Min: %v", err)
	}

	maximum, err := Max(10)
	if err != nil {
		t.Fatalf("constructing Max: %v", err)
	}

	check := Compose(ParseInt, minimum, maximum)
	got, err := check("5")
	if err != nil || got != 5 {
		t.Errorf("Compose valid input = %d, %v; want 5, nil", got, err)
	}

	_, err = check("0")
	if err == nil {
		t.Error("Compose should reject values below the minimum")
	}

	_, err = check("invalid")
	if err == nil || !strings.Contains(err.Error(), "failed to parse input") {
		t.Errorf("Compose invalid input error = %v", err)
	}
}

func TestComposeConcurrentReuse(t *testing.T) {
	minimum, err := Min(1)
	if err != nil {
		t.Fatalf("constructing Min: %v", err)
	}

	var wait sync.WaitGroup
	parse := Compose(ParseInt, minimum)

	for range 100 {
		wait.Go(func() {
			value, err := parse("42")
			if err != nil || value != 42 {
				t.Errorf("got %d, %v; want 42, nil", value, err)
			}
		})
	}

	wait.Wait()
}

func TestComposeCopiesValidators(t *testing.T) {
	originalCalls := 0
	replacementCalls := 0

	rules := []Validator[int]{
		func(value int) error {
			originalCalls++
			return nil
		},
	}

	parse := Compose(ParseInt, rules...)
	rules[0] = func(value int) error {
		replacementCalls++
		return nil
	}

	_, err := parse("42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if originalCalls != 1 || replacementCalls != 0 {
		t.Errorf("original calls = %d, replacement calls = %d; want 1, 0",
			originalCalls,
			replacementCalls)
	}
}

func TestComposeStopsOnParseError(t *testing.T) {
	parseErr := errors.New("parse failed")
	validatorCalled := false

	parse := Compose(
		func(string) (int, error) {
			return 42, parseErr
		},
		func(int) error {
			validatorCalled = true
			return nil
		},
	)

	value, err := parse("input")
	if value != 42 || err != parseErr {
		t.Errorf("got %d, %v; want 42, %v", value, err, parseErr)
	}

	if validatorCalled {
		t.Error("validator ran after a parse error")
	}
}

func TestComposeStopsOnValidationError(t *testing.T) {
	var calls []string
	validationErr := errors.New("validation failed")

	parse := Compose(
		func(string) (int, error) {
			calls = append(calls, "parser")
			return 42, nil
		},
		func(int) error {
			calls = append(calls, "first")
			return nil
		},
		func(int) error {
			calls = append(calls, "second")
			return validationErr
		},
		func(int) error {
			calls = append(calls, "third")
			return nil
		},
	)

	value, err := parse("input")
	if value != 42 || err != validationErr {
		t.Errorf("got %d, %v; want 42, %v", value, err, validationErr)
	}

	got := strings.Join(calls, ",")
	if got != "parser,first,second" {
		t.Errorf("call order = %q", got)
	}
}

func TestComposeWithoutValidators(t *testing.T) {
	parse := Compose(ParseInt)

	value, err := parse("42")
	if err != nil || value != 42 {
		t.Errorf("got %d, %v; want 42, nil", value, err)
	}

	value, err = parse("invalid")
	if err == nil {
		t.Error("parse error was not returned")
	}
}
