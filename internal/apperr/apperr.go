// Package apperr defines the typed errors that cross layer boundaries and map to HTTP statuses.
package apperr

import (
	"errors"
	"net/http"
)

type Kind string

const (
	KindBadRequest          Kind = "bad_request"
	KindGenerationExhausted Kind = "generation_exhausted"
	KindDuplicate           Kind = "duplicate"
	KindBlocked             Kind = "blocked"
	KindNotFound            Kind = "not_found"
	KindUnauthorized        Kind = "unauthorized"
	KindForbidden           Kind = "forbidden"
	KindUpstream            Kind = "upstream_error"
)

// Error carries a Kind so the API layer can map it to a status code and an {error, message} body.
type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

// Status returns the HTTP status code for this error's kind.
func (e *Error) Status() int {
	switch e.Kind {
	case KindBadRequest:
		return http.StatusBadRequest
	case KindGenerationExhausted, KindDuplicate:
		return http.StatusConflict
	case KindBlocked:
		return http.StatusUnprocessableEntity
	case KindNotFound:
		return http.StatusNotFound
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindUpstream:
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

func BadRequest(msg string) *Error          { return &Error{KindBadRequest, msg} }
func GenerationExhausted(msg string) *Error { return &Error{KindGenerationExhausted, msg} }
func NotFound(msg string) *Error            { return &Error{KindNotFound, msg} }
func Unauthorized(msg string) *Error        { return &Error{KindUnauthorized, msg} }
func Forbidden(msg string) *Error           { return &Error{KindForbidden, msg} }
func Upstream(msg string) *Error            { return &Error{KindUpstream, msg} }

func Duplicate(value string) *Error {
	return &Error{KindDuplicate, "value already exists: " + value}
}

func Blocked(value string) *Error {
	return &Error{KindBlocked, "value is blocked by the exclusion list: " + value}
}

// As extracts an *Error from err, or nil if there is none in the chain.
func As(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}
