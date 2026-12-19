package validator

import (
	"fmt"
	"reflect"
)

// Parser parses a string and returns a value of type T or an error.
type Parser[T any] func(string) (T, error)

// Validator validates a value of type T and returns an error if validation
// fails.
type Validator[T any] func(T) error

// OneOf returns a validator that accepts values equal to one of the supplied
// choices. It copies the choices and rejects every value if none are supplied.
// It returns an error if a choice cannot be compared. The returned validator
// rejects values that cannot be compared.
func OneOf[T comparable](choices ...T) (Validator[T], error) {
	allowed := append([]T(nil), choices...)

	for i, choice := range allowed {
		value := reflect.ValueOf(choice)
		if value.IsValid() && !value.Comparable() {
			return nil, fmt.Errorf("choice at index %d cannot be compared", i)
		}
	}

	return func(value T) error {
		reflected := reflect.ValueOf(value)
		if reflected.IsValid() && !reflected.Comparable() {
			return &ValidationError[T]{
				Code:    NotAllowed,
				Message: "value cannot be compared",
				Value:   value,
			}
		}

		for _, choice := range allowed {
			if value == choice {
				return nil
			}
		}

		return &ValidationError[T]{
			Code:    NotAllowed,
			Message: "value is not one of the allowed values",
			Value:   value,
		}
	}, nil
}

// Validate runs validators in order and returns the first validation error. It
// returns nil when every validator succeeds or when no validators are given.
// Validators must not be nil. Validate panics if it calls a nil validator.
func Validate[T any](value T, validators ...Validator[T]) error {
	for _, validate := range validators {
		err := validate(value)
		if err != nil {
			return err
		}
	}
	return nil
}

// ValidateAll runs every validator in order and returns all validation errors.
// It returns nil when every validator succeeds or when no validators are given.
// Validators must not be nil. ValidateAll panics if it calls a nil validator.
func ValidateAll[T any](value T, validators ...Validator[T]) error {
	failures := make(ValidationErrors, 0, len(validators))
	for _, validate := range validators {
		err := validate(value)
		if err != nil {
			failures = append(failures, err)
		}
	}

	if len(failures) == 0 {
		return nil
	}
	return failures
}
