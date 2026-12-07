package client

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
)

const (
	IntermediateRelayer = "intermediate"
	NotesRelayer        = "notes"
	Automator           = "automator"
)

func (c *Client) Auth(role string) (*bind.TransactOpts, error) {
	if c == nil {
		return nil, ErrSignerNotConfigured
	}
	signer, ok := c.signers[role]
	if !ok {
		return nil, fmt.Errorf("%w: Clef %s address", ErrSignerNotConfigured, role)
	}

	opts := *signer
	return &opts, nil
}
