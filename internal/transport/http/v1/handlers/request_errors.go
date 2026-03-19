package handlers

import (
	"errors"
	"net/http"
)

func writeRequestDecodeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRequestBodyTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "invalid_argument", err.Error())
	case errors.Is(err, ErrEmptyRequestBody),
		errors.Is(err, ErrInvalidJSONBody),
		errors.Is(err, ErrUnknownJSONField),
		errors.Is(err, ErrMultipleJSONValues):
		writeError(w, http.StatusBadRequest, "invalid_argument", err.Error())
	default:
		writeError(w, http.StatusBadRequest, "invalid_argument", "request body must be valid json")
	}
}
