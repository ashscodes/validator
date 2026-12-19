package validator

import (
	"errors"
	"strings"
	"testing"
)

func FuzzParseTimeRange(f *testing.F) {
	f.Add("2026-01-01T00:00:00Z|2026-01-02T00:00:00Z")
	f.Add("2026-01-02T00:00:00Z;2026-01-01T00:00:00Z")
	f.Add("")
	f.Add("invalid|invalid")
	f.Add("a|b;c")

	f.Fuzz(func(t *testing.T, input string) {
		_, err := ParseTimeRange(input)
		if err != nil {
			var parseErr *ParseError
			ok := errors.As(err, &parseErr)
			if !ok {
				t.Fatalf("got %T, want *ParseError", err)
			}

			if parseErr.Input != input || parseErr.Type != "time range" {
				t.Errorf("unexpected parse error: %#v", parseErr)
			}
			return
		}

		count := strings.Count(input, "|") +
			strings.Count(input, ";") +
			strings.Count(input, "~")

		if count != 1 {
			t.Errorf("accepted input with %d separators: %q", count, input)
		}
	})
}
