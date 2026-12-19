package validator

import (
	"errors"
	"testing"
	"time"
)

func TestInvalidTimeRangeDurationIsZero(t *testing.T) {
	instant := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	ranges := []TimeRange{
		{},
		NewTimeRange(time.Time{}, instant),
		NewTimeRange(instant, time.Time{}),
		NewTimeRange(instant, instant.Add(-time.Hour)),
	}

	for _, value := range ranges {
		duration := value.Duration()
		if duration != 0 {
			t.Errorf("duration = %v, want zero", duration)
		}
	}
}

func TestParseDuration(t *testing.T) {
	value, err := ParseDuration("1h30m")
	if err != nil || value != 90*time.Minute {
		t.Errorf("got %v, %v; want 1h30m, nil", value, err)
	}

	_, err = ParseDuration("invalid")
	parseErr, ok := errors.AsType[*ParseError](err)
	if !ok {
		t.Fatalf("got %v, want ParseError", err)
	}

	if parseErr.Input != "invalid" || parseErr.Type != "duration" {
		t.Errorf("got parse error %#v", parseErr)
	}
}

func TestParseTimeRangeDoesNotValidateOrder(t *testing.T) {
	input := "2026-01-02T00:00:00Z|2026-01-01T00:00:00Z"

	value, err := ParseTimeRange(input)
	if err != nil {
		t.Fatalf("parsing reversed range: %v", err)
	}

	err = ValidTimeRange(value)
	if err == nil {
		t.Error("validation accepted a reversed range")
	}
}

func TestParseTimeRangeWithFormatsRejectsMalformedRange(t *testing.T) {
	parse := ParseTimeRangeWithFormats("2006-01-02")

	_, err := parse("2026-01-01|2026-02-01|2026-03-01")

	parseErr, ok := errors.AsType[*ParseError](err)
	if !ok {
		t.Fatalf("got %v, want *ParseError", err)
	}

	if parseErr.Type != "time range" {
		t.Errorf("got type %q, want time range", parseErr.Type)
	}
}

func TestParseTimeRangeWithFormatsUsesSameLayout(t *testing.T) {
	parse := ParseTimeRangeWithFormats("2006-01-02", "02/01/2006")

	value, err := parse("31/12/2026|01/01/2027")
	if err != nil {
		t.Fatalf("fallback format failed: %v", err)
	}

	wantStart := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	if !value.Start.Equal(wantStart) {
		t.Errorf("start = %v, want %v", value.Start, wantStart)
	}

	_, err = parse("2026-12-31|01/01/2027")
	if err == nil {
		t.Error("accepted endpoints with different formats")
	}
}

func TestParseTimeRangeWithFormatsWithoutLayouts(t *testing.T) {
	parse := ParseTimeRangeWithFormats()
	input := "2026-01-01T10:00:00Z|2026-01-01T12:00:00Z"

	value, err := parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value.Duration() != 2*time.Hour {
		t.Errorf("duration = %v, want 2h", value.Duration())
	}
}

func TestParseTimeRangeWithFormatsWrapsLastError(t *testing.T) {
	input := "31/12/2026|invalid"
	parse := ParseTimeRangeWithFormats("2006-01-02", "02/01/2006")

	_, err := parse(input)

	var rangeErr *ParseError
	found := errors.As(err, &rangeErr)
	if !found {
		t.Fatalf("got %v, want *ParseError", err)
	}

	if rangeErr.Input != input || rangeErr.Type != "time range" {
		t.Errorf("got range error %#v", rangeErr)
	}

	var endpointErr *ParseError
	found = errors.As(rangeErr.Cause, &endpointErr)
	if !found {
		t.Fatal("missing wrapped endpoint ParseError")
	}

	if endpointErr.Input != "invalid" || endpointErr.Type != "time" {
		t.Errorf("got endpoint error %#v", endpointErr)
	}

	var cause *time.ParseError
	found = errors.As(err, &cause)
	if !found {
		t.Fatal("missing underlying time.ParseError")
	}

	if cause.Layout != "02/01/2006" {
		t.Errorf("got layout %q, want last format", cause.Layout)
	}
}

