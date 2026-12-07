package client

import "errors"

var (
	ErrRPCConnect          = errors.New("failed to connect to RPC")
	ErrWSSConnect          = errors.New("failed to connect to WSS")
	ErrChainID             = errors.New("failed to retrieve chain ID")
	ErrSignerNotConfigured = errors.New("Clef signer is not configured")
	ErrPendingNonce        = errors.New("failed to read the signer's pending nonce")
	ErrTxPending           = errors.New("stopped waiting before the transaction was mined")
)
