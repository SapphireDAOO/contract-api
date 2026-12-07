package intermediatedpaymentprocessor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	gen "github.com/SapphireDAOO/contract-api/internal/blockchain/gen/intermediatedpaymentprocessor"
	"github.com/SapphireDAOO/contract-api/internal/callback"
	"github.com/SapphireDAOO/contract-api/internal/invoice"
	"github.com/SapphireDAOO/contract-api/internal/revert"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

const (
	invoiceAlreadyExists = "0x074bc935"
	SendTimeout          = 30 * time.Second
	readTimeout          = 10 * time.Second
	disputeTimeout       = 10 * time.Second
)

func NewPaymentprocessor(client *blockchain.Client, address common.Address,
	explorerURL string, callbacks *callback.Client) *PaymentProcessor {
	contract := gen.NewIntermediatedpaymentprocessor()
	instance := contract.Instance(client.HTTP, address)

	return &PaymentProcessor{
		address:     &address,
		instance:    instance,
		contract:    contract,
		client:      client,
		explorerURL: explorerURL,
		callbacks:   callbacks,
	}
}

func (c *PaymentProcessor) CreateInvoice(
	ctx context.Context, param gen.IIntermediatedPaymentProcessorInvoiceCreationParam,
) (*InvoiceResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()

	invoices := invoiceEntries(param)
	inv := invoices[param.InvoiceId]

	response := &InvoiceResponse{
		Invoices: invoices,
	}

	if c.invoiceExists(ctx, inv.InvoiceId) {
		return response, nil
	}

	auth, err := c.client.Auth(blockchain.IntermediateRelayer)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx

	sent, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, c.contract.PackCreateSingleInvoice(param))

	switch {
	case errors.Is(err, blockchain.ErrTxPending):
		slog.Warn("stopped waiting for the invoice creation, it is still in flight",
			"txHash", sent.Hash().Hex(), "invoiceId", inv.InvoiceId, "reason", err)
		return response, nil

	case err != nil:
		if revert.Is(err, invoiceAlreadyExists) {
			return response, nil
		}
		return nil, err
	}

	if receipt.Status == types.ReceiptStatusFailed {
		if c.invoiceExists(ctx, inv.InvoiceId) {
			return response, nil
		}
		return nil, fmt.Errorf("%w: %s", ErrTransactionReverted, sent.Hash().Hex())
	}

	return response, nil
}

func invoiceEntries(params ...gen.IIntermediatedPaymentProcessorInvoiceCreationParam) map[string]struct {
	Seller    string `json:"seller"`
	InvoiceId string `json:"invoiceId"`
} {
	invoices := make(map[string]struct {
		Seller    string `json:"seller"`
		InvoiceId string `json:"invoiceId"`
	}, len(params))

	for _, param := range params {
		inv := invoices[param.InvoiceId]
		inv.Seller = param.Seller.Hex()
		inv.InvoiceId = invoice.InvoiceIDToUint216(param.InvoiceId)
		invoices[param.InvoiceId] = inv
	}
	return invoices
}

func (c *PaymentProcessor) invoiceExists(ctx context.Context, invoiceId string) bool {
	id, ok := new(big.Int).SetString(invoiceId, 10)
	if !ok {
		return false
	}
	existing, err := c.GetInvoiceData(ctx, id)
	return err == nil && existing.State != 0

}

func (c *PaymentProcessor) CreateInvoices(
	ctx context.Context,
	param []gen.IIntermediatedPaymentProcessorInvoiceCreationParam,
) (*InvoiceResponse, error) {
	if len(param) < 2 {
		return nil, ErrMultipleInvoicesExpected
	}

	invoices := invoiceEntries(param...)

	if c.address == nil {
		return nil, ErrAddressNotInitialized
	}

	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()

	data := c.contract.PackCreateMetaInvoice(param)

	auth, err := c.client.Auth(blockchain.IntermediateRelayer)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx

	sent, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, data)
	if errors.Is(err, blockchain.ErrTxPending) {
		slog.Warn("stopped waiting for the meta invoice creation, it is still in flight",
			"txHash", sent.Hash().Hex(), "reason", err)
		hash := sent.Hash()
		return &InvoiceResponse{
			TxHash:   &hash,
			Invoices: invoices,
		}, nil
	}
	if err != nil {
		return nil, err
	}

	id, err := c.metaInvoiceIDFromLogs(receipt)
	if err != nil {
		return nil, err
	}
	return &InvoiceResponse{
		MetaInvoiceId: id,
		Invoices:      invoices,
	}, nil
}

