package protocol

import "errors"

var (
	ErrInvalidMessage  = errors.New("invalid Message")
	ErrMessageTooLarge = errors.New("message too large")
	ErrInvalidFrame    = errors.New("Invalid frame")
)
