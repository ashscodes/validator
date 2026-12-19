package validator

import (
	"errors"
	"strings"
	"testing"
)

func TestParseErrorRedactsInput(t *testing.T) {
	cause := errors.New("underlying error")
	err := &ParseError{
		Cause: cause,
		Input: "sensitive-input",
		Type:  "int",
	}

	if strings.Contains(err.Error(), err.Input) {
		t.Error("error message contains the input")
	}

	if !errors.Is(err, cause) {
		t.Error("error does not unwrap to its cause")
	}

	if err.Input != "sensitive-input" {
		t.Error("input is not available for inspection")
	}
}

func TestValidationErrorsErrorPreservesEmptyMessages(t *testing.T) {
	errs := ValidationErrors{
		errors.New(""),
		nil,
		errors.New("second"),
		errors.New(""),
	}

	got := errs.Error()
	want := "\nsecond\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestValidationErrorsTypeTraversal(t *testing.T) {
	expected := &ValidationError[string]{
		Code:    ItemRequired,
		Message: "required",
		Value:   "",
	}

	err := ValidateAll("",
		func(string) error {
			return expected
		},
		func(string) error {
			return nil
		})

	found, ok := errors.AsType[*ValidationError[string]](err)
	if !ok {
		t.Fatalf("got %v, want ValidationError", err)
	}

	if found != expected {
		t.Errorf("got %#v, want %#v", found, expected)
	}
}

func TestValidationErrorsUnwrap(t *testing.T) {
	first := errors.New("first")
	second := errors.New("second")
	errs := ValidationErrors{first, nil, second}

	unwrapped := errs.Unwrap()
	if len(unwrapped) != 2 {
		t.Fatalf("got %d errors, want 2", len(unwrapped))
	}

	if unwrapped[0] != first || unwrapped[1] != second {
		t.Error("errors are not in the original order")
	}

	if !errors.Is(errs, first) || !errors.Is(errs, second) {
		t.Error("errors.Is cannot find the contained errors")
	}

	unwrapped[0] = nil
	if errs[0] != first {
		t.Error("changing the unwrapped slice changed the original")
	}
}
