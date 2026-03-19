package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

var (
	ErrEmptyRequestBody    = errors.New("request body is required")
	ErrInvalidJSONBody     = errors.New("request body must be valid json")
	ErrUnknownJSONField    = errors.New("request body contains unknown fields")
	ErrMultipleJSONValues  = errors.New("request body must contain a single json object")
	ErrRequestBodyTooLarge = errors.New("request body must not exceed 1MB")
)

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return ErrEmptyRequestBody
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.Is(err, io.EOF):
			return ErrEmptyRequestBody
		case errors.As(err, &maxBytesErr):
			return ErrRequestBodyTooLarge
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			return ErrUnknownJSONField
		default:
			return ErrInvalidJSONBody
		}
	}

	var extra struct{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return ErrMultipleJSONValues
	}

	return nil
}
