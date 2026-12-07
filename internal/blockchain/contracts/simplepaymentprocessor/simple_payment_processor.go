package simplepaymentprocessor

import (
	"context"
	"math/big"
	"time"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	gen "github.com/SapphireDAOO/contract-api/internal/blockchain/gen/simplepaymentprocessor"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
)

type SimplePaymentProcessor struct {
	address  *common.Address
	instance *bind.BoundContract
	contract *gen.Simplepaymentprocessor
	client   *blockchain.Client
}

func NewSimplePaymentProcessor(client *blockchain.Client, address common.Address) *SimplePaymentProcessor {
	contract := gen.NewSimplepaymentprocessor()
	instance := contract.Instance(client.HTTP, address)

	return &SimplePaymentProcessor{
		address:  &address,
		instance: instance,
		contract: contract,
		client:   client,
	}
}

func (c *SimplePaymentProcessor) IsSettlementExpired() (bool, error) {
	data := c.contract.PackGetItems()

	items, err := bind.Call(c.instance, &bind.CallOpts{Pending: false}, data, c.contract.UnpackGetItems)
	if err != nil {
		return false, err
	}

	if len(items.DueAt) == 0 {
		return false, nil
	}

	exp := items.DueAt[0].Int64()

	currentTime := time.Now().Unix() + 60

	return currentTime > exp, nil
}

func (c *SimplePaymentProcessor) GetInvoiceData(
	ctx context.Context, invoiceId *big.Int,
) (gen.ISimplePaymentProcessorInvoice, error) {

	data := c.contract.PackGetInvoiceData(invoiceId)
	return bind.Call(c.instance, &bind.CallOpts{Context: ctx}, data, c.contract.UnpackGetInvoiceData)
}

const StatePaid uint8 = 2
