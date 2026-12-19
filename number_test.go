package validator

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestFixedWidthIntegerOverflow(t *testing.T) {
	tests := []struct {
		name  string
		parse func(string) (int64, error)
		input string
	}{
		{
			"int16 overflow",
			func(input string) (int64, error) {
				value, err := ParseInt16(input)
				return int64(value), err
			},
			"32768",
		},
		{
			"int32 overflow",
			func(input string) (int64, error) {
				value, err := ParseInt32(input)
				return int64(value), err
			},
			"2147483648",
		},
		{
			"uint16 overflow",
			func(input string) (int64, error) {
				value, err := ParseUint16(input)
				return int64(value), err
			},
			"65536",
		},
		{
			"uint32 overflow",
			func(input string) (int64, error) {
				value, err := ParseUint32(input)
				return int64(value), err
			},
			"4294967296",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := test.parse(test.input)
			if !errors.Is(err, strconv.ErrRange) {
				t.Errorf("got %v, want strconv.ErrRange", err)
			}
		})
	}
}

func TestFloatSpecialValues(t *testing.T) {
	minimum, err := Min(0.0)
	if err != nil {
		t.Fatalf("constructing Min: %v", err)
	}

	maximum, err := Max(10.0)
	if err != nil {
		t.Fatalf("constructing Max: %v", err)
	}

	value, err := ParseFloat64("NaN")
	if err != nil || !math.IsNaN(value) {
		t.Fatalf("parsing NaN: got %v, %v", value, err)
	}

	err = minimum(value)
	if err == nil {
		t.Error("minimum accepted NaN")
	}

	value, err = ParseFloat64("+Inf")
	if err != nil || !math.IsInf(value, 1) {
		t.Fatalf("parsing +Inf: got %v, %v", value, err)
	}

	err = minimum(value)
	if err != nil {
		t.Errorf("minimum rejected +Inf: %v", err)
	}

	err = maximum(value)
	if err == nil {
		t.Error("maximum accepted +Inf")
	}
}

func TestInRangeRejectsInvalidBounds(t *testing.T) {
	tests := []struct {
		name    string
		minimum float64
		maximum float64
	}{
		{
			"reversed",
			10,
			1,
		},
		{
			"NaN minimum",
			math.NaN(),
			10,
		},
		{
			"NaN maximum",
			1,
			math.NaN(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			check, err := InRange(test.minimum, test.maximum)
			if err == nil {
				t.Error("expected an error for invalid bounds")
			}

			if check != nil {
				t.Error("returned a validator for invalid bounds")
			}
		})
	}
}

func TestMaxRejectsNaNBound(t *testing.T) {
	check, err := Max(math.NaN())
	if err == nil {
		t.Error("expected an error for a NaN maximum")
	}

	if check != nil {
		t.Error("returned a validator for a NaN maximum")
	}
}

func TestMinRejectsNaNBound(t *testing.T) {
	check, err := Min(math.NaN())
	if err == nil {
		t.Error("expected an error for a NaN minimum")
	}

	if check != nil {
		t.Error("returned a validator for a NaN minimum")
	}
}

func TestNativeIntegerAndFloatErrors(t *testing.T) {
	tests := []struct {
		name  string
		parse func(string) error
		input string
		cause error
	}{
		{
			"float64 syntax",
			func(input string) error {
				_, err := ParseFloat64(input)
				return err
			},
			"not-a-number",
			strconv.ErrSyntax,
		},
		{
			"float64 range",
			func(input string) error {
				_, err := ParseFloat64(input)
				return err
			},
			"1e400",
			strconv.ErrRange,
		},
		{
			"int64 syntax",
			func(input string) error {
				_, err := ParseInt64(input)
				return err
			},
			"one",
			strconv.ErrSyntax,
		},
		{
			"int64 range",
			func(input string) error {
				_, err := ParseInt64(input)
				return err
			},
			"9223372036854775808",
			strconv.ErrRange,
		},
		{
			"uint64 syntax",
			func(input string) error {
				_, err := ParseUint64(input)
				return err
			},
			"-1",
			strconv.ErrSyntax,
		},
		{
			"uint64 range",
			func(input string) error {
				_, err := ParseUint64(input)
				return err
			},
			"18446744073709551616",
			strconv.ErrRange,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.parse(test.input)
			if !errors.Is(err, test.cause) {
				t.Errorf("got %v, want %v", err, test.cause)
			}

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("got %v, want *ParseError", err)
			}

			if parseErr.Input != test.input {
				t.Errorf("input = %q, want %q", parseErr.Input, test.input)
			}
		})
	}
}

