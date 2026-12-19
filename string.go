package validator

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const messageInvalidCharIndex = "character at byte index %d is not %s"

// ParseString parses the input string and returns it unchanged. It always
// succeeds and returns no error.
func ParseString(input string) (string, error) {
	return input, nil
}

// AlphaNumeric validates that the string contains only alphanumeric characters
// (0-9, A-Z, a-z). Returns a ValidationError if any non-alphanumeric character
// is found.
func AlphaNumeric(value string) error {
	for i, r := range value {
		if r < '0' ||
			(r > '9' && r < 'A') ||
			(r > 'Z' && r < 'a') ||
			r > 'z' {
			return &ValidationError[string]{
				Code:    InvalidCharacter,
				Message: fmt.Sprintf(messageInvalidCharIndex, i, "alphanumeric"),
				Value:   value,
			}
		}
	}
	return nil
}

// HasPrefix validates that the string starts with the specified prefix. Returns
// a ValidationError if the string does not have the prefix.
func HasPrefix(prefix string) Validator[string] {
	return func(value string) error {
		if !strings.HasPrefix(value, prefix) {
			return &ValidationError[string]{
				Code:    InvalidPrefix,
				Message: "string does not have the required prefix",
				Value:   value,
			}
		}
		return nil
	}
}

// HasSuffix validates that the string ends with the specified suffix. Returns
// a ValidationError if the string does not have the suffix.
func HasSuffix(suffix string) Validator[string] {
	return func(value string) error {
		if !strings.HasSuffix(value, suffix) {
			return &ValidationError[string]{
				Code:    InvalidSuffix,
				Message: "string does not have the required suffix",
				Value:   value,
			}
		}
		return nil
	}
}

// Latin validates that the string contains only alphabetic characters from the
// Latin script. Precomposed letters with diacritics, such as é, are accepted;
// separate combining marks are rejected. It returns a ValidationError for the
// first rune that is not a Latin letter.
func Latin(value string) error {
	for i, r := range value {
		if !unicode.IsLetter(r) || !unicode.Is(unicode.Latin, r) {
			return &ValidationError[string]{
				Code:    InvalidCharacter,
				Message: fmt.Sprintf(messageInvalidCharIndex, i, "latin"),
				Value:   value,
			}
		}
	}
	return nil
}

// MaxLength returns a validator that permits at most maximum Unicode code
// points. Each invalid UTF-8 byte is counted as one replacement rune.
// It returns an error if maximum is negative.
func MaxLength(maximum int) (Validator[string], error) {
	if maximum < 0 {
		return nil, fmt.Errorf("maximum length must be non-negative: %d", maximum)
	}

	return func(value string) error {
		length := utf8.RuneCountInString(value)
		if length > maximum {
			return &ValidationError[string]{
				Code:    LengthTooLong,
				Message: fmt.Sprintf("value must contain at most %d characters", maximum),
				Value:   value,
			}
		}
		return nil
	}, nil
}

// MinLength returns a validator that requires at least minimum Unicode code
// points. Each invalid UTF-8 byte is counted as one replacement rune.
// It returns an error if minimum is negative.
func MinLength(minimum int) (Validator[string], error) {
	if minimum < 0 {
		return nil, fmt.Errorf("minimum length must be non-negative: %d", minimum)
	}

	return func(value string) error {
		length := utf8.RuneCountInString(value)
		if length < minimum {
			return &ValidationError[string]{
				Code:    LengthTooShort,
				Message: fmt.Sprintf("value must contain at least %d characters", minimum),
				Value:   value,
			}
		}
		return nil
	}, nil
}

// Numeric validates that the string contains only numeric characters (0-9).
// Returns a ValidationError if any non-numeric character is found.
func Numeric(value string) error {
	for i, r := range value {
		if r < '0' || r > '9' {
			return &ValidationError[string]{
				Code:    InvalidCharacter,
				Message: fmt.Sprintf(messageInvalidCharIndex, i, "numeric"),
				Value:   value,
			}
		}
	}
	return nil
}

// Required validates that the string is not empty. Whitespace-only strings are
// accepted.
func Required(value string) error {
	if value == "" {
		return &ValidationError[string]{
			Code:    ItemRequired,
			Message: "value is required",
			Value:   value,
		}
	}
	return nil
}
