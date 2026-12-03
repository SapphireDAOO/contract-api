package invoice

import (
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/SapphireDAOO/contract-api/internal/blockchain/gen/intermediatedpaymentprocessor"
	"github.com/ethereum/go-ethereum/common"
)

type TokenResolver interface {
	Address(symbol string) (common.Address, bool)
	Symbols() []string
}

type CreateInvoiceParam struct {
	OrderId          string `json:"orderId"`
	Seller           string `json:"seller"`
	Price            int    `json:"price"`
	EscrowHoldPeriod uint32 `json:"escrowHoldPeriod"`
	Currency         string `json:"currency"`
}

type CreateInvoiceRequest struct {
	Invoices      []CreateInvoiceParam `json:"invoices"`
	PaymentTokens []string             `json:"paymentTokens"`
}

func ParseAddress(value string) (common.Address, bool) {
	trimmed := strings.TrimSpace(value)

	if !common.IsHexAddress(trimmed) {
		return common.Address{}, false
	}

	address := common.HexToAddress(trimmed)
	if address == (common.Address{}) {
		return common.Address{}, false
	}

	return address, true
}

func toPaymentTokens(symbols []string, tokens TokenResolver) ([]common.Address, error) {
	addresses := make([]common.Address, 0, len(symbols))
	for _, symbol := range symbols {
		address, ok := tokens.Address(strings.TrimSpace(symbol))
		if !ok {
			return nil, fmt.Errorf("%w %q (known: %s)",
				ErrUnknownPaymentToken, symbol, strings.Join(tokens.Symbols(), ", "))
		}
		addresses = append(addresses, address)
	}
	return addresses, nil
}

func ValidateCreateInvoiceParams(request CreateInvoiceRequest, tokens TokenResolver) error {
	if len(request.Invoices) == 0 {
		return ErrNoInvoices
	}

	if len(request.PaymentTokens) == 0 {
		return ErrNoPaymentTokens
	}
	for _, symbol := range request.PaymentTokens {
		if _, ok := tokens.Address(strings.TrimSpace(symbol)); !ok {
			return fmt.Errorf("%w %q (known: %s)",
				ErrUnknownPaymentToken, symbol, strings.Join(tokens.Symbols(), ", "))
		}
	}

	for i, p := range request.Invoices {
		if strings.TrimSpace(p.OrderId) == "" {
			return fmt.Errorf("invoice %d: %w", i, ErrOrderIDRequired)
		}
		if _, ok := ParseAddress(p.Seller); !ok {
			return fmt.Errorf("invoice %d: seller %q %w", i, p.Seller, ErrInvalidAddress)
		}
		if p.Price <= 0 {
			return fmt.Errorf("invoice %d: %w", i, ErrPriceNotPositive)
		}
		if _, ok := CurrencyPrecision[p.Currency]; !ok {
			return fmt.Errorf("invoice %d: %w %q (known: %s)", i, ErrUnknownCurrency,
				p.Currency, strings.Join(slices.Sorted(maps.Keys(CurrencyPrecision)), ", "))
		}
	}
	return nil
}

func ConvertParam(request CreateInvoiceRequest, tokens TokenResolver) ([]intermediatedpaymentprocessor.IIntermediatedPaymentProcessorInvoiceCreationParam, error) {
	var results []intermediatedpaymentprocessor.IIntermediatedPaymentProcessorInvoiceCreationParam

	paymentTokens, err := toPaymentTokens(request.PaymentTokens, tokens)
	if err != nil {
		return nil, err
	}

	for _, v := range request.Invoices {
		var result intermediatedpaymentprocessor.IIntermediatedPaymentProcessorInvoiceCreationParam
		precision := CurrencyPrecision[v.Currency]
		multiple := precision - 2
		multiplier := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(multiple)), nil)
		price := new(big.Int).Mul(big.NewInt(int64(v.Price)), multiplier)

		result = intermediatedpaymentprocessor.IIntermediatedPaymentProcessorInvoiceCreationParam{
			InvoiceId:     v.OrderId,
			Seller:        common.HexToAddress(strings.TrimSpace(v.Seller)),
			Price:         price,
			HoldPeriod:    v.EscrowHoldPeriod,
			PaymentTokens: paymentTokens,
		}
		results = append(results, result)

	}

	return results, nil
}
