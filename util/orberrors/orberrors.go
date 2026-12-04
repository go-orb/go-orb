// Package orberrors provides an error that must be transported on client<->server operations.
package orberrors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Error is the orb error, it contain's a "Code" additional to the Message.
//
// Wrapped is excluded from the struct tags on purpose, an `error` can neither be
// marshaled nor unmarshaled in a meaningful way; MarshalJSON and UnmarshalJSON
// below transport it as a plain string instead.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Wrapped error  `json:"-"`
}

// jsonError is the wire format of Error.
type jsonError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Wrapped string `json:"wrapped,omitempty"`
}

// MarshalJSON implements json.Marshaler, it renders the wrapped error as a string.
func (e *Error) MarshalJSON() ([]byte, error) {
	if e == nil {
		return []byte("null"), nil
	}

	tmp := jsonError{Code: e.Code, Message: e.Message}
	if e.Wrapped != nil {
		tmp.Wrapped = e.Wrapped.Error()
	}

	return json.Marshal(tmp)
}

// UnmarshalJSON implements json.Unmarshaler, a wrapped error is restored as a
// plain error carrying the transported message.
func (e *Error) UnmarshalJSON(data []byte) error {
	var tmp jsonError

	err := json.Unmarshal(data, &tmp)
	if err != nil {
		return err
	}

	e.Code = tmp.Code
	e.Message = tmp.Message

	if tmp.Wrapped != "" {
		e.Wrapped = errors.New(tmp.Wrapped)
	} else {
		e.Wrapped = nil
	}

	return nil
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}

	if e.Wrapped != nil {
		return fmt.Sprintf("%s: %s", e.Message, e.Wrapped.Error())
	}

	return e.Message
}

// Toerror converts the "Error" to "error",
// same as doing <variableWithTypeError>.(error).
func (e *Error) Toerror() error {
	if e == nil {
		return nil
	}

	return e
}

// Wrap creates a new error and wraps another error.
func (e *Error) Wrap(err error) *Error {
	if e == nil {
		return nil
	}

	return &Error{
		Code:    e.Code,
		Message: e.Message,
		Wrapped: err,
	}
}

// WrapNew creates a new error and wraps another error with a new message.
func (e *Error) WrapNew(message string) *Error {
	if e == nil {
		return nil
	}

	return &Error{
		Code:    e.Code,
		Message: e.Message,
		Wrapped: errors.New(message),
	}
}

// WrapF creates a new error and wraps another error with a new message and args.
func (e *Error) WrapF(message string, args ...any) *Error {
	if e == nil {
		return nil
	}

	return &Error{
		Code:    e.Code,
		Message: e.Message,
		Wrapped: fmt.Errorf(message, args...),
	}
}

// Unwrap returns the wrapped error.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Wrapped
}

// Is returns if the given error is an (orb)Error with the same code and message.
func (e *Error) Is(err error) bool {
	if e == nil {
		return err == nil
	}

	orberr, ok := err.(*Error)
	if !ok || orberr == nil {
		return false
	}

	return orberr.Code == e.Code && orberr.Message == e.Message
}

// New creates a new orb error with the given parameters.
func New(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// StatusClientClosedRequest is the non-standard nginx status code for a request
// canceled by the client, there's no net/http constant for it.
const StatusClientClosedRequest = 499

// newHTTP creates the HTTP error from the given code.
func newHTTP(code int) *Error {
	message := strings.ToLower(http.StatusText(code))
	if message == "" {
		if code == StatusClientClosedRequest {
			message = "client closed request"
		} else {
			message = fmt.Sprintf("status %d", code)
		}
	}

	return &Error{
		Code:    code,
		Message: message,
	}
}

// HTTP returns an orb error with the given status code and a static message.
func HTTP(code int) *Error {
	switch code {
	case http.StatusServiceUnavailable:
		return ErrUnavailable
	case http.StatusNotImplemented:
		return ErrNotImplemented
	case http.StatusInternalServerError:
		return ErrInternalServerError
	case StatusClientClosedRequest:
		return ErrCanceled
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusRequestTimeout:
		return ErrRequestTimeout
	case http.StatusBadRequest:
		return ErrBadRequest
	default:
		return newHTTP(code)
	}
}

// From wraps an error into orberrors.Error.
func From(err error) *Error {
	// nil input = nil output.
	if err == nil {
		return nil
	}

	// Already an orberror?
	if orbErr, ok := errors.AsType[*Error](err); ok {
		return orbErr
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return ErrRequestTimeout.Wrap(err)
	}

	if errors.Is(err, context.Canceled) {
		return ErrCanceled.Wrap(err)
	}

	// Else make a copy.
	return &Error{
		Code:    http.StatusInternalServerError,
		Message: "internal server error",
		Wrapped: err,
	}
}

// As tries to convert an `error` into an `*orberrors.Error`.
func As(err error) (*Error, bool) {
	var orbe *Error

	if errors.As(err, &orbe) && orbe != nil {
		return orbe, true
	}

	return nil, false
}

// A list of default errors.
var (
	ErrBadRequest          = newHTTP(http.StatusBadRequest)          // 400
	ErrUnauthorized        = newHTTP(http.StatusUnauthorized)        // 401
	ErrNotFound            = newHTTP(http.StatusNotFound)            // 404
	ErrRequestTimeout      = newHTTP(http.StatusRequestTimeout)      // 408
	ErrCanceled            = newHTTP(StatusClientClosedRequest)      // 499
	ErrUnimplemented       = newHTTP(http.StatusNotImplemented)      // 501
	ErrNotImplemented      = newHTTP(http.StatusNotImplemented)      // 501
	ErrUnavailable         = newHTTP(http.StatusServiceUnavailable)  // 503
	ErrInternalServerError = newHTTP(http.StatusInternalServerError) // 500
)
