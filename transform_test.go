package validator

import (
	"errors"
	"testing"
)

func TestMapChainedTransforms(t *testing.T) {
	parse := Map(Map(ParseString, TrimSpace), ToLower)

	value, err := parse(" \u2003ÉCHO\t")
	if err != nil || value != "écho" {
		t.Errorf("got %q, %v; want %q, nil", value, err, "écho")
	}
}

func TestMapComposesWithValidator(t *testing.T) {
	type userID int
	var calls []string

	parse := Compose(
		Map(
			func(string) (int, error) {
				calls = append(calls, "parse")
				return 42, nil
			},
			func(value int) (userID, error) {
				calls = append(calls, "transform")
				return userID(value), nil
			},
		),
		func(value userID) error {
			calls = append(calls, "validate")
			return nil
		},
	)

	value, err := parse("input")
	if err != nil || value != userID(42) {
		t.Errorf("got %v, %v; want 42, nil", value, err)
	}

	if len(calls) != 3 || calls[0] != "parse" ||
		calls[1] != "transform" || calls[2] != "validate" {
		t.Errorf("unexpected call order: %v", calls)
	}
}

func TestMapPreservesTransformErrorAndValue(t *testing.T) {
	transformErr := errors.New("transform failed")

	parse := Map(
		func(string) (int, error) {
			return 42, nil
		},
		func(value int) (string, error) {
			return "partial", transformErr
		},
	)

	value, err := parse("input")
	if value != "partial" || err != transformErr {
		t.Errorf("got %q, %v; want %q, %v", value, err, "partial", transformErr)
	}
}

func TestMapStopsOnParseError(t *testing.T) {
	parseErr := errors.New("parse failed")
	transformCalled := false

	parse := Map(
		func(string) (int, error) {
			return 42, parseErr
		},
		func(int) (string, error) {
			transformCalled = true
			return "unexpected", nil
		},
	)

	value, err := parse("input")
	if value != "" || err != parseErr {
		t.Errorf("got %q, %v; want zero value and %v", value, err, parseErr)
	}

	if transformCalled {
		t.Error("transform ran after a parse error")
	}
}

func TestTrimSpaceWithMap(t *testing.T) {
	parse := Map(ParseString, TrimSpace)

	value, err := parse(" \u2003VALUE\t")
	if err != nil || value != "VALUE" {
		t.Errorf("got %q, %v; want %q, nil", value, err, "VALUE")
	}
}
