package openmensa

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	json "encoding/json/v2"
)

// maxErrorBody caps how much of an error response body is read into
// [Error.Message], so a misbehaving server cannot exhaust memory.
const maxErrorBody = 512

// Error describes a failed API request.
//
// Use [errors.As] to extract it from the error chain returned by any
// service method, and [IsNotFound] as a shorthand for the 404 case.
type Error struct {
	// Method is the HTTP method of the failed request.
	Method string
	// URL is the URL of the failed request.
	URL string
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// Status is the HTTP status line, e.g. "404 Not Found".
	Status string
	// Message is the error message reported by the API, if any.
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	msg := e.Status
	if e.Message != "" {
		msg += ": " + e.Message
	}
	return fmt.Sprintf("%s %s: %s", e.Method, e.URL, msg)
}

// IsNotFound reports whether err is an [*Error] with HTTP status 404.
func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.StatusCode == http.StatusNotFound
}

// newError builds an [*Error] from a failed response, best-effort
// extracting a human-readable message from the response body.
func newError(req *http.Request, resp *http.Response) *Error {
	e := &Error{
		Method:     req.Method,
		URL:        req.URL.String(),
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if err != nil || len(body) == 0 {
		return e
	}

	// Many OpenMensa errors are JSON objects with a "message" field;
	// fall back to the raw body otherwise.
	var payload struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &payload) == nil && payload.Message != "" {
		e.Message = payload.Message
		return e
	}
	e.Message = strings.TrimSpace(string(body))
	return e
}
