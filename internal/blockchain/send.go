package blockchain

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

const (
	rpcTxSyncTimeout  = 4
	syncTimeoutMargin = 500 * time.Millisecond
	maxSyncTimeout    = 6 * time.Second
)

func (c *Client) TransactAndWait(
	ctx context.Context, instance *bind.BoundContract, opts *bind.TransactOpts, data []byte,
) (*types.Transaction, *types.Receipt, error) {
	for attempt := 1; ; attempt++ {
		tx, err := c.sign(ctx, instance, opts, data)
		if err != nil {
			return nil, nil, err
		}

		receipt, sent, err := c.broadcast(ctx, tx)
		if err == nil {
			return tx, receipt, nil
		}
		if sent {
			if ctx.Err() != nil && !errors.Is(err, ErrTxPending) {
				err = fmt.Errorf("%w: %w", ErrTxPending, err)
			}
			return tx, nil, err
		}

		if !c.nonces.recover(err, tx.Nonce()) || attempt == 2 {
			return nil, nil, err
		}
	}
}

func (c *Client) broadcast(ctx context.Context, tx *types.Transaction) (*types.Receipt, bool, error) {
	resent := false
	for {
		receipt, err := c.HTTP.SendTransactionSync(ctx, tx, syncTimeout(ctx))
		switch {
		case err == nil:
			return receipt, true, nil

		case rpcErrorCode(err) == rpcTxSyncTimeout, resent && isAlreadyKnown(err):
			slog.Info("transaction not mined within the sync window, polling for the receipt",
				"txHash", tx.Hash().Hex(), "nonce", tx.Nonce(), "window", maxSyncTimeout)
			receipt, err := c.waitMined(ctx, tx)
			return receipt, true, err

		case ctx.Err() != nil:
			return nil, true, err

		case isRateLimited(err):
			wait := retryBackoff + rand.N(retryBackoff)
			slog.Warn("RPC rate limited the transaction, resending it",
				"txHash", tx.Hash().Hex(), "nonce", tx.Nonce(), "retryIn", wait)
			select {
			case <-ctx.Done():
				return nil, false, fmt.Errorf("%w: %w", ctx.Err(), err)
			case <-time.After(wait):
			}
			resent = true

		default:
			return nil, false, err
		}
	}
}

func (c *Client) waitMined(ctx context.Context, tx *types.Transaction) (*types.Receipt, error) {
	receipt, err := bind.WaitMined(ctx, c.HTTP, tx.Hash())
	if err != nil && ctx.Err() != nil {
		return nil, fmt.Errorf("%w: %w", ErrTxPending, err)
	}
	return receipt, err
}

func isRateLimited(err error) bool {
	if httpErr, ok := errors.AsType[rpc.HTTPError](err); ok && httpErr.StatusCode == http.StatusTooManyRequests {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") || strings.Contains(msg, "too many requests")
}

func isAlreadyKnown(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "already known")
}

func (c *Client) sign(
	ctx context.Context, instance *bind.BoundContract, opts *bind.TransactOpts, data []byte,
) (*types.Transaction, error) {
	signOpts := *opts
	signOpts.NoSend = true
	if signOpts.Context == nil {
		signOpts.Context = ctx
	}

	to := instance.Address()
	gas, err := c.HTTP.EstimateGas(signOpts.Context, ethereum.CallMsg{
		From:  opts.From,
		To:    &to,
		Value: opts.Value,
		Data:  data,
	})
	if err != nil {
		return nil, err
	}
	signOpts.GasLimit = gas

	var tx *types.Transaction
	err = c.nonces.take(
		func() (uint64, error) { return c.HTTP.PendingNonceAt(signOpts.Context, opts.From) },
		func(nonce uint64) error {
			signOpts.Nonce = new(big.Int).SetUint64(nonce)
			var err error
			tx, err = bind.Transact(instance, &signOpts, data)
			return err
		},
	)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func syncTimeout(ctx context.Context) *time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return nil
	}
	wait := min(time.Until(deadline)-syncTimeoutMargin, maxSyncTimeout)
	if wait < time.Millisecond {
		return nil
	}
	return &wait
}

func rpcErrorCode(err error) int {
	if rpcErr, ok := errors.AsType[rpc.Error](err); ok {
		return rpcErr.ErrorCode()
	}
	return 0
}
