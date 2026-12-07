package notes

import (
	"context"
	"math/big"

	blockchain "github.com/SapphireDAOO/contract-api/internal/blockchain/client"
	gen "github.com/SapphireDAOO/contract-api/internal/blockchain/gen/notes"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func NewNotes(client *blockchain.Client, address common.Address) *Notes {
	contract := gen.NewNotes()
	instance := contract.Instance(client.HTTP, address)

	return &Notes{
		address:  &address,
		instance: instance,
		contract: contract,
		client:   client,
	}
}

func (c *Notes) CreateNote(
	ctx context.Context,
	invoiceId *big.Int,
	author common.Address,
	encryptedContent []byte,
	share bool,
) (*common.Hash, error) {
	if c == nil || c.instance == nil || c.address == nil {
		return nil, ErrNotInitialized
	}

	return c.send(ctx, c.contract.PackCreateNote(invoiceId, author, encryptedContent, share))
}

func (c *Notes) SetOpened(
	ctx context.Context,
	invoiceId *big.Int,
	account common.Address,
	noteId *big.Int,
) (*common.Hash, error) {
	if c == nil || c.instance == nil || c.address == nil {
		return nil, ErrNotInitialized
	}

	return c.send(ctx, c.contract.PackSetOpened(invoiceId, account, noteId))
}

func (c *Notes) send(ctx context.Context, data []byte) (*common.Hash, error) {
	auth, err := c.client.Auth(blockchain.NotesRelayer)
	if err != nil {
		return nil, err
	}

	if _, err := c.client.HTTP.CallContract(ctx, ethereum.CallMsg{
		From: auth.From,
		To:   c.address,
		Data: data,
	}, nil); err != nil {
		return nil, err
	}

	tx, err := c.client.Transact(c.instance, auth, data)
	if err != nil {
		return nil, err
	}

	hash := tx.Hash()
	return &hash, nil
}
