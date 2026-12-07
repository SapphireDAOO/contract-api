package intermediatedpaymentprocessor

import (
	"context"
	"log/slog"
	"time"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	gen "github.com/SapphireDAOO/contract-api/internal/blockchain/gen/intermediatedpaymentprocessor"
	"github.com/SapphireDAOO/contract-api/internal/config"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	invoicePaidTopic = blockchain.EventTopic(&gen.IntermediatedpaymentprocessorMetaData, gen.IntermediatedpaymentprocessorInvoicePaidEventName)
)

func (c *PaymentProcessor) subscribeLogs(ctx context.Context, query ethereum.FilterQuery,
	logs chan types.Log, label string) ethereum.Subscription {
	return c.client.SubscribeLogs(ctx, query, logs, label)
}
func (c *PaymentProcessor) ListenToPaymentReceivedEvent(ctx context.Context) {
	if c == nil || c.client == nil || c.client.WS == nil || c.address == nil {
		slog.Warn("invoice paid listener disabled", "reason", "client or contract address not initialized")
		return
	}

	query := ethereum.FilterQuery{
		Addresses: []common.Address{*c.address},
		Topics:    [][]common.Hash{{invoicePaidTopic}},
	}

	logs := make(chan types.Log)
	sub := c.subscribeLogs(ctx, query, logs, "InvoicePaid")
	if sub == nil {
		return
	}
	defer sub.Unsubscribe()

	slog.Info("listening for InvoicePaid events", "contract", c.address.Hex())

	for {
		select {
		case <-ctx.Done():
			slog.Info("InvoicePaid listener stopping")
			return

		case err := <-sub.Err():
			slog.Error("InvoicePaid subscription failed, resubscribing", "error", err)
			sub.Unsubscribe()
			sub = c.subscribeLogs(ctx, query, logs, "InvoicePaid")
			if sub == nil {
				return
			}

		case vLog := <-logs:
			event, err := c.contract.UnpackInvoicePaidEvent(&vLog)
			if err != nil {
				slog.Error("InvoicePaid event parse failed", "txHash", vLog.TxHash.Hex(), "error", err)
				continue
			}

			slog.Info("InvoicePaid",
				"invoiceId", event.InvoiceId.String(),
				"amount", event.Amount.String(),
				"txHash", vLog.TxHash.Hex())

			transactionTimestamp, err := c.blockTimestampMillis(ctx, &vLog)
			if err != nil {
				slog.Error("block timestamp unavailable for InvoicePaid", "block", vLog.BlockNumber, "error", err)
				transactionTimestamp = time.Now().UTC().UnixMilli()
			}

			transactionURL := c.txURL(vLog.TxHash.Hex())
			// releaseAt is the contract's own release time, in Unix seconds.
			releaseAt := event.ReleaseAt.Int64() * 1000
			go c.callbacks.SendPaymentReceivedCallback(event.InvoiceId.String(), transactionURL, event.PaymentToken.Hex(),
				event.Amount, transactionTimestamp, releaseAt)
		}
	}
}

// txURL links a transaction on the configured explorer. Chains without one
// (a local node) fall back to the bare hash.
func (c *PaymentProcessor) txURL(txHash string) string {
	return config.Link(c.explorerURL, "/tx/", txHash)
}
