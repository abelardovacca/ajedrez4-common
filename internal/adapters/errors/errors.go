// Package errors provides domain-level error types suitable for integration
// by external client and server repositories consuming the chess library.
package errors

import "fmt"

// FENError is returned when a FEN string cannot be parsed or represents an illegal position.
type FENError struct {
	Code    string // "invalid_format", "illegal_position", "missing_king", etc.
	Message string
}

func (e *FENError) Error() string {
	return fmt.Sprintf("FEN error [%s]: %s", e.Code, e.Message)
}

// NewFENError creates a FENError with the given code and message.
func NewFENError(code, message string) *FENError {
	return &FENError{Code: code, Message: message}
}
