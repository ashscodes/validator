# Validator

A small, dependency-free Go library for parsing strings, transforming values, and validating them with composable functions.

Built around strongly typed Go functions, Validator makes it easy to define and compose custom parsers, transformations and validation rules.

## Requirements

Go 1.26 or later.

## Installation

```sh
go get github.com/ashscodes/validator
```

## Quick start

```go
package main

import (
    "fmt"
    "log"

    "github.com/ashscodes/validator"
)

func main() {
    portRange, err := validator.InRange(1, 65535)
    if err != nil {
        log.Fatal(err)
    }

    parsePort := validator.Compose(validator.ParseInt, portRange)

    port, err := parsePort("8080")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(port)
}
```

## Custom rules

A validator is an ordinary function that checks a typed value:

```go
func NotBlank(value string) error {
    if strings.TrimSpace(value) == "" {
        return &validator.ValidationError[string]{
            Code:    validator.ItemRequired,
            Message: "value must not be blank",
            Value:   value,
        }
    }
    return nil
}
```

```go
parseName := validator.Compose(
    validator.ParseString,
    NotBlank,
)
```

## Custom parsing and transformations

Parsing converts raw input into a typed value. Validation checks that value without changing it. Transformations fit between those steps when the parsed value should be changed before validation:

```go
func parseAge(input string) (int, error) {
    minimum, err := validator.Min(18)
    if err != nil {
        return 0, err
    }

    parse := validator.Compose(validator.ParseInt, minimum)
    return parse(input)
}
```

`Compose` runs the parser once, then validators in order until one fails. `Map` applies a `Transform` after parsing:

```go
parseName := validator.Compose(
    validator.Map(validator.ParseString, validator.TrimSpace),
    NotBlank,
)
```

Keep parsing for raw-input conversion, transformation for ordinary typed mapping, and validation for rules that accept or reject a typed value.

## Error handling

Parsing and validation errors expose inspectable fields:

```go
value, err := parseName(" ")
if err != nil {
    var parseErr *validator.ParseError
    if errors.As(err, &parseErr) {
        fmt.Println(parseErr.Type)
    }

    var validationErr *validator.ValidationError[string]
    if errors.As(err, &validationErr) {
        fmt.Println(validationErr.Code)
    }
}

_ = value
```

Do not log raw input or wrapped causes blindly; inspectable fields may contain sensitive data.

## Examples

- [Employee HTTP endpoint](examples/employees/)
- [Environment configuration](examples/config/)

## Licence

This project is licensed under the [MIT Licence](LICENSE).