func TestNotInRangeRejectsInvalidBounds(t *testing.T) {
	tests := []struct {
		name    string
		minimum float64
		maximum float64
	}{
		{
			"reversed",
			10,
			1,
		},
		{
			"NaN minimum",
			math.NaN(),
			10,
		},
		{
			"NaN maximum",
			1,
			math.NaN(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			check, err := NotInRange(test.minimum, test.maximum)
			if err == nil {
				t.Error("expected an error for invalid bounds")
			}

			if check != nil {
				t.Error("returned a validator for invalid bounds")
			}
		})
	}
}

func TestNumberParsers(t *testing.T) {
	tests := []struct {
		name  string
		parse func(string) (any, error)
		input string
		want  any
	}{
		{
			"ParseFloat32",
			func(input string) (any, error) {
				return ParseFloat32(input)
			},
			"1.25",
			float32(1.25),
		},
		{
			"ParseFloat64",
			func(input string) (any, error) {
				return ParseFloat64(input)
			},
			"1.25",
			float64(1.25),
		},
		{
			"ParseInt",
			func(input string) (any, error) {
				return ParseInt(input)
			},
			"-12",
			-12,
		},
		{
			"ParseInt8",
			func(input string) (any, error) {
				return ParseInt8(input)
			},
			"-12",
			int8(-12),
		},
		{
			"ParseInt16",
			func(input string) (any, error) {
				return ParseInt16(input)
			},
			"-12",
			int16(-12),
		},
		{
			"ParseInt32",
			func(input string) (any, error) {
				return ParseInt32(input)
			},
			"-12",
			int32(-12),
		},
		{
			"ParseInt64",
			func(input string) (any, error) {
				return ParseInt64(input)
			},
			"-12",
			int64(-12),
		},
		{
			"ParseUint",
			func(input string) (any, error) {
				return ParseUint(input)
			},
			"12",
			uint(12),
		},
		{
			"ParseUint8",
			func(input string) (any, error) {
				return ParseUint8(input)
			},
			"12",
			uint8(12),
		},
		{
			"ParseUint16",
			func(input string) (any, error) {
				return ParseUint16(input)
			},
			"12",
			uint16(12),
		},
		{
			"ParseUint32",
			func(input string) (any, error) {
				return ParseUint32(input)
			},
			"12",
			uint32(12),
		},
		{
			"ParseUint64",
			func(input string) (any, error) {
				return ParseUint64(input)
			},
			"12",
			uint64(12),
		},
	}

	for _, test := range tests {
		got, err := test.parse(test.input)
		if err != nil {
			t.Errorf("%s(%q) returned unexpected error: %v", test.name, test.input, err)
			continue
		}

		if got != test.want {
			t.Errorf("%s(%q) = %v, want %v", test.name, test.input, got, test.want)
		}
	}

	_, err := ParseInt("not-a-number")
	if err == nil {
		t.Error("ParseInt(invalid input) returned nil error")
	}

	_, err = ParseUint("-1")
	if err == nil {
		t.Error("ParseUint(negative input) returned nil error")
	}
}

