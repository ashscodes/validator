package validator

import (
	"strings"
	"testing"
)

func TestLengthValidatorsCountRunes(t *testing.T) {
	tests := []struct {
		name      string
		construct func(int) (Validator[string], error)
		limit     int
		input     string
		wantError bool
	}{
		{
			"minimum at boundary",
			MinLength,
			2,
			"é界",
			false,
		},
		{
			"minimum below boundary",
			MinLength,
			3,
			"é界",
			true,
		},
		{
			"maximum at boundary",
			MaxLength,
			2,
			"é界",
			false,
		},
		{
			"maximum above boundary",
			MaxLength,
			1,
			"é界",
			true,
		},
		{
			"invalid byte counts as rune",
			MaxLength,
			1,
			"a\xff",
			true,
		},
		{
			"zero maximum allows empty",
			MaxLength,
			0,
			"",
			false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			check, err := test.construct(test.limit)
			if err != nil {
				t.Fatalf("constructing validator: %v", err)
			}

			err = check(test.input)
			if (err != nil) != test.wantError {
				t.Errorf("got error %v, want error %t", err, test.wantError)
			}
		})
	}
}

func TestLengthValidatorsRejectNegativeLimits(t *testing.T) {
	tests := []struct {
		name      string
		construct func(int) (Validator[string], error)
	}{
		{"MinLength", MinLength},
		{"MaxLength", MaxLength},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			check, err := test.construct(-1)
			if err == nil {
				t.Error("expected an error for a negative limit")
			}

			if check != nil {
				t.Error("returned a validator for a negative limit")
			}
		})
	}
}

func TestParseStringPreservesInput(t *testing.T) {
	input := "  MiXeD  "

	value, err := ParseString(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value != input {
		t.Errorf("got %q, want %q", value, input)
	}
}

func TestRequired(t *testing.T) {
	err := Required("")
	if err == nil {
		t.Error("accepted an empty string")
	}

	err = Required(" ")
	if err != nil {
		t.Errorf("rejected whitespace: %v", err)
	}

	err = Required("hello")
	if err != nil {
		t.Errorf("rejected a non-empty string: %v", err)
	}
}

func TestStringErrorsRedactInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		check Validator[string]
	}{
		{
			"AlphaNumeric",
			"secret#",
			AlphaNumeric,
		},
		{
			"Latin",
			"secret#",
			Latin,
		},
		{
			"Numeric",
			"12#34",
			Numeric,
		},
		{
			"HasPrefix",
			"secret#",
			HasPrefix("prefix"),
		},
		{
			"HasSuffix",
			"secret#",
			HasSuffix("suffix"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.check(test.input)
			if err == nil {
				t.Fatal("expected a validation error")
			}

			message := err.Error()
			if strings.Contains(message, test.input) || strings.Contains(message, "#") {
				t.Errorf("error message exposes input: %q", message)
			}
		})
	}
}

func TestStringFunctions(t *testing.T) {
	value, err := ParseString("hello")
	if err != nil || value != "hello" {
		t.Fatalf("ParseString(%q) = %q, %v; want %q, nil", "hello", value, err, "hello")
	}

	validators := []struct {
		name  string
		value string
		check Validator[string]
	}{
		{
			"AlphaNumeric",
			"abc123",
			AlphaNumeric,
		},
		{
			"Latin",
			"cafe",
			Latin,
		},
		{
			"Latin with diacritic",
			"café",
			Latin,
		},
		{
			"Numeric",
			"012345",
			Numeric,
		},
		{
			"HasPrefix",
			"prefix-value",
			HasPrefix("prefix-"),
		},
		{
			"HasSuffix",
			"value-suffix",
			HasSuffix("-suffix"),
		},
	}

	for _, test := range validators {
		err = test.check(test.value)
		if err != nil {
			t.Errorf("%s(%q) returned unexpected error: %v", test.name, test.value, err)
		}
	}

	invalid := []struct {
		name  string
		value string
		check Validator[string]
	}{
		{
			"AlphaNumeric",
			"abc-123",
			AlphaNumeric,
		},
		{
			"Latin",
			"cafe2",
			Latin,
		},
		{
			"Numeric",
			"12a",
			Numeric,
		},
		{
			"HasPrefix",
			"value",
			HasPrefix("prefix"),
		},
		{
			"HasSuffix",
			"value",
			HasSuffix("suffix"),
		},
	}

	for _, test := range invalid {
		err := test.check(test.value)
		if err == nil {
			t.Errorf("%s(%q) returned nil, want validation error", test.name, test.value)
		}
	}
}

func TestStringUnicodeEdges(t *testing.T) {
	t.Run("decomposed accent", func(t *testing.T) {
		err := Latin("e\u0301")
		if err == nil {
			t.Error("decomposed accent was accepted")
		}
	})

	t.Run("non-ASCII digits", func(t *testing.T) {
		err := Numeric("１２")
		if err == nil {
			t.Error("non-ASCII digits were accepted")
		}
	})

	t.Run("numeric ASCII plus sign", func(t *testing.T) {
		err := Numeric("+12")
		if err == nil {
			t.Error("plus sign was accepted")
		}
	})
}
