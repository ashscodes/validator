package validator

// Compose combines a parser with validators, returning a parser that validates
// the parsed value in order. It stops at the first parsing or validation error
// and returns that error alongside the value produced by the parser. A value
// returned with an error is not guaranteed to have passed validation.
//
// Compose copies the validator list when called. It does not make state
// captured by the parser or validators safe for concurrent use.
// The parser and validators must not be nil. The returned parser panics if it
// attempts to call a nil function.
func Compose[T any](parser Parser[T], validators ...Validator[T]) Parser[T] {
	rules := append([]Validator[T](nil), validators...)
	return func(input string) (T, error) {
		value, err := parser(input)
		if err != nil {
			return value, err
		}

		for _, validate := range rules {
			err = validate(value)
			if err != nil {
				return value, err
			}
		}
		return value, nil
	}
}
