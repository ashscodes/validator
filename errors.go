package validator

import (
	"errors"
	"strings"
)

var (
	// ErrInputEmpty indicates that the provided input value is empty.
	ErrInputEmpty = errors.New("input is empty")
)

// ParseError reports a failure to parse an input value as a requested type.
// Input retains the original value, and Cause may also contain it. Take care
// when logging or exposing either field or the wrapped error.
type ParseError struct {
	Cause error
	Input string
	Type  string
}

// Error returns a description of the parsing failure.
func (err *ParseError) Error() string {
	return "failed to parse input as " + err.Type
}

// Unwrap returns the underlying parsing error.
func (err *ParseError) Unwrap() error {
	return err.Cause
}

// ValidationCode identifies the reason a validation error occurred.
type ValidationCode string

const (
	// AboveMax indicates that a numeric value is above its maximum.
	AboveMax ValidationCode = "above_maximum"

	// AfterEnd is reserved for code outside the current built-in rules.
	AfterEnd ValidationCode = "after_end"

	// BeforeStart is reserved for code outside the current built-in rules.
	BeforeStart ValidationCode = "before_start"

	// BelowMin indicates that a numeric value is below its minimum.
	BelowMin ValidationCode = "below_minimum"

	// FalseValue indicates that False rejected a true value.
	FalseValue ValidationCode = "false_value"

	// InvalidCharacter indicates that a string contains an invalid character.
	InvalidCharacter ValidationCode = "invalid_character"

	// InvalidPrefix indicates that a string does not have the required prefix.
	InvalidPrefix ValidationCode = "invalid_prefix"

	// InvalidRange indicates that a range is invalid or ordered incorrectly.
	InvalidRange ValidationCode = "invalid_range"

	// InvalidSuffix indicates that a string does not have the required suffix.
	InvalidSuffix ValidationCode = "invalid_suffix"

	// ItemRequired indicates that a required value is empty.
	ItemRequired ValidationCode = "required"

	// LengthTooLong indicates that a string exceeds its maximum rune length.
	LengthTooLong ValidationCode = "length_too_long"

	// LengthTooShort indicates that a string is below its minimum rune length.
	LengthTooShort ValidationCode = "length_too_short"

	// NotAllowed indicates that a value is not in an allowed set.
	NotAllowed ValidationCode = "not_allowed"

	// OutOfRange indicates that a numeric value is outside an inclusive range.
	OutOfRange ValidationCode = "out_of_range"

	// TrueValue indicates that True rejected a false value.
	TrueValue ValidationCode = "true_value"

	// WithinRange indicates that a numeric value is within an excluded range.
	WithinRange ValidationCode = "within_range"
)

// ValidationError describes a validation failure for a value. Value retains
// the original value, and Message may contain sensitive information.
type ValidationError[T any] struct {
	Code    ValidationCode
	Message string
	Value   T
}

// Error returns the validation error message.
func (err *ValidationError[T]) Error() string {
	return err.Message
}

// ValidationErrors is a collection of validation errors.
type ValidationErrors []error

// Error returns all non-nil error messages separated by newlines.
func (errs ValidationErrors) Error() string {
	var builder strings.Builder
	first := true

	for _, err := range errs {
		if err == nil {
			continue
		}

		if !first {
			builder.WriteByte('\n')
		}

		builder.WriteString(err.Error())
		first = false
	}
	return builder.String()
}

// Unwrap returns a copy of the non-nil contained errors in their original
// order.
func (errs ValidationErrors) Unwrap() []error {
	out := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			out = append(out, err)
		}
	}
	return out
}
