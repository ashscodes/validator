package validator

import "strings"

// Transform transforms a value of type A into a value of type B and returns the
// transformed value or an error.
type Transform[A, B any] func(A) (B, error)

// Map returns a parser that applies transform to the parsed value. If parsing
// fails, it returns the zero value of B and the parsing error without calling
// transform. Otherwise, it returns the transform's result.
//
// Parser and transform must not be nil. The returned parser panics if it
// attempts to call a nil function.
func Map[A, B any](parser Parser[A], transform Transform[A, B]) Parser[B] {
	return func(input string) (B, error) {
		value, err := parser(input)
		if err != nil {
			var zero B
			return zero, err
		}
		return transform(value)
	}
}

// TrimSpace removes leading and trailing Unicode whitespace from value. It
// always returns a nil error.
func TrimSpace(value string) (string, error) {
	return strings.TrimSpace(value), nil
}

// ToLower converts value to lowercase using Unicode case mapping. It always
// returns a nil error.
func ToLower(value string) (string, error) {
	return strings.ToLower(value), nil
}
