package blockchain

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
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

		receipt, err := c.HTTP.SendTransactionSync(ctx, tx, syncTimeout(ctx))
		if err == nil {
			return tx, receipt, nil
		}

		if rpcErrorCode(err) == rpcTxSyncTimeout {
			slog.Info("transaction not mined within the sync window, polling for the receipt",
				"txHash", tx.Hash().Hex(), "nonce", tx.Nonce(), "window", maxSyncTimeout)
			receipt, err := bind.WaitMined(ctx, c.HTTP, tx.Hash())
			if err != nil {
				if ctx.Err() != nil {
					return tx, nil, fmt.Errorf("%w: %w", ErrTxPending, err)
				}
				return tx, nil, err
			}
			return tx, receipt, nil
		}

		c.nonces.forget()

		if ctx.Err() != nil {
			return tx, nil, fmt.Errorf("%w: %w", ErrTxPending, err)
		}
		if !isNonceRejection(err) || attempt == 2 {
			return nil, nil, err
		}
	}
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
