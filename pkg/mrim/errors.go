package mrim

import "errors"

var (
	ErrOutNil         = errors.New("out is nil")
	ErrOffNegative    = errors.New("off is negative")
	ErrNotEnoughBytes = errors.New("not enough bytes")
	ErrInvalidMagic   = errors.New("invalid magic")
	ErrEncodeFail     = errors.New("failed to encode")
	ErrDecodeFail     = errors.New("failed to decode")
)
