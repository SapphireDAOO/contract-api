package client

import (
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
)

func TestClefWalletPlaceholdersFailBeforeSigning(t *testing.T) {
	client := new(Client)
	for _, role := range []string{IntermediateRelayer, NotesRelayer, Automator} {
		if _, err := client.Auth(role); !errors.Is(err, ErrSignerNotConfigured) {
			t.Errorf("Auth(%q) = %v, want ErrSignerNotConfigured", role, err)
		}
	}
}

func TestAuthReturnsSeparateOptionsForEachTransaction(t *testing.T) {
	address := common.HexToAddress("0x1111111111111111111111111111111111111111")
	client := &Client{signers: map[string]*bind.TransactOpts{
		IntermediateRelayer: {From: address},
	}}
	first, err := client.Auth(IntermediateRelayer)
	if err != nil {
		t.Fatal(err)
	}
	second, err := client.Auth(IntermediateRelayer)
	if err != nil {
		t.Fatal(err)
	}
	first.GasLimit = 1
	if second.GasLimit != 0 || second.From != address {
		t.Fatal("transaction options were shared between calls")
	}
}

func TestNonceTrackingIsPerClefWallet(t *testing.T) {
	client := new(Client)
	first := common.HexToAddress("0x1111111111111111111111111111111111111111")
	second := common.HexToAddress("0x2222222222222222222222222222222222222222")
	if client.nonceFor(first) == client.nonceFor(second) {
		t.Fatal("different Clef wallets share a nonce tracker")
	}
}
