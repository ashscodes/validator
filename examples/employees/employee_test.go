package main

import (
	"testing"

	"github.com/ashscodes/validator"
)

func TestEmployeeParser(t *testing.T) {
	parse := validator.Compose(parseEmployee, validateEmployee)

	tests := []struct {
		name      string
		input     string
		wantError bool
	}{
		{
			"valid inactive employee",
			`{"name":"Sam","email":"sam@example.com","age":18,"join_date":"2026-01-01","active":false}`,
			false,
		},
		{
			"underage",
			`{"name":"Sam","email":"sam@example.com","age":17,"join_date":"2026-01-01","active":true}`,
			true,
		},
		{
			"missing active",
			`{"name":"Sam","email":"sam@example.com","age":18,"join_date":"2026-01-01"}`,
			true,
		},
		{
			"invalid date",
			`{"name":"Sam","email":"sam@example.com","age":18,"join_date":"invalid","active":true}`,
			true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := parse(test.input)
			if (err != nil) != test.wantError {
				t.Fatalf("got error %v, want error %t", err, test.wantError)
			}

			if test.name == "valid inactive employee" && value.Active {
				t.Error("active should remain false")
			}
		})
	}
}
