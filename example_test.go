package validator_test

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/ashscodes/validator"
)

func ExampleCompose() {
	minimum, err := validator.Min(1)
	if err != nil {
		fmt.Println(err)
		return
	}

	parse := validator.Compose(validator.ParseInt, minimum)

	value, err := parse("42")
	fmt.Println(value, err)

	// Output: 42 <nil>
}

func ExampleMap() {
	parse := validator.Map(
		validator.Map(validator.ParseString, validator.TrimSpace),
		validator.ToLower,
	)

	value, err := parse("  HELLO  ")
	fmt.Println(value, err)

	// Output: hello <nil>
}

func ExampleMap_customType() {
	type userID int

	parse := validator.Map(validator.ParseInt, func(value int) (userID, error) {
		return userID(value), nil
	})

	value, err := parse("42")
	fmt.Println(value, err)

	// Output: 42 <nil>
}

func ExampleParseError() {
	_, err := validator.ParseInt("not-a-number")

	parseErr, ok := errors.AsType[*validator.ParseError](err)
	if !ok {
		fmt.Println("unexpected error")
		return
	}

	fmt.Println(parseErr.Type)
	fmt.Println(errors.Is(err, strconv.ErrSyntax))

	// Output:
	// int
	// true
}

func ExampleParseTimeRange() {
	parse := validator.Compose(validator.ParseTimeRange, validator.ValidTimeRange)

	value, err := parse("2026-01-01T10:00:00Z|2026-01-01T12:00:00Z")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(value.Duration())

	// Output: 2h0m0s
}
