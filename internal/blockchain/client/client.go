package client

import (
	"context"
	"fmt"
	"math/big"
	"sync"

	"github.com/SapphireDAOO/contract-api/internal/config"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/accounts/external"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	HTTP    *ethclient.Client
	WS      *ethclient.Client
	ChainId *big.Int

	signers  map[string]*bind.TransactOpts
	noncesMu sync.Mutex
	nonces   map[common.Address]*nonces
}

func NewClient(rpc config.RPC, clef config.Clef) (*Client, error) {
	httpClient, err := dialHTTP(rpc.HTTP, rpc.OriginHeader())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRPCConnect, err)
	}

	wsClient, err := dialWS(rpc.WS, rpc.OriginHeader())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrWSSConnect, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), rpc.DialTimeout)
	defer cancel()

	chainId, err := httpClient.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrChainID, err)
	}

	var clefSigner *external.ExternalSigner
	signers := make(map[string]*bind.TransactOpts)
	for role, raw := range map[string]string{
		IntermediateRelayer: clef.IntermediateRelayer,
		NotesRelayer:        clef.NotesRelayer,
		Automator:           clef.Automator,
	} {
		if raw == "" {
			continue
		}

		if !common.IsHexAddress(raw) {
			return nil, fmt.Errorf("%w: Clef %s address", ErrSignerNotConfigured, role)
		}

		address := common.HexToAddress(raw)
		if address != (common.Address{}) {
			if clefSigner == nil {
				clefSigner, err = external.NewExternalSigner(clef.Endpoint)
				if err != nil {
					return nil, fmt.Errorf("connecting to Clef: %w", err)
				}
			}
			signers[role] = bind.NewClefTransactor(clefSigner, accounts.Account{Address: address})
		}
	}

	return &Client{
		HTTP:    httpClient,
		WS:      wsClient,
		ChainId: chainId,
		signers: signers,
		nonces:  make(map[common.Address]*nonces),
	}, nil
}

func (c *Client) nonceFor(address common.Address) *nonces {
	c.noncesMu.Lock()
	defer c.noncesMu.Unlock()
	if c.nonces == nil {
		c.nonces = make(map[common.Address]*nonces)
	}
	if c.nonces[address] == nil {
		c.nonces[address] = new(nonces)
	}
	return c.nonces[address]
}
