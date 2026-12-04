package orberrors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestErrorMessage(t *testing.T) {
	err := New(http.StatusTeapot, "i'm a teapot")
	if got, want := err.Error(), "i'm a teapot"; got != want {
		t.Errorf("got: %q, want: %q", got, want)
	}

	wrapped := err.Wrap(errors.New("no water"))
	if got, want := wrapped.Error(), "i'm a teapot: no water"; got != want {
		t.Errorf("got: %q, want: %q", got, want)
	}

	// The original must not have been modified.
	if got, want := err.Error(), "i'm a teapot"; got != want {
		t.Errorf("got: %q, want: %q", got, want)
	}
}

func TestNilReceiver(t *testing.T) {
	var err *Error

	if got := err.Error(); got != "" {
		t.Errorf("got: %q, want: %q", got, "")
	}

	if err.Toerror() != nil {
		t.Error("Toerror on a nil error should be nil")
	}

	if err.Wrap(errors.New("x")) != nil {
		t.Error("Wrap on a nil error should be nil")
	}
}

func TestIs(t *testing.T) {
	if !errors.Is(ErrNotFound, ErrNotFound) {
		t.Error("ErrNotFound should be itself")
	}

	// Wrapped by an orb error.
	if !errors.Is(ErrNotFound.Wrap(errors.New("nope")), ErrNotFound) {
		t.Error("a wrapping orb error should still be ErrNotFound")
	}

	// Wrapped by a plain error.
	if !errors.Is(fmt.Errorf("while doing x: %w", ErrNotFound), ErrNotFound) {
		t.Error("an orb error wrapped by fmt.Errorf should still be ErrNotFound")
	}

	if errors.Is(ErrNotFound, ErrBadRequest) {
		t.Error("ErrNotFound should not be ErrBadRequest")
	}
}

// ErrUnimplemented used to be a copy of ErrInternalServerError, which made
// every internal error compare equal to it.
func TestUnimplementedIsNotInternal(t *testing.T) {
	if errors.Is(ErrInternalServerError, ErrUnimplemented) {
		t.Error("an internal server error must not match ErrUnimplemented")
	}

	if got, want := ErrUnimplemented.Code, http.StatusNotImplemented; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}
}

func TestFrom(t *testing.T) {
	if From(nil) != nil {
		t.Error("From(nil) should be nil")
	}

	tests := []struct {
		name string
		err  error
		code int
	}{
		{"canceled", context.Canceled, StatusClientClosedRequest},
		{"deadline", context.DeadlineExceeded, http.StatusRequestTimeout},
		{"other", errors.New("boom"), http.StatusInternalServerError},
		{"orberror", ErrBadRequest, http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := From(test.err).Code; got != test.code {
				t.Errorf("got: %d, want: %d", got, test.code)
			}
		})
	}
}

func TestCodesHaveAMessage(t *testing.T) {
	for _, err := range []*Error{
		ErrBadRequest, ErrUnauthorized, ErrNotFound, ErrRequestTimeout,
		ErrCanceled, ErrUnimplemented, ErrNotImplemented, ErrUnavailable,
		ErrInternalServerError,
	} {
		if err.Message == "" {
			t.Errorf("error with code %d has an empty message", err.Code)
		}
	}
}

// The Wrapped field is an `error`, which encoding/json can neither marshal nor
// unmarshal on its own.
func TestJSONRoundTrip(t *testing.T) {
	err := ErrBadRequest.Wrap(errors.New("field 'name' is required"))

	b, merr := json.Marshal(err)
	if merr != nil {
		t.Fatalf("marshal: %v", merr)
	}

	got := &Error{}

	uerr := json.Unmarshal(b, got)
	if uerr != nil {
		t.Fatalf("unmarshal: %v", uerr)
	}

	if got.Code != err.Code || got.Message != err.Message {
		t.Errorf("got: %d/%q, want: %d/%q", got.Code, got.Message, err.Code, err.Message)
	}

	if got.Error() != err.Error() {
		t.Errorf("got: %q, want: %q", got.Error(), err.Error())
	}
}

func TestHTTP(t *testing.T) {
	got, want := HTTP(http.StatusNotFound), ErrNotFound
	if got != want {
		t.Errorf("got: %v, want: %v", got, want)
	}

	// Unknown codes get a generated error.
	if got, want := HTTP(http.StatusTeapot).Code, http.StatusTeapot; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}
}

func TestTypedNilAndWrappedTarget(t *testing.T) {
	var typedNil *Error

	if ErrNotFound.Is(typedNil) {
		t.Error("ErrNotFound.Is(typedNil) should be false")
	}

	oe, ok := As(typedNil)
	if ok || oe != nil {
		t.Errorf("As(typedNil) = (%v, %v), want (nil, false)", oe, ok)
	}

	wrappedTarget := fmt.Errorf("wrap: %w", ErrNotFound)
	if errors.Is(ErrNotFound, wrappedTarget) {
		t.Error("errors.Is(ErrNotFound, wrapped(ErrNotFound)) should be false")
	}
}