func (c *PaymentProcessor) metaInvoiceIDFromLogs(receipt *types.Receipt) (*string, error) {
	if receipt == nil {
		return nil, ErrNoReceipt
	}

	for _, log := range receipt.Logs {
		if log == nil || len(log.Topics) == 0 || log.Address != *c.address {
			continue
		}

		event, err := c.contract.UnpackMetaInvoiceCreatedEvent(log)
		if err != nil {
			continue
		}

		id := event.MetaInvoiceId.String()
		return &id, nil
	}

	return nil, fmt.Errorf("%w for tx %s", ErrMetaInvoiceEventMissing, receipt.TxHash.Hex())
}

func (c *PaymentProcessor) CreateDispute(
	ctx context.Context, invoiceId *big.Int,
) (*common.Hash, error) {
	ctx, cancel := context.WithTimeout(ctx, disputeTimeout)
	defer cancel()

	data := c.contract.PackCreateDispute(invoiceId)

	auth, err := c.client.Auth(blockchain.IntermediateRelayer)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx

	sent, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, data)
	if errors.Is(err, blockchain.ErrTxPending) {
		slog.Warn("stopped waiting for the dispute creation, it is still in flight",
			"txHash", sent.Hash().Hex(), "reason", err)
		hash := sent.Hash()
		return &hash, nil
	}
	if err != nil {
		return nil, err
	}

	return &receipt.TxHash, nil
}

func (c *PaymentProcessor) HandleDispute(
	ctx context.Context, invoiceId *big.Int, action blockchain.MarketplaceAction, sellersShare *big.Int,
) (*common.Hash, error) {
	auth, err := c.client.Auth(blockchain.IntermediateRelayer)

	if sellersShare == nil {
		sellersShare = big.NewInt(0)
	}

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()
	auth.Context = ctx

	var data []byte

	switch action {
	case blockchain.ResolveDispute:
		data = c.contract.PackResolveDispute(invoiceId)

	case blockchain.SettleDispute:
		data = c.contract.PackHandleDispute(invoiceId,
			c.getDisputeResolution(blockchain.SettleDispute), sellersShare)

	case blockchain.DismissDispute:
		data = c.contract.PackHandleDispute(invoiceId,
			c.getDisputeResolution(blockchain.DismissDispute), sellersShare)

	case blockchain.ExpireDispute:
		data = c.contract.PackExpireDispute(invoiceId)

	default:
		return nil, ErrUnsupportedAction

	}

	tx, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, data)
	if err != nil {
		return nil, err
	}

	if receipt.Status == types.ReceiptStatusFailed {
		return nil, fmt.Errorf("%w: %s", ErrTransactionReverted, tx.Hash().Hex())
	}

	hash := tx.Hash()
	return &hash, nil

}

func (c *PaymentProcessor) Cancel(ctx context.Context, invoiceId *big.Int) (*common.Hash, error) {
	auth, err := c.client.Auth(blockchain.IntermediateRelayer)

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()
	auth.Context = ctx

	data := c.contract.PackCancelInvoice(invoiceId)

	tx, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, data)
	if err != nil {
		return nil, err
	}

	if receipt.Status == types.ReceiptStatusFailed {
		return nil, fmt.Errorf("%w: %s", ErrTransactionReverted, tx.Hash().Hex())
	}

	hash := tx.Hash()

	return &hash, nil

}

func (c *PaymentProcessor) Refund(ctx context.Context, invoiceId *big.Int, refundShare *big.Int) (*common.Hash, error) {
	auth, err := c.client.Auth(blockchain.IntermediateRelayer)

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()
	auth.Context = ctx

	data := c.contract.PackRefund(invoiceId, refundShare)

	tx, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, data)
	if err != nil {
		return nil, err
	}

	if receipt.Status == types.ReceiptStatusFailed {
		return nil, fmt.Errorf("%w: %s", ErrTransactionReverted, tx.Hash().Hex())
	}

	hash := tx.Hash()

	return &hash, nil
}

