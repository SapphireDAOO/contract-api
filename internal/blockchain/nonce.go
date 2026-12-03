package blockchain

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/core/types"
)

var nonceRejections = []string{
	"nonce too low",
	"nonce too high",
	"replacement transaction underpriced",
	"already known",
}

type nonces struct {
	mu    sync.Mutex
	next  uint64
	known bool
}

func (n *nonces) send(pending func() (uint64, error), transact func(nonce uint64) error) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	for attempt := 1; ; attempt++ {
		if err := n.load(pending); err != nil {
			return err
		}

		err := transact(n.next)
		if err == nil {
			n.next++
			return nil
		}
		if !isNonceRejection(err) {
			return err
		}

		n.known = false
		if attempt == 2 {
			return err
		}
	}
}

func (n *nonces) take(pending func() (uint64, error), sign func(nonce uint64) error) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if err := n.load(pending); err != nil {
		return err
	}
	if err := sign(n.next); err != nil {
		return err
	}
	n.next++
	return nil
}

func (n *nonces) forget() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.known = false
}

func (n *nonces) load(pending func() (uint64, error)) error {
	if n.known {
		return nil
	}
	next, err := pending()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPendingNonce, err)
	}
	n.next, n.known = next, true
	return nil
}

func isNonceRejection(err error) bool {
	msg := strings.ToLower(err.Error())
	for _, rejection := range nonceRejections {
		if strings.Contains(msg, rejection) {
			return true
		}
	}
	return false
}

func (c *Client) Transact(
	instance *bind.BoundContract, opts *bind.TransactOpts, data []byte,
) (*types.Transaction, error) {
	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}

	var tx *types.Transaction
	err := c.nonces.send(
		func() (uint64, error) { return c.HTTP.PendingNonceAt(ctx, opts.From) },
		func(nonce uint64) error {
			opts.Nonce = new(big.Int).SetUint64(nonce)
			var err error
			tx, err = bind.Transact(instance, opts, data)
			return err
		},
	)
	if err != nil {
		return nil, err
	}
	return tx, nil
}
