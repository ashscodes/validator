package validator

import (
	"fmt"
	"strings"
	"time"
)

// TimeRange represents a time interval with a start and end time.
type TimeRange struct {
	End   time.Time
	Start time.Time
}

// Contains returns true if the value time is within a valid, inclusive
// TimeRange. Zero endpoints and ranges whose end is before their start are
// invalid and make Contains return false.
func (tr TimeRange) Contains(value time.Time) bool {
	return !tr.Start.IsZero() &&
		!tr.End.IsZero() &&
		!tr.End.Before(tr.Start) &&
		!value.Before(tr.Start) &&
		!value.After(tr.End)
}

// Duration returns the duration between the start and end time of the
// TimeRange. It returns 0 if either start or end is zero, or if end is before
// start.
func (tr TimeRange) Duration() time.Duration {
	if tr.Start.IsZero() ||
		tr.End.IsZero() ||
		tr.End.Before(tr.Start) {
		return 0
	}
	return tr.End.Sub(tr.Start)
}

// Overlaps returns true if the ranges share any instant, including a touching
// endpoint. It returns false if either range has a zero endpoint or an end
// before its start.
func (tr TimeRange) Overlaps(other TimeRange) bool {
	return !tr.Start.IsZero() &&
		!tr.End.IsZero() &&
		!tr.End.Before(tr.Start) &&
		!other.Start.IsZero() &&
		!other.End.IsZero() &&
		!other.End.Before(other.Start) &&
		!tr.Start.After(other.End) &&
		!tr.End.Before(other.Start)
}

// ParseDuration parses a duration string and returns a time.Duration. It
// returns a ParseError if the input cannot be parsed as a duration.
func ParseDuration(input string) (time.Duration, error) {
	value, err := time.ParseDuration(input)
	if err != nil {
		return 0, &ParseError{
			Cause: err,
			Input: input,
			Type:  "duration",
		}
	}
	return value, nil
}

// parseTimeWithFormat parses a time string using the specified format. It
// returns a ParseError if the input cannot be parsed with the given format.
func parseTimeWithFormat(input, format string) (time.Time, error) {
	value, err := time.Parse(format, input)
	if err != nil {
		return time.Time{}, &ParseError{
			Cause: err,
			Input: input,
			Type:  "time",
		}
	}
	return value, nil
}

// splitTimeRange splits input at its single '|', ';', or '~' separator. It
// returns a ParseError if input is empty or does not contain exactly one
// separator. Empty endpoints are left for the time parser to reject.
func splitTimeRange(input string) (string, string, error) {
	if input == "" {
		return "", "", &ParseError{
			Cause: ErrInputEmpty,
			Input: input,
			Type:  "time range",
		}
	}

	index := strings.IndexAny(input, "|;~")
	if index < 0 || index != strings.LastIndexAny(input, "|;~") {
		return "", "", &ParseError{
			Cause: fmt.Errorf("time range must contain exactly one separator: '|', ';', or '~'"),
			Input: input,
			Type:  "time range",
		}
	}
	return input[:index], input[index+1:], nil
}

// ParseTime parses a time string in RFC3339 format. It returns a ParseError if
// the input cannot be parsed as a time.
func ParseTime(input string) (time.Time, error) {
	return parseTimeWithFormat(input, time.RFC3339)
}

// ParseTimeRange parses two RFC3339 times separated by exactly one '|', ';',
// or '~'. It returns a ParseError describing the full range if splitting or
// parsing fails. Endpoint parse errors are available through the wrapped
// cause. It does not validate endpoint order or reject zero times; use
// ValidTimeRange to validate the parsed range.
func ParseTimeRange(input string) (TimeRange, error) {
	startStr, endStr, err := splitTimeRange(input)
	if err != nil {
		return TimeRange{}, err
	}

	start, err := ParseTime(startStr)
	if err != nil {
		return TimeRange{}, &ParseError{
			Cause: err,
			Input: input,
			Type:  "time range",
		}
	}

	end, err := ParseTime(endStr)
	if err != nil {
		return TimeRange{}, &ParseError{
			Cause: err,
			Input: input,
			Type:  "time range",
		}
	}

	return TimeRange{
		Start: start,
		End:   end,
	}, nil
}

// ParseTimeRangeWithFormats returns a parser for time ranges separated by
// exactly one '|', ';', or '~'. Endpoint formats cannot contain these
// separator characters. It tries each format in order, requiring the same
// format for both endpoints. With no formats, it uses RFC3339. The format
// list is copied when the parser is created. If all formats fail, the error
// wraps the endpoint error from the last format. Use ValidTimeRange to
// validate the parsed range.
func ParseTimeRangeWithFormats(formats ...string) Parser[TimeRange] {
	if len(formats) == 0 {
		return ParseTimeRange
	}

	layouts := append([]string(nil), formats...)

	return func(input string) (TimeRange, error) {
		startStr, endStr, err := splitTimeRange(input)
		if err != nil {
			return TimeRange{}, err
		}

		var lastErr error
		for _, layout := range layouts {
			start, err := parseTimeWithFormat(startStr, layout)
			if err != nil {
				lastErr = err
				continue
			}

			end, err := parseTimeWithFormat(endStr, layout)
			if err != nil {
				lastErr = err
				continue
			}

			return TimeRange{
				Start: start,
				End:   end,
			}, nil
		}

		return TimeRange{}, &ParseError{
			Cause: lastErr,
			Input: input,
			Type:  "time range",
		}
	}
}

// ParseTimeWithFormats returns a parser that tries the supplied formats in
// order and returns the first successful parse. With no formats, it uses
// RFC3339. The format list is copied when the parser is created.
func ParseTimeWithFormats(formats ...string) Parser[time.Time] {
	if len(formats) == 0 {
		return ParseTime
	}

	layouts := append([]string(nil), formats...)

	return func(input string) (time.Time, error) {
		var lastErr error
		for _, layout := range layouts {
			value, err := parseTimeWithFormat(input, layout)
			if err != nil {
				lastErr = err
				continue
			}
			return value, nil
		}

		return time.Time{}, &ParseError{
			Cause: lastErr,
			Input: input,
			Type:  "time",
		}
	}
}

// NewTimeRange creates and returns a new TimeRange with the specified start and
// end times.
func NewTimeRange(start, end time.Time) TimeRange {
	return TimeRange{
		Start: start,
		End:   end,
	}
}

// ValidTimeRange validates a TimeRange and returns an error if it is invalid. A
// TimeRange is invalid if the start or end time is zero, or if the end time is
// before the start time.
func ValidTimeRange(tr TimeRange) error {
	if tr.Start.IsZero() {
		return &ValidationError[TimeRange]{
			Code:    InvalidRange,
			Message: "start time is zero",
			Value:   tr,
		}
	}

	if tr.End.IsZero() {
		return &ValidationError[TimeRange]{
			Code:    InvalidRange,
			Message: "end time is zero",
			Value:   tr,
		}
	}

	if tr.End.Before(tr.Start) {
		return &ValidationError[TimeRange]{
			Code:    InvalidRange,
			Message: "end time is before start time",
			Value:   tr,
		}
	}
	return nil
}
