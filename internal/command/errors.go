package command

import "errors"

var (
	ErrInternalError = errors.New("internal server error")
	ErrPayloadRead   = errors.New("failed to read payload")
	ErrWrongPassword = errors.New("wrong password")
)
