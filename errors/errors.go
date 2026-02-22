package errors

import (
	"errors"
	"fmt"
)

// Standard errors
var (
	ErrUnauthorized     = errors.New("authentication required or invalid API key")
	ErrNotFound         = errors.New("resource not found")
	ErrBadRequest       = errors.New("invalid request")
	ErrConflict         = errors.New("resource conflict")
	ErrInternalServer   = errors.New("internal server error")
	ErrServiceUnavail   = errors.New("service unavailable")
	ErrUnexpectedStatus = errors.New("unexpected status code")

	ErrTorrentNotFound  = errors.New("torrent not found")
	ErrCategoryNotFound = errors.New("category not found")
	ErrTagNotFound      = errors.New("tag not found")
	ErrRuleNotFound     = errors.New("rule not found")
)

// Wrap wraps an error with additional context
func Wrap(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	msg := fmt.Sprintf(format, args...)
	return fmt.Errorf("%s: %w", msg, err)
}

// New creates a new error with the given message
func New(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

// Is reports whether any error in err's chain matches target
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As finds the first error in err's chain that matches target
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}