func TestNumberValidators(t *testing.T) {
	inRange, err := InRange(1, 10)
	if err != nil {
		t.Fatalf("constructing InRange: %v", err)
	}

	err = inRange(5)
	if err != nil {
		t.Errorf("InRange accepted value returned unexpected error: %v", err)
	}

	notInRange, err := NotInRange(1, 10)
	if err != nil {
		t.Fatalf("constructing NotInRange: %v", err)
	}

	err = notInRange(11)
	if err != nil {
		t.Errorf("NotInRange outside value returned unexpected error: %v", err)
	}

	maximum, err := Max(10)
	if err != nil {
		t.Fatalf("constructing Max: %v", err)
	}

	minimum, err := Min(1)
	if err != nil {
		t.Fatalf("constructing Min: %v", err)
	}

	tests := []struct {
		name  string
		check Validator[int]
		input int
	}{
		{"InRange", inRange, 5},
		{"NotInRange", notInRange, 11},
		{"Max", maximum, 10},
		{"Min", minimum, 1},
	}

	for _, test := range tests {
		err := test.check(test.input)
		if err != nil {
			t.Errorf("%s(%v) returned unexpected error: %v", test.name, test.input, err)
		}
	}
}

func TestNumberValidatorsRejectNaN(t *testing.T) {
	inRange, err := InRange(1.0, 10.0)
	if err != nil {
		t.Fatalf("constructing InRange: %v", err)
	}

	notInRange, err := NotInRange(1.0, 10.0)
	if err != nil {
		t.Fatalf("constructing NotInRange: %v", err)
	}

	maximum, err := Max(10.0)
	if err != nil {
		t.Fatalf("constructing Max: %v", err)
	}

	minimum, err := Min(1.0)
	if err != nil {
		t.Fatalf("constructing Min: %v", err)
	}

	tests := []struct {
		name  string
		check Validator[float64]
	}{
		{
			"InRange",
			inRange,
		},
		{
			"NotInRange",
			notInRange,
		},
		{
			"Max",
			maximum,
		},
		{
			"Min",
			minimum,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.check(math.NaN())
			if err == nil {
				t.Fatal("accepted NaN, want validation error")
			}
		})
	}
}

func TestParseFloat32InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"malformed", "not-a-number"},
		{"overflow", "3.4028236e38"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseFloat32(test.input)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("got %v, want *ParseError", err)
			}

			if parseErr.Input != test.input || parseErr.Type != "float32" {
				t.Errorf("unexpected parse error: %#v", parseErr)
			}

			if !errors.Is(err, strconv.ErrRange) &&
				test.name == "overflow" {
				t.Errorf("got %v, want strconv.ErrRange", err)
			}
		})
	}
}

func TestParseInt8Boundaries(t *testing.T) {
	tests := []struct {
		input    string
		want     int8
		overflow bool
	}{
		{
			"-128",
			-128,
			false,
		},
		{
			"127",
			127,
			false,
		},
		{
			"-129",
			0,
			true,
		},
		{
			"128",
			0,
			true,
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			value, err := ParseInt8(test.input)
			if test.overflow {
				if !errors.Is(err, strconv.ErrRange) {
					t.Errorf("got %v, want range error", err)
				}
				return
			}

			if err != nil || value != test.want {
				t.Errorf("got %d, %v; want %d, nil", value, err, test.want)
			}
		})
	}
}

func TestParseUint8InvalidBounds(t *testing.T) {
	tests := []struct {
		input string
		cause error
	}{
		{"-1", strconv.ErrSyntax},
		{"256", strconv.ErrRange},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			_, err := ParseUint8(test.input)
			if !errors.Is(err, test.cause) {
				t.Errorf("got %v, want %v", err, test.cause)
			}
		})
	}
}

func TestRangeBoundaries(t *testing.T) {
	inside, err := InRange(1, 10)
	if err != nil {
		t.Fatalf("constructing InRange: %v", err)
	}

	outside, err := NotInRange(1, 10)
	if err != nil {
		t.Fatalf("constructing NotInRange: %v", err)
	}

	tests := []struct {
		name   string
		value  int
		inside bool
	}{
		{
			"below",
			0,
			false,
		},
		{
			"minimum",
			1,
			true,
		},
		{
			"maximum",
			10,
			true,
		},
		{
			"above",
			11,
			false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := inside(test.value)
			if (err == nil) != test.inside {
				t.Errorf("InRange(%d): got %v", test.value, err)
			}

			err = outside(test.value)
			if (err == nil) == test.inside {
				t.Errorf("NotInRange(%d): got %v", test.value, err)
			}
		})
	}
}
