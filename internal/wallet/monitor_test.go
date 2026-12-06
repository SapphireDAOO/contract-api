package wallet

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"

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
			m := NewMonitor(fakeReader{balance: big.NewInt(tt.wei)}, alerts, "")
			m.wallets = []common.Address{{}}

			m.check(context.Background())

			if (alerts.count == 1) != tt.alert {
				t.Errorf("alerts = %d, want alert %v", alerts.count, tt.alert)
			}
		})
	}
}
