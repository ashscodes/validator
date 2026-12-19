package validator

import (
	"errors"
	"strconv"
	"testing"
)

func FuzzParseInt(f *testing.F) {
	for _, input := range []string{"0", "-1", "+42", "", " 1", "999999999999999999999999"} {
		f.Add(input)
	}

	f.Fuzz(func(t *testing.T, input string) {
		want, wantErr := strconv.Atoi(input)
		got, err := ParseInt(input)

		if wantErr == nil {
			if err != nil || got != want {
				t.Errorf("got %d, %v; want %d, nil", got, err, want)
			}
			return
		}

		var parseErr *ParseError
		ok := errors.As(err, &parseErr)
		if !ok {
			t.Fatalf("got %v, want ParseError", err)
		}

		if parseErr.Input != input || parseErr.Type != "int" {
			t.Errorf("unexpected parse error: %#v", parseErr)
		}

		if errors.Is(err, strconv.ErrRange) != errors.Is(wantErr, strconv.ErrRange) ||
			errors.Is(err, strconv.ErrSyntax) != errors.Is(wantErr, strconv.ErrSyntax) {
			t.Errorf("got cause %v, want cause %v", err, wantErr)
		}
	})
}
