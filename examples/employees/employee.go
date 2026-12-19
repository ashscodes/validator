package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ashscodes/validator"
)

// Employee represents the validated employee data accepted by the example.
type Employee struct {
	Active   bool
	Age      int
	Email    string
	JoinDate time.Time
	Name     string
}

// employeeRequest represents the JSON received by the endpoint. Pointers
// distinguish missing age and active fields from zero and false.
type employeeRequest struct {
	Active   *bool  `json:"active"`
	Age      *int   `json:"age"`
	Email    string `json:"email"`
	JoinDate string `json:"join_date"`
	Name     string `json:"name"`
}

// parseEmployee decodes a JSON request and parses its join date. Business
// validation is performed separately.
func parseEmployee(input string) (Employee, error) {
	var request employeeRequest
	err := json.Unmarshal([]byte(input), &request)
	if err != nil {
		return Employee{}, fmt.Errorf("invalid employee JSON: %w", err)
	}

	if request.Age == nil {
		return Employee{}, fmt.Errorf("age is required")
	}

	if request.Active == nil {
		return Employee{}, fmt.Errorf("active is required")
	}

	parseDate := validator.ParseTimeWithFormats(time.DateOnly)
	joinDate, err := parseDate(request.JoinDate)
	if err != nil {
		return Employee{}, fmt.Errorf("invalid join date: %w", err)
	}

	return Employee{
		Name:     request.Name,
		Email:    request.Email,
		Age:      *request.Age,
		JoinDate: joinDate,
		Active:   *request.Active,
	}, nil
}

// validateEmployee applies the example's employee business rules. It returns
// the first validation error.
func validateEmployee(employee Employee) error {
	err := validator.Required(employee.Name)
	if err != nil {
		return fmt.Errorf("name: %w", err)
	}

	err = validator.Required(employee.Email)
	if err != nil {
		return fmt.Errorf("email: %w", err)
	}

	minimumAge, err := validator.Min(18)
	if err != nil {
		return fmt.Errorf("configure minimum age: %w", err)
	}

	err = minimumAge(employee.Age)
	if err != nil {
		return fmt.Errorf("age: %w", err)
	}

	return nil
}
