package tx

import (
	"context"
	"errors"
	"log/slog"
	"math/big"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type Response struct {
	Receipt *types.Receipt
	Result  *string
}

func SimulateAndBroadcast(ctx context.Context, instance *bind.BoundContract,
	client *blockchain.Client, intermediatedOperatorAddress, contractAddress common.Address,
	data []byte) (*Response, error) {
	msg := ethereum.CallMsg{
		From: intermediatedOperatorAddress,
		To:   &contractAddress,
		Data: data,
	}

	result, err := client.HTTP.CallContract(ctx, msg, nil)
	if err != nil {
		return nil, err
	}

	auth, err := client.Auth(blockchain.IntermediateRelayer)

	if err != nil {
		return nil, err
	}

	tx, receipt, err := client.TransactAndWait(ctx, instance, auth, data)

	switch {
	case errors.Is(err, blockchain.ErrTxPending):
		slog.Warn("stopped waiting for the transaction, it is still in flight",
			"txHash", tx.Hash().Hex(), "reason", err)

		result := new(big.Int).SetBytes(result).String()
		return &Response{Result: &result}, nil

	case err != nil:
		if tx != nil {
			slog.Error("waiting for the transaction receipt failed",
				"txHash", tx.Hash().Hex(), "error", err)
		}
		return nil, err
	}

	slog.Info("transaction mined",
		"txHash", tx.Hash().Hex(), "contract", contractAddress.Hex(), "from", auth.From.Hex(),
		"block", receipt.BlockNumber)

	if receipt.Status != types.ReceiptStatusSuccessful {
		slog.Error("transaction reverted",
			"txHash", tx.Hash().Hex(), "block", receipt.BlockNumber)
	}
	return &Response{Receipt: receipt}, nil
}
