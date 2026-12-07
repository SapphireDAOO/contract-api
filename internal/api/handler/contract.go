package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"strings"
	"time"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	"github.com/SapphireDAOO/contract-api/internal/config"
	"github.com/SapphireDAOO/contract-api/internal/httpx"
	"github.com/SapphireDAOO/contract-api/internal/invoice"
)

func (h *ContractHandler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	var request invoice.CreateInvoiceRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	if err := invoice.ValidateCreateInvoiceParams(request, h.Tokens); err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, err.Error())
		return
	}

	invoices, err := invoice.ConvertParam(request, h.Tokens)
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if len(invoices) == 1 {
		res, err := h.PaymentProcessor.CreateInvoice(r.Context(), invoices[0])
		if err != nil {
			httpx.WriteMappedRevertError(w, err, "error creating invoice")
			return
		}
		id := invoices[0].InvoiceId
		res.Url = h.BaseUrl + invoice.EncodeIDString(res.Invoices[id].InvoiceId)
		if err := json.NewEncoder(w).Encode(res); err != nil {
			slog.Error("writing the response failed",
				"invoiceId", res.Invoices[id].InvoiceId, "error", err)
		}
		return
	}

	res, err := h.PaymentProcessor.CreateInvoices(r.Context(), invoices)
	if err != nil {
		httpx.WriteMappedRevertError(w, err, "error creating meta invoice")
		return
	}

	if res.TxHash != nil {
		w.WriteHeader(http.StatusAccepted)
		if err := json.NewEncoder(w).Encode(map[string]any{
			"status":         "pending",
			"transactionUrl": h.txURL(res.TxHash.Hex()),
			"invoices":       res.Invoices,
		}); err != nil {
			slog.Error("writing the pending meta invoice response failed", "txHash", res.TxHash.Hex(), "error", err)
		}
		return
	}

	res.Url = h.BaseUrl + invoice.EncodeMetaIDString(*res.MetaInvoiceId)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("writing the response failed",
			"metaInvoiceId", *res.MetaInvoiceId, "error", err)
	}
}

func (h *ContractHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := parseBigInt("invoiceId", r.PathValue("invoiceId"))
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	txHash, err := h.PaymentProcessor.Cancel(r.Context(), id)
	if err != nil {
		httpx.WriteMappedRevertError(w, err, "Error sending transaction")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":         "success",
		"transactionUrl": h.txURL(txHash.Hex()),
	}); err != nil {
		slog.Error("writing the response failed", "invoiceId", id.String(), "error", err)
	}
}

func (h *ContractHandler) Refund(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RefundShare string `json:"refundShare"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	invoiceID := r.PathValue("invoiceId")
	if input.RefundShare == "" {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, nil, "refundShare is required")
		return
	}

	id, err := parseBigInt("invoiceId", invoiceID)
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	refundShare, err := parseBigInt("refundShare", input.RefundShare)
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	if refundShare.Sign() == 0 {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, ErrZeroShare, "invalid request body")
		return
	}

	transactionTimestamp := time.Now().UTC().UnixMilli()
	txHash, err := h.PaymentProcessor.Refund(r.Context(), id, refundShare)
	if err != nil {
		httpx.WriteMappedRevertError(w, err, "Error sending transaction")
		return
	}

	transactionURL := h.txURL(txHash.Hex())

	data, err := h.PaymentProcessor.GetInvoiceData(context.WithoutCancel(r.Context()), id)
	if err != nil {
		slog.Error("refund callback skipped",
			"invoiceId", invoiceID, "reason", "fetching invoice data failed", "error", err)
	} else {
		go h.Callbacks.SendRefundCallback(invoiceID,
			data.PaymentToken.String(), data.AmountPaid, refundShare, transactionURL, transactionTimestamp)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":         "success",
		"transactionUrl": transactionURL,
	}); err != nil {
		slog.Error("writing the response failed", "invoiceId", invoiceID, "error", err)
	}
}

func (h *ContractHandler) CreateDispute(w http.ResponseWriter, r *http.Request) {
	id, err := parseBigInt("invoiceId", r.PathValue("invoiceId"))
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	txHash, err := h.PaymentProcessor.CreateDispute(r.Context(), id)

	if err != nil {
		httpx.WriteMappedRevertError(w, err, "Error sending transaction")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":         "success",
		"transactionUrl": h.txURL(txHash.Hex()),
	}); err != nil {
		slog.Error("writing the response failed", "invoiceId", id.String(), "error", err)
	}
}

func (h *ContractHandler) Release(w http.ResponseWriter, r *http.Request) {
	invoiceID := r.PathValue("invoiceId")

	id, err := parseBigInt("invoiceId", invoiceID)
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	res, err := h.PaymentProcessor.Release(r.Context(), id)
	if err != nil {
		httpx.WriteMappedRevertError(w, err, "Error sending transaction")
		return
	}

	transactionURL := h.txURL(res.TxHash.Hex())
	go h.Callbacks.SendReleaseCallback(invoiceID, res.PaymentToken.Hex(), res.Seller.Hex(),
		res.SellerAmount, transactionURL, res.BlockTimestamp)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":         "success",
		"transactionUrl": transactionURL,
	}); err != nil {
		slog.Error("writing the response failed", "invoiceId", invoiceID, "error", err)
	}
}

func (h *ContractHandler) HandleDispute(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Resolution  blockchain.MarketplaceAction `json:"resolution"`
		SellerShare string                       `json:"sellerShare"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	id, err := parseBigInt("invoiceId", r.PathValue("invoiceId"))
	if err != nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
		return
	}

	var sellerShare *big.Int
	if strings.TrimSpace(input.SellerShare) != "" {
		sellerShare, err = parseBigInt("sellerShare", input.SellerShare)
		if err != nil {
			httpx.WriteHTTPErrorWithStatus(w, http.StatusBadRequest, err, "invalid request body")
			return
		}
	}

	txHash, err := h.PaymentProcessor.HandleDispute(r.Context(), id, input.Resolution, sellerShare)
	if err != nil {
		httpx.WriteMappedRevertError(w, err, "Error sending transaction")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":         "success",
		"transactionUrl": h.txURL(txHash.Hex()),
	}); err != nil {
		slog.Error("writing the response failed", "invoiceId", id.String(), "error", err)
	}
}

func (h *ContractHandler) txURL(txHash string) string {
	return config.Link(h.ExplorerURL, "/tx/", txHash)
}

func parseBigInt(field, value string) (*big.Int, error) {
	n, ok := new(big.Int).SetString(strings.TrimSpace(value), 10)
	if !ok {
		return nil, fmt.Errorf("%s %w, got %q", field, ErrNotBase10, value)
	}
	return n, nil
}

func (h *ContractHandler) feeReceiverReady(w http.ResponseWriter) bool {
	if h.FeeReceiver == nil || h.ChainID == nil {
		httpx.WriteHTTPErrorWithStatus(w, http.StatusServiceUnavailable,
			ErrFeeReceiverNotConfigured,
			"fee receivers are unavailable")
		return false
	}
	return true
}
