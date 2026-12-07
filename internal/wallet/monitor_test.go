package wallet

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/SapphireDAOO/contract-api/internal/config"
	"github.com/SapphireDAOO/contract-api/internal/discord"
)

type fakeReader struct {
	balance *big.Int
}

func (f fakeReader) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return f.balance, nil
}

type fakeAlerts struct {
	count int
}

func (f *fakeAlerts) SendEmbed(discord.Embed) { f.count++ }

func TestCheckAlertsOnlyBelowMinimum(t *testing.T) {
	tests := []struct {
		name  string
		wei   int64
		alert bool
	}{
		{"below", minBalanceWei - 1, true},
		{"at minimum", minBalanceWei, false},
		{"above", minBalanceWei + 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alerts := &fakeAlerts{}
			m := NewMonitor(fakeReader{balance: big.NewInt(tt.wei)}, alerts, "", config.Clef{
				IntermediateRelayer: "0x0000000000000000000000000000000000000001",
			})

			m.check(context.Background())

			if (alerts.count == 1) != tt.alert {
				t.Errorf("alerts = %d, want alert %v", alerts.count, tt.alert)
			}
		})
	}
}

type recordingReader struct {
	addresses []common.Address
}

func (r *recordingReader) BalanceAt(_ context.Context, account common.Address, _ *big.Int) (*big.Int, error) {
	r.addresses = append(r.addresses, account)
	return new(big.Int).Set(minBalance), nil
}

func TestCheckUsesClefRelayersExceptFeeSigner(t *testing.T) {
	reader := &recordingReader{}
	monitor := NewMonitor(reader, &fakeAlerts{}, "", config.Clef{
		IntermediateRelayer: "0x0000000000000000000000000000000000000001",
		NotesRelayer:        "0x0000000000000000000000000000000000000002",
		Automator:           "0x0000000000000000000000000000000000000003",
		FeeSigner:           "0x0000000000000000000000000000000000000004",
	})

	monitor.check(context.Background())
	if len(reader.addresses) != 3 {
		t.Fatalf("checked %d wallets, want 3", len(reader.addresses))
	}
	for i, address := range reader.addresses {
		want := common.HexToAddress([]string{
			"0x0000000000000000000000000000000000000001",
			"0x0000000000000000000000000000000000000002",
			"0x0000000000000000000000000000000000000003",
		}[i])
		if address != want {
			t.Errorf("checked wallet %d = %s, want %s", i, address, want)
		}
	}
}