type ReleaseResult struct {
	TxHash         common.Hash
	Seller         common.Address
	PaymentToken   common.Address
	SellerAmount   *big.Int
	BlockTimestamp int64
}

func (c *PaymentProcessor) Release(ctx context.Context, invoiceId *big.Int) (*ReleaseResult, error) {
	auth, err := c.client.Auth(blockchain.IntermediateRelayer)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()
	auth.Context = ctx

	data := c.contract.PackRelease(invoiceId)

	tx, receipt, err := c.client.TransactAndWait(ctx, c.instance, auth, data)
	if err != nil {
		return nil, err
	}

	if receipt.Status == types.ReceiptStatusFailed {
		return nil, fmt.Errorf("%w: %s", ErrTransactionReverted, tx.Hash().Hex())
	}

	result := &ReleaseResult{TxHash: tx.Hash()}
	if event := c.findPaymentReleasedEvent(receipt); event != nil {
		result.Seller = event.Receiver
		result.PaymentToken = event.Currency
		result.SellerAmount = event.SellerAmount
	}

	timestampLog := &types.Log{BlockHash: receipt.BlockHash}
	if len(receipt.Logs) > 0 && receipt.Logs[0] != nil {
		timestampLog = receipt.Logs[0]
	}
	result.BlockTimestamp, err = c.blockTimestampMillis(context.WithoutCancel(ctx), timestampLog)
	if err != nil {
		slog.Error("block timestamp unavailable for release",
			"txHash", tx.Hash().Hex(), "block", receipt.BlockNumber, "error", err)
	}
	return result, nil
}

func (c *PaymentProcessor) blockTimestampMillis(ctx context.Context, vLog *types.Log) (int64, error) {
	if vLog.BlockTimestamp != 0 {
		return int64(vLog.BlockTimestamp) * 1000, nil
	}
	if c.client == nil || c.client.HTTP == nil {
		return 0, ErrClientNotInitialized
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	header, err := c.client.HTTP.HeaderByHash(ctx, vLog.BlockHash)
	if err != nil {
		return 0, err
	}
	return int64(header.Time) * 1000, nil
}

func (c *PaymentProcessor) findPaymentReleasedEvent(receipt *types.Receipt) *gen.IntermediatedpaymentprocessorPaymentReleased {
	if receipt == nil || c.address == nil {
		return nil
	}
	for _, vlog := range receipt.Logs {
		if vlog == nil || vlog.Address != *c.address {
			continue
		}
		event, err := c.contract.UnpackPaymentReleasedEvent(vlog)
		if err != nil || event == nil {
			continue
		}
		return event
	}
	return nil
}

func (c *PaymentProcessor) GetInvoiceData(
	ctx context.Context, invoiceId *big.Int,
) (gen.IIntermediatedPaymentProcessorInvoice, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	data := c.contract.PackGetInvoice(invoiceId)

	out, err := c.client.HTTP.CallContract(ctx, ethereum.CallMsg{
		To:   c.address,
		Data: data,
	}, nil)

	if err != nil {
		return gen.IIntermediatedPaymentProcessorInvoice{}, err
	}

	return c.contract.UnpackGetInvoice(out)
}

const (
	StateCreated     uint8 = 1
	StatePaid        uint8 = 2
	disputeDismissed uint8 = 7
	disputeSettled   uint8 = 8
)

func (c *PaymentProcessor) getDisputeResolution(action blockchain.MarketplaceAction) uint8 {
	switch action {
	case blockchain.DismissDispute:
		return disputeDismissed
	case blockchain.SettleDispute:
		return disputeSettled
	}
	return 0
}

func (c *PaymentProcessor) SubInvoiceIDs(ctx context.Context, metaInvoiceId *big.Int) ([]*big.Int, error) {
	out, err := c.client.HTTP.CallContract(ctx, ethereum.CallMsg{
		To:   c.address,
		Data: c.contract.PackGetMetaInvoice(metaInvoiceId),
	}, nil)
	if err != nil {
		return nil, err
	}

	meta, err := c.contract.UnpackGetMetaInvoice(out)
	if err != nil {
		return nil, err
	}
	return meta.SubInvoiceIds, nil
}
