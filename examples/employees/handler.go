package main

import (
	"errors"
	"io"
	"net/http"

	"github.com/ashscodes/validator"
)

// employeeHandler validates employee requests without storing them.
func employeeHandler() http.HandlerFunc {
	validate := validator.Compose(parseEmployee, validateEmployee)

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body := http.MaxBytesReader(w, r.Body, 1<<20)
		input, err := io.ReadAll(body)
		if err != nil {
			_, tooLarge := errors.AsType[*http.MaxBytesError](err)
			if tooLarge {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}

			http.Error(w, "could not read request body", http.StatusBadRequest)
			return
		}

		_, err = validate(string(input))
		if err != nil {
			http.Error(w, "invalid employee data", http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
