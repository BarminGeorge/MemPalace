package service

import "errors"

var (
	ErrNotFound     = errors.New("round not found or expired")
	ErrValidation   = errors.New("validation error")
	ErrUnauthorized = errors.New("unauthorized")
	ErrAuthFailed   = errors.New("authentication failed")
)
