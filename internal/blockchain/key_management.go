package blockchain

import (
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
)

func (c *Client) Auth() (*bind.TransactOpts, error) {
	if c == nil || c.signer == nil {
		return nil, ErrSignerNotConfigured
	}
	return bind.NewKeyedTransactor(c.signer, c.ChainId), nil
}