func TestParseTimeRangeWrapsEndpointErrors(t *testing.T) {
	inputs := []string{
		"invalid|2026-01-01T00:00:00Z",
		"2026-01-01T00:00:00Z|invalid",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			_, err := ParseTimeRange(input)

			var rangeErr *ParseError
			found := errors.As(err, &rangeErr)
			if !found {
				t.Fatalf("got %v, want *ParseError", err)
			}

			if rangeErr.Input != input || rangeErr.Type != "time range" {
				t.Errorf("got range error %#v", rangeErr)
			}

			var endpointErr *ParseError
			found = errors.As(rangeErr.Cause, &endpointErr)
			if !found {
				t.Fatal("missing wrapped endpoint ParseError")
			}

			if endpointErr.Input != "invalid" || endpointErr.Type != "time" {
				t.Errorf("got endpoint error %#v", endpointErr)
			}

			var cause *time.ParseError
			found = errors.As(err, &cause)
			if !found {
				t.Error("missing underlying time.ParseError")
			}
		})
	}
}

func TestParseTimePreservesOffset(t *testing.T) {
	value, err := ParseTime("2026-01-01T12:00:00+02:30")
	if err != nil {
		t.Fatal(err)
	}

	_, offset := value.Zone()
	if offset != 2*60*60+30*60 {
		t.Errorf("offset = %d, want 9000 seconds", offset)
	}
}

func TestParseTimeWithFormats(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		parse := ParseTimeWithFormats()

		value, err := parse("2026-01-01T12:00:00Z")
		if err != nil {
			t.Fatal(err)
		}

		if value.Format(time.RFC3339) != "2026-01-01T12:00:00Z" {
			t.Errorf("got %v", value)
		}
	})

	t.Run("fallback", func(t *testing.T) {
		parse := ParseTimeWithFormats("2006-01-02", "02/01/2006")

		value, err := parse("31/12/2026")
		if err != nil {
			t.Fatal(err)
		}

		if value.Format(time.DateOnly) != "2026-12-31" {
			t.Errorf("got %v", value)
		}
	})
}

func TestParseTimeWithFormatsAllLayoutsFail(t *testing.T) {
	parse := ParseTimeWithFormats("2006-01-02", "02/01/2006")

	_, err := parse("invalid")
	parseErr, ok := errors.AsType[*ParseError](err)
	if !ok {
		t.Fatalf("got %v, want *ParseError", err)
	}

	if parseErr.Input != "invalid" || parseErr.Type != "time" {
		t.Errorf("unexpected parse error: %#v", parseErr)
	}
}

func TestSplitTimeRangeSeparators(t *testing.T) {
	tests := []struct {
		input     string
		start     string
		end       string
		wantError bool
	}{
		{
			"a|b",
			"a",
			"b",
			false,
		},
		{
			"a;b",
			"a",
			"b",
			false,
		},
		{
			"a~b",
			"a",
			"b",
			false,
		},
		{
			"|b",
			"",
			"b",
			false,
		},
		{
			"a|",
			"a",
			"",
			false,
		},
		{
			"",
			"",
			"",
			true,
		},
		{
			"ab",
			"",
			"",
			true,
		},
		{
			"a|b|c",
			"",
			"",
			true,
		},
		{
			"a|b;c",
			"",
			"",
			true,
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			start, end, err := splitTimeRange(test.input)
			if (err != nil) != test.wantError {
				t.Fatalf("got error %v, want error %t", err, test.wantError)
			}

			if !test.wantError &&
				(start != test.start || end != test.end) {
				t.Errorf("got %q, %q; want %q, %q", start, end, test.start, test.end)
			}
		})
	}
}

