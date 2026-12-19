package envx

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrRequired           = errors.New("required field is empty")
	ErrValidation         = errors.New("validation failed")
	ErrUnsupportedType    = errors.New("unsupported type")
	ErrParse              = errors.New("parse error")
	ErrProvider           = errors.New("provider error")
	ErrWatchNotConfigured = errors.New("watch not configured")
	ErrInvalidOption      = errors.New("invalid option")
)

type Error struct {
	Field string
	Err   error
}

func (e *Error) Error() string {
	return fmt.Sprintf("envx: %s: %v", e.Field, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// MultiError collects more than one configuration error.
// Use errors.Is and errors.As to inspect every error in the list.
type MultiError struct {
	Errors []error
}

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
