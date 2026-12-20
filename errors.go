package envx

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrRequired means a required field has no value.
	ErrRequired = errors.New("required field is empty")
	// ErrValidation means a custom or type validator rejected the config.
	ErrValidation = errors.New("validation failed")
	// ErrUnsupportedType means the config, field, or validator type is not supported.
	ErrUnsupportedType = errors.New("unsupported type")
	// ErrParse means a value could not be converted or failed enum validation.
	ErrParse = errors.New("parse error")
	// ErrProvider means a provider failed to return values.
	ErrProvider = errors.New("provider error")
	// ErrWatchNotConfigured means StartWatching was called without WithWatch.
	ErrWatchNotConfigured = errors.New("watch not configured")
	// ErrInvalidOption means an option received an invalid value.
	ErrInvalidOption = errors.New("invalid option")
	// ErrInvalidTag is reserved for invalid struct tag values.
	ErrInvalidTag = errors.New("invalid tag")
	// ErrInvalidKey means a provider key violates the key naming rules,
	// for example a lowercase key for an auto-named field or an unknown
	// lowercase key from a non-Env provider.
	ErrInvalidKey = errors.New("invalid key")
)

// Error describes a problem on one config field.
type Error struct {
	// Field is the config key or field name related to the error.
	Field string
	// Err is the wrapped cause.
	Err error
}

// Error returns the field name and the wrapped cause.
func (e *Error) Error() string {
	return fmt.Sprintf("envx: %s: %v", e.Field, e.Err)
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

// MultiError collects more than one configuration error.
// Use errors.Is and errors.As to inspect every error in the list.
type MultiError struct {
	// Errors holds each collected field error in declaration order.
	Errors []error
}

// Error returns a summary line followed by each collected error on its own line.
func (m *MultiError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "envx: configuration has %d errors", len(m.Errors))
	for _, err := range m.Errors {
		b.WriteByte('\n')
		b.WriteString(err.Error())
	}
	return b.String()
}

// Unwrap returns the collected errors so errors.Is and errors.As can walk them.
func (m *MultiError) Unwrap() []error { return m.Errors }

func joinErrors(errs []error) error {
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		return &MultiError{Errors: errs}
	}
}

func appendError(errs []error, err error) []error {
	if err == nil {
		return errs
	}
	if m, ok := err.(*MultiError); ok {
		return append(errs, m.Errors...)
	}
	return append(errs, err)
}