func TestTimeFormatParsersCopyFormats(t *testing.T) {
	t.Run("time", func(t *testing.T) {
		formats := []string{"02/01/2006"}
		parse := ParseTimeWithFormats(formats...)

		formats[0] = "2006-01-02"

		_, err := parse("31/12/2026")
		if err != nil {
			t.Fatalf("parser did not retain original format: %v", err)
		}
	})

	t.Run("range", func(t *testing.T) {
		formats := []string{"02/01/2006"}
		parse := ParseTimeRangeWithFormats(formats...)

		formats[0] = "2006-01-02"

		_, err := parse("30/12/2026|31/12/2026")
		if err != nil {
			t.Fatalf("parser did not retain original format: %v", err)
		}
	})
}

func TestTimeFunctions(t *testing.T) {
	start := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)
	rangeValue := NewTimeRange(start, end)

	if !rangeValue.Contains(start) || !rangeValue.Contains(end) {
		t.Error("TimeRange.Contains should include both boundaries")
	}

	if rangeValue.Contains(end.Add(time.Nanosecond)) {
		t.Error("TimeRange.Contains accepted a value after the end")
	}

	got := rangeValue.Duration()
	if got != 2*time.Hour {
		t.Errorf("TimeRange.Duration() = %v, want %v", got, 2*time.Hour)
	}

	if !rangeValue.Overlaps(NewTimeRange(end, end.Add(time.Hour))) {
		t.Error("TimeRange.Overlaps should include touching ranges")
	}

	if rangeValue.Overlaps(NewTimeRange(end.Add(time.Hour), end.Add(2*time.Hour))) {
		t.Error("TimeRange.Overlaps reported non-overlapping ranges")
	}

	err := ValidTimeRange(rangeValue)
	if err != nil {
		t.Errorf("ValidTimeRange returned unexpected error: %v", err)
	}

	input := start.Format(time.RFC3339) + "|" + end.Format(time.RFC3339)
	parsed, err := ParseTimeRange(input)
	if err != nil {
		t.Fatalf("ParseTimeRange(%q) returned unexpected error: %v", input, err)
	}

	if !parsed.Start.Equal(start) || !parsed.End.Equal(end) {
		t.Errorf("ParseTimeRange(%q) = %#v, want start %v and end %v", input, parsed, start, end)
	}

	_, err = ParseTime("invalid")
	if err == nil {
		t.Error("ParseTime(invalid input) returned nil error")
	}

	_, err = ParseTimeRange("invalid")
	if err == nil {
		t.Error("ParseTimeRange(invalid input) returned nil error")
	}

	custom := ParseTimeWithFormats("02/01/2006")
	tm, err := custom("01/02/2026")
	if err != nil || !tm.Equal(time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("ParseTimeWithFormats returned %v, %v", tm, err)
	}
}

func TestTimeRangeEqualEndpoints(t *testing.T) {
	instant := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	value := NewTimeRange(instant, instant)

	err := ValidTimeRange(value)
	if err != nil {
		t.Fatalf("equal endpoints rejected: %v", err)
	}

	if !value.Contains(instant) {
		t.Error("range does not contain its endpoint")
	}

	if value.Duration() != 0 {
		t.Errorf("duration = %v, want zero", value.Duration())
	}
}

func TestTimeRangeTouchingOverlap(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	middle := start.Add(time.Hour)
	end := middle.Add(time.Hour)

	first := NewTimeRange(start, middle)
	second := NewTimeRange(middle, end)

	if !first.Overlaps(second) {
		t.Error("touching ranges were not reported as overlapping")
	}
}

func TestValidTimeRangeRejectsInvalidEndpoints(t *testing.T) {
	instant := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name  string
		value TimeRange
	}{
		{
			"zero start",
			NewTimeRange(time.Time{}, instant),
		},
		{
			"zero end",
			NewTimeRange(instant, time.Time{}),
		},
		{
			"reversed",
			NewTimeRange(instant, instant.Add(-time.Hour)),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidTimeRange(test.value)
			validationErr, ok := errors.AsType[*ValidationError[TimeRange]](err)
			if !ok {
				t.Fatalf("got %v, want ValidationError", err)
			}

			if validationErr.Code != InvalidRange {
				t.Errorf("got code %q, want %q", validationErr.Code, InvalidRange)
			}
		})
	}
}
