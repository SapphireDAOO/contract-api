package feereceiver

import "errors"

var (
	ErrConnect          = errors.New("connecting to the fee receiver")
	ErrMissingToken     = errors.New("FEE_RECEIVER_TOKEN is not set")
	ErrInvalidProcessor = errors.New("processor must be simple or intermediated")
	ErrInvalidKind      = errors.New("kind must be single or meta")
	ErrUnknownToken     = errors.New("unknown token")
)
