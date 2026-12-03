package blockchain

import (
	"context"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/core/types"
)

var nextNoncePattern = regexp.MustCompile(`next nonce (\d+)`)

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

		used := n.next
		err := transact(used)
		if err == nil {
			n.next++
			return nil
		}
		if !isNonceRejection(err) {
			return err
		}

		if !n.skipPast(err, used) {
			n.known = false
		}
		if attempt == 2 {
			return err
		}
	}
}

func (n *nonces) recover(err error, used uint64) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.skipPast(err, used) {
		return true
	}
	n.known = false
	return isNonceRejection(err)
}

func (n *nonces) skipPast(err error, used uint64) bool {
	msg := strings.ToLower(err.Error())

	next := used + 1
	switch {
	case strings.Contains(msg, "nonce too low"):
		if match := nextNoncePattern.FindStringSubmatch(msg); match != nil {
			if parsed, err := strconv.ParseUint(match[1], 10, 64); err == nil {
				next = max(next, parsed)
			}
		}
	case strings.Contains(msg, "replacement transaction underpriced"),
		strings.Contains(msg, "already known"):
	default:
		return false
	}

	if !n.known || n.next < next {
		n.next, n.known = next, true
	}
	return true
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
