package apperrors

import "errors"

var (
	ErrEmpty         = errors.New("empty")
	ErrTooLong       = errors.New("too long")
	ErrInvalid       = errors.New("invalid")
	ErrNotFound      = errors.New("not found")
	ErrConflict      = errors.New("conflict")
	ErrInternal      = errors.New("internal")
	ErrType          = errors.New("type")
	ErrSyntax        = errors.New("syntax")
	ErrAlreadyExists = errors.New("already exists")
	ErrInvalidInput  = errors.New("invalid input")
	ErrExpired       = errors.New("expired")
	// ErrTooMuch       = errors.New("too much")
)
