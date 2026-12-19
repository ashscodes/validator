package validator

import (
	"errors"
	"testing"
)

func TestOneOf(t *testing.T) {
	choices := []string{"info", "debug"}
	check, err := OneOf(choices...)
	if err != nil {
		t.Fatalf("constructing OneOf: %v", err)
	}

	choices[0] = "changed"

	err = check("info")
	if err != nil {
		t.Errorf("original choice rejected: %v", err)
	}

	err = check("changed")
	if err == nil {
		t.Error("accepted a choice added after construction")
	}

	empty, err := OneOf[string]()
	if err != nil {
		t.Fatalf("constructing empty OneOf: %v", err)
	}

	err = empty("info")
	if err == nil {
		t.Error("empty choice list accepted a value")
	}
}

func TestOneOfRejectsUncomparableValues(t *testing.T) {
	check, err := OneOf[any]([]int{1})
	if err == nil || check != nil {
		t.Error("expected an error and no validator for an uncomparable choice")
	}

	check, err = OneOf[any]("valid", nil)
	if err != nil {
		t.Fatalf("constructing OneOf: %v", err)
	}

	err = check([]int{1})
	validationErr, ok := errors.AsType[*ValidationError[any]](err)
	if !ok {
		t.Fatalf("got %v, want ValidationError", err)
	}

	if validationErr.Code != NotAllowed {
		t.Errorf("got code %q, want %q", validationErr.Code, NotAllowed)
	}

	err = check(nil)
	if err != nil {
		t.Errorf("rejected allowed nil: %v", err)
	}
}

func TestValidateAllRunsEveryRule(t *testing.T) {
	first := errors.New("first")
	second := errors.New("second")
	calls := 0

	err := ValidateAll(42,
		func(int) error {
			calls++
			return first
		},
		func(int) error {
			calls++
			return nil
		},
		func(int) error {
			calls++
			return second
		},
	)

	if calls != 3 {
		t.Errorf("called %d rules, want 3", calls)
	}

	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Errorf("error %v does not contain both failures", err)
	}

	failures, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("got %T, want ValidationErrors", err)
	}

	if len(failures) != 2 {
		t.Fatalf("got %d failures, want 2", len(failures))
	}

	if failures[0] != first || failures[1] != second {
		t.Errorf("failures out of order: %v", failures)
	}
}

func TestValidateAllWithoutFailures(t *testing.T) {
	err := ValidateAll(42)
	if err != nil {
		t.Errorf("no validators: got %v, want nil", err)
	}

	err = ValidateAll(42, func(int) error {
		return nil
	})

	if err != nil {
		t.Errorf("successful validator: got %v, want nil", err)
	}
}

func TestValidateStopsAtFirstError(t *testing.T) {
	first := errors.New("first")
	laterCalled := false

	err := Validate(42,
		func(int) error {
			return first
		},
		func(int) error {
			laterCalled = true
			return nil
		},
	)

	if !errors.Is(err, first) {
		t.Errorf("got error %v, want first error", err)
	}

	if laterCalled {
		t.Error("called a rule after the first failure")
	}
}

func TestValidateWithoutFailures(t *testing.T) {
	err := Validate(42)
	if err != nil {
		t.Errorf("no validators: got %v, want nil", err)
	}

	err = Validate(42, func(int) error {
		return nil
	})

	if err != nil {
		t.Errorf("successful validator: got %v, want nil", err)
	}
}
