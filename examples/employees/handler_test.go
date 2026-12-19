package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmployeeHandler(t *testing.T) {
	valid := `{"name":"Sam","email":"sam@example.com","age":18,"join_date":"2026-01-01","active":false}`

	tests := []struct {
		name   string
		method string
		body   string
		status int
	}{
		{
			"valid",
			http.MethodPost,
			valid,
			http.StatusNoContent,
		},
		{
			"wrong method",
			http.MethodGet,
			valid,
			http.StatusMethodNotAllowed,
		},
		{
			"malformed JSON",
			http.MethodPost,
			`{"name":"sensitive-marker"`,
			http.StatusBadRequest,
		},
		{
			"too large",
			http.MethodPost,
			strings.Repeat("x", 1<<20+1),
			http.StatusRequestEntityTooLarge,
		},
		{
			"underage",
			http.MethodPost,
			`{"name":"Sam","email":"sam@example.com","age":17,"join_date":"2026-01-01","active":true}`,
			http.StatusBadRequest,
		},
	}

	handler := employeeHandler()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/employees", strings.NewReader(test.body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Errorf("got status %d, want %d", response.Code, test.status)
			}

			if strings.Contains(response.Body.String(), "sensitive-marker") {
				t.Error("response exposed request data")
			}
		})
	}
}
