// Package apperr defines stable error codes that travel from Go bindings
// to the frontend as "E:<code>|<english detail>" so the UI can translate
// known failures while keeping error wrapping compatible with errors.Is/As.
package apperr

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
)

// Code identifies a user-facing failure category.
type Code string

const (
	Encrypted         Code = "encrypted"
	WrongPassword     Code = "wrong_password"
	NotEncrypted      Code = "not_encrypted"
	InvalidPDF        Code = "invalid_pdf"
	NotFound          Code = "not_found"
	InvalidSelection  Code = "invalid_selection"
	UnsupportedFile   Code = "unsupported_file"
	DependencyMissing Code = "dependency_missing"
	ExternalFailed    Code = "external_failed"
	Timeout           Code = "timeout"
	Cancelled         Code = "cancelled"
	Unknown           Code = "unknown"
)

// Error attaches a stable Code to a causal error.
type Error struct {
	Code Code
	Err  error
}

// Error returns the underlying English detail.
func (e *Error) Error() string {
	if e.Err == nil {
		return string(e.Code)
	}
	return e.Err.Error()
}

// Unwrap returns the wrapped error so errors.Is and errors.As work.
func (e *Error) Unwrap() error {
	return e.Err
}

// New returns a new Error with the given code and message.
func New(code Code, msg string) error {
	return &Error{Code: code, Err: errors.New(msg)}
}

// Wrap attaches code to err. It returns nil when err is nil.
func Wrap(code Code, err error) error {
	if err == nil {
		return nil
	}
	return &Error{Code: code, Err: err}
}

// FromContext classifies a context cancellation or deadline error.
func FromContext(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Wrap(Timeout, err)
	}
	if errors.Is(err, context.Canceled) {
		return Wrap(Cancelled, err)
	}
	return err
}

// CodeOf extracts the stable Code from err, falling back to context and
// filesystem sentinels before returning Unknown. A permission error stays
// Unknown here: it usually means the output folder is read-only, and
// "file not found" would send the user looking for the wrong problem.
func CodeOf(err error) Code {
	if err == nil {
		return ""
	}
	var ae *Error
	if errors.As(err, &ae) && ae.Code != "" {
		return ae.Code
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return Timeout
	case errors.Is(err, context.Canceled):
		return Cancelled
	case errors.Is(err, fs.ErrNotExist):
		return NotFound
	default:
		return Unknown
	}
}

// Format encodes err as "E:<code>|<detail>" for Wails bindings.
func Format(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("E:%s|%w", CodeOf(err), err)
}
