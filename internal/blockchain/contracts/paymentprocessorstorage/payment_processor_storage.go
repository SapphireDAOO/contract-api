package paymentprocessorstorage

import (
	"context"
	"math/big"
	"sync"
	"sync/atomic"
	"time"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	gen "github.com/SapphireDAOO/contract-api/internal/blockchain/gen/paymentprocessorstorage"
	"github.com/SapphireDAOO/contract-api/internal/discord"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
)

type PaymentProcessorStorage struct {
	explorerURL string
	notifier    *discord.Client
	address     *common.Address
	instance    *bind.BoundContract
	contract    *gen.Paymentprocessorstorage
	client      *blockchain.Client

	operatorMu sync.Mutex
	operator   atomic.Pointer[common.Address]
}

func NewPaymentProcessorStorage(client *blockchain.Client, address common.Address,
	explorerURL string, notifier *discord.Client) *PaymentProcessorStorage {
	contract := gen.NewPaymentprocessorstorage()
	instance := contract.Instance(client.HTTP, address)

	return &PaymentProcessorStorage{
		address:     &address,
		instance:    instance,
		contract:    contract,
		client:      client,
		explorerURL: explorerURL,
		notifier:    notifier,
	}
}

func (c *PaymentProcessorStorage) GetIntermediatedPlatformsOperator() (*common.Address, error) {
	if cached := c.operator.Load(); cached != nil {
		operator := *cached
		return &operator, nil
	}

	c.operatorMu.Lock()
	defer c.operatorMu.Unlock()

	if cached := c.operator.Load(); cached != nil {
		operator := *cached
		return &operator, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	senderData := c.contract.PackGetIntermediatedPlatformsOperator()
	operator, err := bind.Call(c.instance, &bind.CallOpts{Pending: true, Context: ctx},
		senderData, c.contract.UnpackGetIntermediatedPlatformsOperator)
	if err != nil {
		return nil, err
	}

	cached := operator
	c.operator.Store(&cached)
	return &operator, nil
}

func (c *PaymentProcessorStorage) PauseState(ctx context.Context) (bool, *big.Int, error) {
	if c == nil || c.instance == nil {
		return false, nil, ErrNotInitialized
	}

	state, err := bind.Call(c.instance, &bind.CallOpts{Context: ctx},
		c.contract.PackGetPauseState(), c.contract.UnpackGetPauseState)
	if err != nil {
		return false, nil, err
	}

	return state.PausedState, state.Expiry, nil
}
